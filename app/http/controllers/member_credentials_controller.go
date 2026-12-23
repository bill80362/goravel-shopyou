package controllers

import (
	"errors"
	"net/http"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/services"
)

type MemberCredentialsController struct {
	service        *services.MemberCredentialsService
	sessionService *services.MemberSessionService
}

func NewMemberCredentialsController(
	service *services.MemberCredentialsService,
	sessionService *services.MemberSessionService,
) *MemberCredentialsController {
	return &MemberCredentialsController{
		service:        service,
		sessionService: sessionService,
	}
}

func (c *MemberCredentialsController) Login(ctx contractshttp.Context) contractshttp.Response {
	member, err := c.service.LoginWithToken(
		ctx.Request().Input("email"),
		ctx.Request().Input("password"),
		ctx.Request().Input("recaptcha_token"),
		ctx.Request().Ip(),
	)
	if err != nil {
		return memberCredentialsError(ctx, err)
	}
	if err := startMemberSession(
		ctx,
		c.sessionService,
		member,
		ctx.Request().InputBool("remember"),
	); err != nil {
		return memberCredentialsError(ctx, err)
	}

	return ctx.Response().Json(http.StatusOK, contractshttp.Json{
		"member_id":      member.ID,
		"email_verified": member.VerifiedEmail != nil,
	})
}

func (c *MemberCredentialsController) Logout(ctx contractshttp.Context) contractshttp.Response {
	if ctx.Request().HasSession() {
		_ = c.sessionService.Logout(ctx.Request().Session().GetID())
		_ = ctx.Request().Session().Invalidate()
	}

	return ctx.Response().Json(http.StatusOK, contractshttp.Json{"message": "已登出"})
}

func (c *MemberCredentialsController) RequestPasswordReset(
	ctx contractshttp.Context,
) contractshttp.Response {
	if err := c.service.RequestPasswordReset(ctx.Request().Input("email")); err != nil {
		return memberCredentialsError(ctx, err)
	}

	return ctx.Response().Json(http.StatusAccepted, contractshttp.Json{
		"message": "如 Email 已註冊，重設信將送出",
	})
}

func (c *MemberCredentialsController) ResetPassword(
	ctx contractshttp.Context,
) contractshttp.Response {
	if err := c.service.ResetPassword(
		ctx.Request().Route("token"),
		ctx.Request().Input("password"),
	); err != nil {
		return memberCredentialsError(ctx, err)
	}

	return ctx.Response().Json(http.StatusOK, contractshttp.Json{"message": "密碼已更新"})
}

func memberCredentialsError(ctx contractshttp.Context, err error) contractshttp.Response {
	switch {
	case errors.Is(err, services.ErrMemberRateLimited):
		return ctx.Response().Json(http.StatusTooManyRequests, contractshttp.Json{"message": "請稍後再試"})
	case errors.Is(err, services.ErrInvalidMemberCredentials),
		errors.Is(err, services.ErrInvalidMemberPassword),
		errors.Is(err, services.ErrInvalidMemberToken):
		return ctx.Response().Json(http.StatusUnprocessableEntity, contractshttp.Json{"message": "請確認輸入資料"})
	case errors.Is(err, services.ErrRecaptchaRejected),
		errors.Is(err, services.ErrRecaptchaConfiguration):
		return ctx.Response().Json(http.StatusUnprocessableEntity, contractshttp.Json{"message": "驗證未通過，請稍後再試"})
	default:
		return ctx.Response().Json(http.StatusInternalServerError, contractshttp.Json{"message": "系統暫時無法處理請求"})
	}
}
