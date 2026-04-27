package main

import (
	"log"

	"doauth/internal/config"
	"doauth/internal/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found")
	}

	config.dbConnect()
	app := fiber.New()
	routes.SetupRoutes(app)
	log.fatal(app.Listen(":3000"))
}

package main



