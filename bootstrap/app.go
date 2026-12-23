package bootstrap

import (
	contractsfoundation "github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/contracts/foundation/configuration"
	"github.com/goravel/framework/foundation"
	httpmiddleware "github.com/goravel/framework/http/middleware"
	sessionmiddleware "github.com/goravel/framework/session/middleware"

	"goravel/config"
	"goravel/routes"
)

func Boot() contractsfoundation.Application {
	return foundation.Setup().
		WithMigrations(Migrations).
		WithSeeders(Seeders).
		WithMiddleware(func(handler configuration.Middleware) {
			handler.Use(
				sessionmiddleware.StartSession(),
				httpmiddleware.VerifyCsrfToken(),
			)
		}).
		WithRouting(func() {
			routes.Web()
			routes.Grpc()
		}).
		WithCommands(Commands).
		WithProviders(Providers).
		WithConfig(config.Boot).
		Create()
}
