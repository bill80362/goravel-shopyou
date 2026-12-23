package controllers

import (
	"errors"
	"net/http"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/services"
)

type MemberAuthenticationController struct {
	service        *services.MemberAuthenticationService
	sessionService *services.MemberSessionService
}

func NewMemberAuthenticationController(
	service *services.MemberAuthenticationService,
	sessionService *services.MemberSessionService,
) *MemberAuthenticationController {
	return &MemberAuthenticationController{
		service:        service,
		sessionService: sessionService,
	}
}

func (c *MemberAuthenticationController) Register(ctx contractshttp.Context) contractshttp.Response {
	input := services.RegisterMemberInput{
		Email:          ctx.Request().Input("email"),
		Password:       ctx.Request().Input("password"),
		Name:           ctx.Request().Input("name"),
		Phone:          ctx.Request().Input("phone"),
		Gender:         ctx.Request().Input("gender"),
		RecaptchaToken: ctx.Request().Input("recaptcha_token"),
	}
	member, err := c.service.Register(input, ctx.Request().Ip())
	if err != nil {
		return memberAuthError(ctx, err)
	}
	if err := startMemberSession(ctx, c.sessionService, member, false); err != nil {
		return memberAuthError(ctx, err)
	}

	return ctx.Response().Json(http.StatusCreated, contractshttp.Json{
		"member_id":      member.ID,
		"email_verified": member.VerifiedEmail != nil,
	})
}

func (c *MemberAuthenticationController) VerifyEmail(
	ctx contractshttp.Context,
) contractshttp.Response {
	if err := c.service.VerifyEmail(ctx.Request().Route("token")); err != nil {
		return memberAuthError(ctx, err)
	}

	return ctx.Response().Json(http.StatusOK, contractshttp.Json{"message": "Email 已驗證"})
}

func (c *MemberAuthenticationController) ResendEmailVerification(
	ctx contractshttp.Context,
) contractshttp.Response {
	if err := c.service.RequestEmailVerification(ctx.Request().Input("email")); err != nil {
		return memberAuthError(ctx, err)
	}

	return ctx.Response().Json(http.StatusAccepted, contractshttp.Json{
		"message": "如 Email 已註冊，驗證信將送出",
	})
}

func memberAuthError(ctx contractshttp.Context, err error) contractshttp.Response {
	switch {
	case errors.Is(err, services.ErrMemberRateLimited):
		return ctx.Response().Json(http.StatusTooManyRequests, contractshttp.Json{"message": "請稍後再試"})
	case errors.Is(err, services.ErrInvalidMemberPassword),
		errors.Is(err, services.ErrInvalidMemberRegistration):
		return ctx.Response().Json(http.StatusUnprocessableEntity, contractshttp.Json{"message": "請確認會員資料"})
	case errors.Is(err, services.ErrInvalidMemberToken):
		return ctx.Response().Json(http.StatusBadRequest, contractshttp.Json{"message": "驗證連結無效或已過期"})
	case errors.Is(err, services.ErrRecaptchaRejected),
		errors.Is(err, services.ErrRecaptchaConfiguration):
		return ctx.Response().Json(http.StatusUnprocessableEntity, contractshttp.Json{"message": "驗證未通過，請稍後再試"})
	default:
		return ctx.Response().Json(http.StatusInternalServerError, contractshttp.Json{"message": "系統暫時無法處理請求"})
	}
}
