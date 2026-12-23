package controllers

import (
	"net/http"

	contractshttp "github.com/goravel/framework/contracts/http"

	membermiddleware "goravel/app/http/middleware"
	"goravel/app/services"
)

type MemberStatusController struct {
	service *services.MemberStatusService
}

func NewMemberStatusController(service *services.MemberStatusService) *MemberStatusController {
	return &MemberStatusController{service: service}
}

func (c *MemberStatusController) Show(ctx contractshttp.Context) contractshttp.Response {
	member, ok := membermiddleware.MemberFromContext(ctx)
	if !ok {
		return ctx.Response().Json(http.StatusUnauthorized, contractshttp.Json{"message": "請先登入"})
	}

	status, err := c.service.Build(member)
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, contractshttp.Json{
			"message": "系統暫時無法處理請求",
		})
	}
	return ctx.Response().Json(http.StatusOK, status)
}
