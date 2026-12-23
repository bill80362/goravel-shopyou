package middleware

import (
	"encoding/json"
	"net/http"
	"strconv"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/models"
	"goravel/app/repositories"
	"goravel/app/services"
)

type MemberContextKey struct{}

type MemberSessionMiddleware struct {
	sessionService   *services.MemberSessionService
	memberRepository *repositories.MemberRepository
}

func NewMemberSessionMiddleware(
	sessionService *services.MemberSessionService,
	memberRepository *repositories.MemberRepository,
) *MemberSessionMiddleware {
	return &MemberSessionMiddleware{
		sessionService:   sessionService,
		memberRepository: memberRepository,
	}
}

func (m *MemberSessionMiddleware) Signature() string {
	return "member:session"
}

func (m *MemberSessionMiddleware) Handle(ctx contractshttp.Context) {
	if !ctx.Request().HasSession() || !ctx.Request().Session().Has("member_id") {
		ctx.Request().Abort(http.StatusUnauthorized)
		return
	}

	memberID, ok := uint64Value(ctx.Request().Session().Get("member_id"))
	if !ok {
		m.invalidate(ctx)
		return
	}
	session, err := m.sessionService.Touch(ctx.Request().Session().GetID())
	if err != nil || session.MemberID != memberID {
		m.invalidate(ctx)
		return
	}
	member, err := m.memberRepository.FindByID(memberID)
	if err != nil || member.DisabledAt != nil || member.AnonymizedAt != nil {
		m.invalidate(ctx)
		return
	}

	ctx.WithValue(MemberContextKey{}, member)
	ctx.Request().Next()
}

func (m *MemberSessionMiddleware) invalidate(ctx contractshttp.Context) {
	_ = ctx.Request().Session().Invalidate()
	ctx.Request().Abort(http.StatusUnauthorized)
}

type GuestMemberMiddleware struct {
	sessionService *services.MemberSessionService
}

func NewGuestMemberMiddleware(sessionService *services.MemberSessionService) *GuestMemberMiddleware {
	return &GuestMemberMiddleware{sessionService: sessionService}
}

func (m *GuestMemberMiddleware) Signature() string {
	return "member:guest"
}

func (m *GuestMemberMiddleware) Handle(ctx contractshttp.Context) {
	if ctx.Request().HasSession() && ctx.Request().Session().Has("member_id") {
		_, err := m.sessionService.Resolve(ctx.Request().Session().GetID())
		if err == nil {
			_ = ctx.Response().Redirect(http.StatusFound, "/member/status")
			return
		}
		_ = ctx.Request().Session().Invalidate()
	}
	ctx.Request().Next()
}

func uint64Value(value any) (uint64, bool) {
	switch typed := value.(type) {
	case uint64:
		return typed, true
	case int:
		if typed >= 0 {
			return uint64(typed), true
		}
	case float64:
		if typed >= 0 {
			return uint64(typed), true
		}
	case json.Number:
		parsed, err := strconv.ParseUint(string(typed), 10, 64)
		return parsed, err == nil
	case string:
		parsed, err := strconv.ParseUint(typed, 10, 64)
		return parsed, err == nil
	}

	return 0, false
}

func MemberFromContext(ctx contractshttp.Context) (*models.Member, bool) {
	member, ok := ctx.Value(MemberContextKey{}).(*models.Member)
	return member, ok
}
