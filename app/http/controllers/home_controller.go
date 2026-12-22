package controllers

import (
	"github.com/goravel/framework/contracts/http"
)

type HomeController struct{}

func NewHomeController() *HomeController {
	return &HomeController{}
}

func (r *HomeController) Index(ctx http.Context) http.Response {
	return ctx.Response().Data(
		http.StatusOK,
		"text/html; charset=utf-8",
		[]byte("<!doctype html><html><head><meta charset=\"utf-8\"><title>ShopYou</title></head><body><h1>ShopYou</h1><p>Foundation is ready.</p></body></html>"),
	)
}
