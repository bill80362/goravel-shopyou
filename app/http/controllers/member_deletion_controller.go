package controllers

import (
	"errors"
	"net/http"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"

	membermiddleware "goravel/app/http/middleware"
	"goravel/app/services"
)

type MemberDeletionController struct {
	service *services.MemberDeletionService
}

func NewMemberDeletionController(
	service *services.MemberDeletionService,
) *MemberDeletionController {
	return &MemberDeletionController{service: service}
}

func (c *MemberDeletionController) Delete(ctx contractshttp.Context) contractshttp.Response {
	member, ok := membermiddleware.MemberFromContext(ctx)
	if !ok {
		return ctx.Response().Json(http.StatusUnauthorized, contractshttp.Json{"message": "請先登入"})
	}
	var lineReauthenticatedAt time.Time
	if value, ok := ctx.Request().Session().Pull("line_delete_reauthenticated_at").(string); ok {
		lineReauthenticatedAt, _ = time.Parse(time.RFC3339Nano, value)
		_ = ctx.Request().Session().Save()
	}
	err := c.service.Delete(member.ID, services.MemberDeletionCredential{
		Password:              ctx.Request().Input("password"),
		LineReauthenticatedAt: lineReauthenticatedAt,
	})
	if err != nil {
		switch {
		case errors.Is(err, services.ErrMemberDeletionBlocked):
			return ctx.Response().Json(http.StatusConflict, contractshttp.Json{
				"message": "尚有進行中的交易流程，暫時無法刪除帳號",
			})
		case errors.Is(err, services.ErrInvalidMemberCredentials):
			return ctx.Response().Json(http.StatusUnprocessableEntity, contractshttp.Json{
				"message": "請重新確認身分",
			})
		default:
			return ctx.Response().Json(http.StatusInternalServerError, contractshttp.Json{
				"message": "系統暫時無法處理請求",
			})
		}
	}
	_ = ctx.Request().Session().Invalidate()

	return ctx.Response().Json(http.StatusOK, contractshttp.Json{"message": "帳號已停用並匿名化"})
}
