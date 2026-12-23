package controllers

import (
	"net/http"
	"strconv"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"

	membermiddleware "goravel/app/http/middleware"
	"goravel/app/services"
)

type LineLoginCompleter interface {
	Complete(profile *services.LineProfile) (*services.LineLoginResult, error)
}

type LineLoginController struct {
	provider       *services.LineOAuthProvider
	completer      LineLoginCompleter
	available      bool
	sessionService *services.MemberSessionService
	lineService    *services.LineLoginService
}

func NewLineLoginController(
	provider *services.LineOAuthProvider,
	completer LineLoginCompleter,
	available bool,
	sessionService *services.MemberSessionService,
	lineService *services.LineLoginService,
) *LineLoginController {
	return &LineLoginController{
		provider:       provider,
		completer:      completer,
		available:      available,
		sessionService: sessionService,
		lineService:    lineService,
	}
}

func (c *LineLoginController) Begin(ctx contractshttp.Context) contractshttp.Response {
	return c.begin(ctx, "login")
}

func (c *LineLoginController) BeginForDeletion(ctx contractshttp.Context) contractshttp.Response {
	member, ok := membermiddleware.MemberFromContext(ctx)
	if !ok {
		return ctx.Response().Json(http.StatusUnauthorized, contractshttp.Json{"message": "請先登入"})
	}
	ctx.Request().Session().Put("line_oauth_expected_member_id", strconv.FormatUint(member.ID, 10))
	return c.begin(ctx, "delete")
}

func (c *LineLoginController) begin(
	ctx contractshttp.Context,
	purpose string,
) contractshttp.Response {
	if !c.available {
		return ctx.Response().Json(http.StatusServiceUnavailable, contractshttp.Json{
			"message": "LINE Login 暫時無法使用",
		})
	}
	state, err := services.NewLineOAuthState(time.Now().UTC(), 10*time.Minute)
	if err != nil {
		return lineOAuthError(ctx, err)
	}
	authorizationURL, err := c.provider.AuthorizationURL(state.State, state.Nonce)
	if err != nil {
		return lineOAuthError(ctx, err)
	}

	session := ctx.Request().Session()
	session.Put("line_oauth_state", state.State)
	session.Put("line_oauth_nonce", state.Nonce)
	session.Put("line_oauth_expires_at", state.ExpiresAt.Format(time.RFC3339Nano))
	session.Put("line_oauth_purpose", purpose)
	if err := session.Save(); err != nil {
		return lineOAuthError(ctx, err)
	}

	return ctx.Response().Redirect(http.StatusFound, authorizationURL)
}

func (c *LineLoginController) Callback(ctx contractshttp.Context) contractshttp.Response {
	session := ctx.Request().Session()
	stateValue, ok := session.Pull("line_oauth_state").(string)
	nonceValue, nonceOK := session.Pull("line_oauth_nonce").(string)
	expiresValue, expiresOK := session.Pull("line_oauth_expires_at").(string)
	purpose, _ := session.Pull("line_oauth_purpose").(string)
	expectedMemberID, _ := session.Pull("line_oauth_expected_member_id").(string)
	_ = session.Save()
	if !ok || !nonceOK || !expiresOK {
		return lineOAuthBadRequest(ctx)
	}
	expiresAt, err := time.Parse(time.RFC3339Nano, expiresValue)
	if err != nil {
		return lineOAuthBadRequest(ctx)
	}
	state := &services.LineOAuthState{
		State:     stateValue,
		Nonce:     nonceValue,
		ExpiresAt: expiresAt,
	}
	callbackState := ctx.Request().Query("state")
	if err := state.Consume(callbackState, time.Now().UTC()); err != nil {
		return lineOAuthBadRequest(ctx)
	}

	profile, err := c.provider.Exchange(ctx.Request().Query("code"))
	if err != nil || profile.Nonce != nonceValue {
		return lineOAuthBadRequest(ctx)
	}
	if c.completer == nil {
		return ctx.Response().Json(http.StatusServiceUnavailable, contractshttp.Json{
			"message": "LINE Login 暫時無法使用",
		})
	}
	result, err := c.completer.Complete(profile)
	if err != nil {
		return lineOAuthError(ctx, err)
	}
	if !result.SessionEligible {
		return ctx.Response().Redirect(http.StatusFound, "/email/verify/status")
	}
	if err := startMemberSession(ctx, c.sessionService, result.Member, false); err != nil {
		return lineOAuthError(ctx, err)
	}
	if purpose == "delete" {
		if expectedMemberID != strconv.FormatUint(result.Member.ID, 10) {
			_ = ctx.Request().Session().Invalidate()
			return lineOAuthBadRequest(ctx)
		}
		ctx.Request().Session().Put(
			"line_delete_reauthenticated_at",
			time.Now().UTC().Format(time.RFC3339Nano),
		)
		_ = ctx.Request().Session().Save()
		return ctx.Response().Redirect(http.StatusFound, "/member/delete")
	}

	return ctx.Response().Redirect(http.StatusFound, "/member/status")
}

func (c *LineLoginController) VerifyBinding(ctx contractshttp.Context) contractshttp.Response {
	if c.lineService == nil {
		return lineOAuthBadRequest(ctx)
	}
	if err := c.lineService.VerifyLineBinding(ctx.Request().Route("token")); err != nil {
		return lineOAuthBadRequest(ctx)
	}

	return ctx.Response().Redirect(http.StatusFound, "/member/status")
}

func lineOAuthBadRequest(ctx contractshttp.Context) contractshttp.Response {
	return ctx.Response().Json(http.StatusBadRequest, contractshttp.Json{
		"message": "LINE Login callback 無效",
	})
}

func lineOAuthError(ctx contractshttp.Context, _ error) contractshttp.Response {
	return ctx.Response().Json(http.StatusBadGateway, contractshttp.Json{
		"message": "LINE Login 暫時無法使用",
	})
}
