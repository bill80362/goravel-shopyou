package controllers

import (
	"net/http"

	contractshttp "github.com/goravel/framework/contracts/http"

	membermiddleware "goravel/app/http/middleware"
	"goravel/app/services"
)

type MemberProfilePageController struct {
	statusService *services.MemberStatusService
}

func NewMemberProfilePageController(
	statusService *services.MemberStatusService,
) *MemberProfilePageController {
	return &MemberProfilePageController{statusService: statusService}
}

func (c *MemberProfilePageController) Profile(
	ctx contractshttp.Context,
) contractshttp.Response {
	member, ok := membermiddleware.MemberFromContext(ctx)
	if !ok {
		return ctx.Response().Json(http.StatusUnauthorized, contractshttp.Json{"message": "請先登入"})
	}
	status, err := c.statusService.Build(member)
	if err != nil {
		return memberAuthError(ctx, err)
	}
	phone := ""
	if member.Phone != nil {
		phone = *member.Phone
	}

	return ctx.Response().View().Make("member/profile.tmpl", map[string]any{
		"csrfToken": ctx.Request().Session().Token(),
		"name":      member.Name,
		"phone":     phone,
		"email":     member.Email,
		"providers": status.Providers,
	})
}

func (c *MemberProfilePageController) Delete(
	ctx contractshttp.Context,
) contractshttp.Response {
	member, ok := membermiddleware.MemberFromContext(ctx)
	if !ok {
		return ctx.Response().Json(http.StatusUnauthorized, contractshttp.Json{"message": "請先登入"})
	}
	return ctx.Response().View().Make("member/delete.tmpl", map[string]any{
		"csrfToken":   ctx.Request().Session().Token(),
		"hasPassword": member.PasswordHash != nil,
	})
}
