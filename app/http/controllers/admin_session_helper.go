package controllers

import (
	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/models"
	"goravel/app/services"
)

func startAdminSession(
	ctx contractshttp.Context,
	sessionService *services.AdminSessionService,
	admin *models.Admin,
) error {
	applicationSession := ctx.Request().Session()
	if err := applicationSession.Regenerate(true); err != nil {
		return err
	}
	if _, err := sessionService.Start(admin.ID, applicationSession.GetID()); err != nil {
		return err
	}
	applicationSession.Put("admin_id", admin.ID)
	return applicationSession.Save()
}
