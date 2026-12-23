package controllers

import (
	"errors"
	"net/http"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/services"
)

type AdminCredentialsController struct {
	service        *services.AdminCredentialsService
	sessionService *services.AdminSessionService
}

func NewAdminCredentialsController(
	service *services.AdminCredentialsService,
	sessionService *services.AdminSessionService,
) *AdminCredentialsController {
	return &AdminCredentialsController{
		service:        service,
		sessionService: sessionService,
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
		_ = c.sessionService.Logout(ctx.Request().Session().GetID())
		_ = ctx.Request().Session().Invalidate()
	}
	return ctx.Response().Redirect(http.StatusFound, "/admin/login")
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
