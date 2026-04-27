package routes

import (
	"doauth/internal/controllers"
	"github.com/gofiber/fiber/v2"
)

func AuthRoutes(app *fiber.App) {
	api := app.Group("/api/v1/auth")

	api.Post("/register", controllers.Register)
	api.Post("/verify-otp", controllers.VerifyOTP)
	api.Post("/login", controllers.Login)
}