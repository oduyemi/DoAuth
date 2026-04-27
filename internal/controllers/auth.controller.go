package controllers

import (
    "doauth/internal/models"
	"doauth/internal/repository"
    "doauth/internal/services"
    "doauth/pkg/utils"
    "context"
    "time"
    "github.com/gofiber/fiber/v2"
    "go.mongodb.org/mongo-driver/bson"
)




// Register
func Register(c *fiber.Ctx) error {
	collection := repository.GetUserCollection()
    var body struct {
        Name            string
        Email           string
        Password        string
        ConfirmPassword string
    }

    if err := c.BodyParser(&body); err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "All fields are required!"})
    }

    if body.Password != body.ConfirmPassword {
        return c.Status(400).JSON(fiber.Map{"error": "Passwords must match"})
    }

    var existing models.User
    err := collection.FindOne(context.Background(), bson.M{"email": body.Email}).Decode(&existing)
    if err == nil {
        return c.Status(400).JSON(fiber.Map{"error": "Email already exists"})
    }

    hashed, err := utils.HashPassword(body.Password)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": "Failed to hash password"})
    }

    otp, err := services.GenerateOTP()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate OTP"})
	}

    user := models.User{
        Name:         body.Name,
        Email:        body.Email,
        Password:     hashed,
        IsVerified:   false,
        OTP:          otp,
        OTPExpiresAt: time.Now().Add(5 * time.Minute),
        CreatedAt:    time.Now(),
    }

    _, err = collection.InsertOne(context.Background(), user)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": "User creation failed"})
    }

    return c.JSON(fiber.Map{
        "message": "Registered. Verify OTP",
        "otp":     otp, 
    })
}

// Verify OTP
func VerifyOTP(c *fiber.Ctx) error {
	collection := repository.GetUserCollection()
    var body struct {
        Email string
        OTP   string
    }

    c.BodyParser(&body)
    var user models.User
    collection.FindOne(context.Background(), bson.M{"email": body.Email}).Decode(&user)
    if user.OTP != body.OTP || time.Now().After(user.OTPExpiresAt) {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid OTP"})
    }

    collection.UpdateOne(context.Background(),
        bson.M{"email": body.Email},
        bson.M{"$set": bson.M{"is_verified": true}},
    )

    return c.JSON(fiber.Map{"message": "Verified"})
}

// Login
func Login(c *fiber.Ctx) error {
	collection := repository.GetUserCollection()
    var body struct {
        Email    string
        Password string
    }

    c.BodyParser(&body)
    var user models.User
    err := collection.FindOne(context.Background(), bson.M{"email": body.Email}).Decode(&user)
    if err != nil {
        return c.Status(400).JSON(fiber.Map{"error": "User not found"})
    }

    if !utils.CheckPassword(user.Password, body.Password) {
        return c.Status(400).JSON(fiber.Map{"error": "Invalid credentials"})
    }

    if !user.IsVerified {
        return c.Status(403).JSON(fiber.Map{"error": "Verify OTP first"})
    }

	collection.UpdateOne(context.Background(),
		bson.M{"_id": user.ID},
		bson.M{"$set": bson.M{"last_login": time.Now()}},
	)

    token, _ := services.GenerateJWT(user.ID.Hex())

    return c.JSON(fiber.Map{"token": token})
}