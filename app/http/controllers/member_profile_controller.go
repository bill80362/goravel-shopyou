package controllers

import (
	"net/http"

	contractshttp "github.com/goravel/framework/contracts/http"

	membermiddleware "goravel/app/http/middleware"
	"goravel/app/services"
)

type MemberProfileController struct {
	identityService    *services.MemberIdentityService
	credentialsService *services.MemberCredentialsService
}

func NewMemberProfileController(
	identityService *services.MemberIdentityService,
	credentialsService *services.MemberCredentialsService,
) *MemberProfileController {
	return &MemberProfileController{
		identityService:    identityService,
		credentialsService: credentialsService,
	}
}

func (c *MemberProfileController) Update(ctx contractshttp.Context) contractshttp.Response {
	member, ok := membermiddleware.MemberFromContext(ctx)
	if !ok {
		return ctx.Response().Json(http.StatusUnauthorized, contractshttp.Json{"message": "請先登入"})
	}
	updated, err := c.identityService.UpdateProfile(member.ID, services.UpdateMemberProfileInput{
		Name:   ctx.Request().Input("name"),
		Phone:  ctx.Request().Input("phone"),
		Gender: ctx.Request().Input("gender"),
	})
	if err != nil {
		return memberAuthError(ctx, err)
	}

	return ctx.Response().Json(http.StatusOK, contractshttp.Json{
		"name":  updated.Name,
		"phone": updated.Phone,
	})
}

func (c *MemberProfileController) RequestEmailChange(
	ctx contractshttp.Context,
) contractshttp.Response {
	member, ok := membermiddleware.MemberFromContext(ctx)
	if !ok {
		return ctx.Response().Json(http.StatusUnauthorized, contractshttp.Json{"message": "請先登入"})
	}
	if err := c.identityService.RequestEmailChange(
		member.ID,
		ctx.Request().Input("email"),
	); err != nil {
		return memberAuthError(ctx, err)
	}

	return ctx.Response().Json(http.StatusAccepted, contractshttp.Json{"message": "請驗證新的 Email"})
}

func (c *MemberProfileController) ChangePassword(
	ctx contractshttp.Context,
) contractshttp.Response {
	member, ok := membermiddleware.MemberFromContext(ctx)
	if !ok {
		return ctx.Response().Json(http.StatusUnauthorized, contractshttp.Json{"message": "請先登入"})
	}
	if err := c.credentialsService.ChangePassword(
		member.ID,
		ctx.Request().Input("current_password"),
		ctx.Request().Input("password"),
		ctx.Request().Session().GetID(),
	); err != nil {
		return memberCredentialsError(ctx, err)
	}

	return ctx.Response().Json(http.StatusOK, contractshttp.Json{"message": "密碼已更新"})
}
