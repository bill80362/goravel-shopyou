package controllers

import (
	"net/http"

	contractshttp "github.com/goravel/framework/contracts/http"

	adminmiddleware "goravel/app/http/middleware"
)

type AdminStatusController struct{}

func NewAdminStatusController() *AdminStatusController {
	return &AdminStatusController{}
}

func (c *AdminStatusController) Show(ctx contractshttp.Context) contractshttp.Response {
	admin, ok := adminmiddleware.AdminFromContext(ctx)
	if !ok {
		ctx.Request().Abort(http.StatusUnauthorized)
		return ctx.Response().Json(http.StatusUnauthorized, contractshttp.Json{"message": "未授權"})
	}
	return ctx.Response().View().Make("admin/status.tmpl", map[string]any{
		"account":   admin.Account,
		"csrfToken": ctx.Request().Session().Token(),
	})
}
