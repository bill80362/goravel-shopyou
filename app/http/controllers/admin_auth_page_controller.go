package controllers

import contractshttp "github.com/goravel/framework/contracts/http"

type AdminAuthPageController struct{}

func NewAdminAuthPageController() *AdminAuthPageController {
	return &AdminAuthPageController{}
}

func (c *AdminAuthPageController) Login(ctx contractshttp.Context) contractshttp.Response {
	token := ""
	if ctx.Request().HasSession() {
		token = ctx.Request().Session().Token()
	}
	return ctx.Response().View().Make("admin/login.tmpl", map[string]any{
		"csrfToken": token,
	})
}
