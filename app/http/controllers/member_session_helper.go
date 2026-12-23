package controllers

import (
	contractshttp "github.com/goravel/framework/contracts/http"

	"goravel/app/models"
	"goravel/app/services"
)

func startMemberSession(
	ctx contractshttp.Context,
	sessionService *services.MemberSessionService,
	member *models.Member,
	remember bool,
) error {
	applicationSession := ctx.Request().Session()
	if err := applicationSession.Regenerate(true); err != nil {
		return err
	}
	if _, err := sessionService.Start(member.ID, applicationSession.GetID(), remember); err != nil {
		return err
	}
	applicationSession.Put("member_id", member.ID)

	return applicationSession.Save()
}
