package services

import (
	"encoding/json"
	"fiber-app/models"
	"os"
)

var users = []models.User{}

func GetAllUsers() []models.User {
	// File path
	filePath := "resources/users.json"

	// Read existing users
	if data, err := os.ReadFile(filePath); err == nil {
		_ = json.Unmarshal(data, &users) // ignore error if empty file
	}

	return users
}

func CreateUsers(d models.User) []models.User {
	GetAllUsers()

	user := models.User{
		ID:    len(users) + 1,
		Name:  d.Name,
		Email: d.Email,
		Age:   d.Age,
	}
	users = append(users, user)

	return users
}
