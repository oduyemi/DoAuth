package routes

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *DoAuth) {
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Welcome to DoAuth API!")
	})
}