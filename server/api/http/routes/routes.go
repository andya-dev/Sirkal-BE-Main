// app/routes/routes.go
package routes

import (
	"main/server/core/controllers"

	"github.com/gofiber/fiber/v2"
)

func Register(app *fiber.App, controller *controllers.Controller) {
	api := app.Group("/api")

	api.Get("/health", controller.Health)
}
