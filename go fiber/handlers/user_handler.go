package handlers

import (
	"encoding/json"
	"fiber-app/models"
	"fiber-app/services"
	"fiber-app/utils"
	"os"

	"github.com/gofiber/fiber/v2"
)

// var validate=validator.New()

func GetUsers(c *fiber.Ctx) error {
	users := services.GetAllUsers()
	return c.JSON(users)
}

func CreateUsers(c *fiber.Ctx) error {
	var req models.User
	// var body Request
	// fmt.Println(body)
	// log.Fatal(body)
	// panic(body)
	// if _, err := strconv.Atoi(&req.Age); err != nil {
	// 	return c.Status(400).JSON(fiber.Map{"error": "age must be a number, got "})
	// }

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "something wrong with json"})
	}
	// if body.Name == "" {
	// 	fmt.Println("masuk sini")
	// 	return c.Status(400).JSON(fiber.Map{"error": "Invalid name"})
	// }
	// Validate with custom messages
	if errors := utils.ValidateStruct(req); errors != nil {
		return c.Status(400).JSON(fiber.Map{
			"validation_errors": errors,
		})
	}
	user := services.CreateUsers(req)
	// File path
	filePath := "resources/users.json"
	// Save back to file
	updated, err := json.MarshalIndent(user, "", "  ")
	if err != nil {
		return c.Status(500).SendString("Error marshaling JSON: " + err.Error())
	}
	if err := os.WriteFile(filePath, updated, 0644); err != nil {
		return c.Status(500).SendString("Error saving file: " + err.Error())
	}

	message := "data " + req.Name + " success saved"
	return c.JSON(fiber.Map{
		"status":  200,
		"message": message,
	})
}

func ExportUsers(c *fiber.Ctx) error {
	users := services.GetAllUsers()

	c.Set("Content-Type", "application/json")
	c.Set("Content-Disposition", "attachment; filename=data.json")

	return c.JSON(users)
}

func ImportUsers(c *fiber.Ctx) error {
	// Get uploaded file (form field name = "file")
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(400).SendString("File upload error: " + err.Error())
	}
	// Save to resources folder permanently (fixed filename users.json)
	savePath := "./resources/users.json"

	if err := c.SaveFile(file, savePath); err != nil {
		return c.Status(500).SendString("Could not save file: " + err.Error())
	}

	// Read the saved file back
	content, err := os.ReadFile(savePath)
	if err != nil {
		return c.Status(500).SendString("Error reading saved file: " + err.Error())
	}

	// Parse JSON into struct
	var users []models.User
	if err := json.Unmarshal(content, &users); err != nil {
		return c.Status(400).SendString("Invalid JSON format: " + err.Error())
	}

	for _, u := range users {
		services.CreateUsers(u)
	}

	// Respond with confirmation
	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "File saved as users.json",
		"count":   len(users),
		// "count": reflect.TypeOf(user).NumField(),
		"data": users,
	})
}
