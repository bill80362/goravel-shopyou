package routes

import (
	"goravel/app/facades"
	"goravel/app/http/controllers"
	"goravel/app/services"
)

func Web() {
	homeController := controllers.NewHomeController()
	healthController := controllers.NewHealthController(services.NewHealthService(facades.DB()))

	facades.Route().Get("/", homeController.Index)
	facades.Route().Get("/health", healthController.Show)
}
