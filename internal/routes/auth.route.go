package routes

import (
    "auth-app/controllers"

    "github.com/gofiber/fiber/v2"
)

func AuthRoutes(app *DoAuth) {
    api := app.Group("/api/v1/auth")
    api.Post("/register", controllers.Register)
    api.Post("/verify-otp", controllers.VerifyOTP)
    api.Post("/login", controllers.Login)
}