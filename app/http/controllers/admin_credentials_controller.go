package controllers

import (
	"errors"
	"net/http"
	"strconv"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/services"
)

type AdminCredentialsController struct {
	service        *services.AdminCredentialsService
	sessionService *services.AdminSessionService
	audit          *services.AdminSecurityEventService
}

func NewAdminCredentialsController(
	service *services.AdminCredentialsService,
	sessionService *services.AdminSessionService,
	audit ...*services.AdminSecurityEventService,
) *AdminCredentialsController {
	var auditService *services.AdminSecurityEventService
	if len(audit) > 0 {
		auditService = audit[0]
	}
	return &AdminCredentialsController{
		service:        service,
		sessionService: sessionService,
		audit:          auditService,
	}
}

func (c *AdminCredentialsController) Login(ctx contractshttp.Context) contractshttp.Response {
	admin, err := c.service.Login(
		ctx.Request().Input("account"),
		ctx.Request().Input("password"),
		ctx.Request().Ip(),
	)
	if err != nil {
		return adminCredentialsError(ctx, err)
	}
	if err := startAdminSession(ctx, c.sessionService, admin); err != nil {
		return adminCredentialsError(ctx, err)
	}
	return ctx.Response().Redirect(http.StatusFound, "/admin/status")
}

func (c *AdminCredentialsController) Logout(ctx contractshttp.Context) contractshttp.Response {
	if ctx.Request().HasSession() {
		if c.audit != nil && ctx.Request().Session().Has("admin_id") {
			adminID, _ := adminIDValue(ctx.Request().Session().Get("admin_id"))
			if adminID != 0 {
				_ = c.audit.Record(
					adminID,
					"admin_logout",
					"success",
					services.AdminSecurityActor{Type: "admin", ID: "admin"},
					nil,
				)
			}

		}
		_ = c.sessionService.Logout(ctx.Request().Session().GetID())
		_ = ctx.Request().Session().Invalidate()
	}
	return ctx.Response().Redirect(http.StatusFound, "/admin/login")
}

func adminIDValue(value any) (uint64, bool) {
	switch typed := value.(type) {
	case uint64:
		return typed, true
	case int:
		if typed >= 0 {
			return uint64(typed), true
		}
	case float64:
		if typed >= 0 {
			return uint64(typed), true
		}
	case string:
		parsed, err := strconv.ParseUint(typed, 10, 64)
		return parsed, err == nil
	}
	return 0, false
}

func adminCredentialsError(ctx contractshttp.Context, err error) contractshttp.Response {
	switch {
	case errors.Is(err, services.ErrAdminRateLimited):
		return ctx.Response().Json(http.StatusTooManyRequests, contractshttp.Json{"message": "請稍後再試"})
	case errors.Is(err, services.ErrInvalidAdminCredentials),
		errors.Is(err, services.ErrInvalidAdminPassword):
		return ctx.Response().Json(http.StatusUnprocessableEntity, contractshttp.Json{"message": "登入資料無效"})
	default:
		return ctx.Response().Json(http.StatusInternalServerError, contractshttp.Json{"message": "系統暫時無法處理請求"})
	}
}
