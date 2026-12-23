package middleware

import (
	"net/http"

	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/models"
	"goravel/app/repositories"
	"goravel/app/services"
)

type AdminContextKey struct{}

type AdminSessionMiddleware struct {
	sessionService  *services.AdminSessionService
	adminRepository *repositories.AdminRepository
}

func NewAdminSessionMiddleware(
	sessionService *services.AdminSessionService,
	adminRepository *repositories.AdminRepository,
) *AdminSessionMiddleware {
	return &AdminSessionMiddleware{
		sessionService:  sessionService,
		adminRepository: adminRepository,
	}
}

func (m *AdminSessionMiddleware) Signature() string {
	return "admin:session"
}

func (m *AdminSessionMiddleware) Handle(ctx contractshttp.Context) {
	if !ctx.Request().HasSession() || !ctx.Request().Session().Has("admin_id") {
		ctx.Request().Abort(http.StatusUnauthorized)
		return
	}
	adminID, ok := uint64Value(ctx.Request().Session().Get("admin_id"))
	if !ok {
		m.invalidate(ctx)
		return
	}
	session, err := m.sessionService.Touch(ctx.Request().Session().GetID())
	if err != nil || session.AdminID != adminID {
		m.invalidate(ctx)
		return
	}
	admin, err := m.adminRepository.FindByID(adminID)
	if err != nil {
		m.invalidate(ctx)
		return
	}
	ctx.WithValue(AdminContextKey{}, admin)
	ctx.Request().Next()
}

func (m *AdminSessionMiddleware) invalidate(ctx contractshttp.Context) {
	_ = ctx.Request().Session().Invalidate()
	ctx.Request().Abort(http.StatusUnauthorized)
}

type GuestAdminMiddleware struct {
	sessionService *services.AdminSessionService
}

func NewGuestAdminMiddleware(sessionService *services.AdminSessionService) *GuestAdminMiddleware {
	return &GuestAdminMiddleware{sessionService: sessionService}
}

func (m *GuestAdminMiddleware) Signature() string {
	return "admin:guest"
}

func (m *GuestAdminMiddleware) Handle(ctx contractshttp.Context) {
	if ctx.Request().HasSession() && ctx.Request().Session().Has("admin_id") {
		_, err := m.sessionService.Resolve(ctx.Request().Session().GetID())
		if err == nil {
			_ = ctx.Response().Redirect(http.StatusFound, "/admin/status")
			return
		}
		_ = ctx.Request().Session().Invalidate()
	}
	ctx.Request().Next()
}

func AdminFromContext(ctx contractshttp.Context) (*models.Admin, bool) {
	admin, ok := ctx.Value(AdminContextKey{}).(*models.Admin)
	return admin, ok
}
