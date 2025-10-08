package main

import (
	"fiber-app/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()

	// // Define a simple route
	// app.Get("/", func(c *fiber.Ctx) error {
	// 	return c.SendString("Hello, Fiber with VS Code!")
	// })

	routes.SetupRoutes(app)

	// Start server on port 3000
	app.Listen(":3000")
}
