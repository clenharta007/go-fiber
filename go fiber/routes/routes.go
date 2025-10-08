package routes

import (
	"fiber-app/handlers"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	api := app.Group("/api")

	api.Get("/users", handlers.GetUsers)
	api.Post("/users", handlers.CreateUsers)
	api.Get("/export", handlers.ExportUsers)
	api.Post("/import", handlers.ImportUsers)
	api.Get("/docs-export/:code", handlers.InitExport)
}
