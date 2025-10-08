package handlers

import "github.com/gofiber/fiber/v2"

func InitImport(c *fiber.Ctx) error {
	return c.JSON("", "")
}
