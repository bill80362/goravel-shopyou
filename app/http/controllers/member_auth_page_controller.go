package controllers

import (
	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/services"
)

type MemberAuthPageController struct {
	recaptcha *services.RecaptchaService
}

func NewMemberAuthPageController(recaptcha *services.RecaptchaService) *MemberAuthPageController {
	return &MemberAuthPageController{recaptcha: recaptcha}
}

func (c *MemberAuthPageController) Register(ctx contractshttp.Context) contractshttp.Response {
	return ctx.Response().View().Make(
		"auth/register.tmpl",
		memberAuthViewData(ctx, c.recaptcha, "register"),
	)
}

func (c *MemberAuthPageController) Login(ctx contractshttp.Context) contractshttp.Response {
	return ctx.Response().View().Make(
		"auth/login.tmpl",
		memberAuthViewData(ctx, c.recaptcha, "login"),
	)
}

func (c *MemberAuthPageController) EmailVerificationStatus(
	ctx contractshttp.Context,
) contractshttp.Response {
	return ctx.Response().View().Make(
		"auth/email-verification-status.tmpl",
		memberAuthViewData(ctx, c.recaptcha, ""),
	)
}

func (c *MemberAuthPageController) PasswordReset(ctx contractshttp.Context) contractshttp.Response {
	return ctx.Response().View().Make(
		"auth/password-reset.tmpl",
		memberAuthViewData(ctx, c.recaptcha, ""),
	)
}

func (c *MemberAuthPageController) PasswordResetConfirm(
	ctx contractshttp.Context,
) contractshttp.Response {
	return ctx.Response().View().Make(
		"auth/password-reset-confirm.tmpl",
		memberAuthViewData(ctx, c.recaptcha, ""),
	)
}

func memberAuthViewData(
	ctx contractshttp.Context,
	recaptcha *services.RecaptchaService,
	action string,
) map[string]any {
	token := ""
	if ctx.Request().HasSession() {
		token = ctx.Request().Session().Token()
	}

	return map[string]any{
		"csrfToken":         token,
		"recaptchaRequired": recaptcha != nil && recaptcha.IsRequired(action),
		"recaptchaSiteKey":  recaptchaSiteKey(recaptcha),
		"recaptchaAction":   action,
	}
}

func recaptchaSiteKey(recaptcha *services.RecaptchaService) string {
	if recaptcha == nil {
		return ""
	}
	return recaptcha.SiteKey()
}
