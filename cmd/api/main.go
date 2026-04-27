package main

import (
	"log"

	"doauth/internal/config"
	"doauth/internal/models"
	"doauth/internal/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found")
	}

	config.DbConnect()
	err := models.CreateUserIndexes(config.UserCollection)
	if err != nil {
		log.Fatal("Failed to create indexes:", err)
	}

	app := fiber.New()
	routes.SetupRoutes(app)
	log.Fatal(app.Listen(":3000"))
}