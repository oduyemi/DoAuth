package controllers

import (
	"context"
	"strings"
	"time"

	"doauth/internal/models"
	"doauth/internal/repository"
	"doauth/internal/services"
	"doauth/pkg/utils"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)


// REGISTER 
func Register(c *fiber.Ctx) error {
	collection := repository.GetUserCollection()

	var body struct {
		Name            string
		Email           string
		Password        string
		ConfirmPassword string
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	email := strings.ToLower(strings.TrimSpace(body.Email))

	if body.Name == "" || email == "" || body.Password == "" || body.ConfirmPassword == "" {
		return c.Status(400).JSON(fiber.Map{"error": "All fields are required"})
	}

	if body.Password != body.ConfirmPassword {
		return c.Status(400).JSON(fiber.Map{"error": "Passwords must match"})
	}

	hashed, err := utils.HashPassword(body.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to hash password"})
	}

	otp, _ := services.GenerateOTP()

	user := models.User{
		Name:         strings.TrimSpace(body.Name),
		Email:        email,
		Password:     hashed,
		IsVerified:   false,
		OTP:          otp,
		OTPExpiresAt: time.Now().Add(5 * time.Minute),
		CreatedAt:    time.Now(),
	}

	_, err = collection.InsertOne(context.Background(), user)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return c.Status(400).JSON(fiber.Map{"error": "Email already exists"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "User creation failed"})
	}

	go services.SendOTPEmail(email, otp)

	return c.JSON(fiber.Map{"message": "OTP sent"})
}


// VERIFY OTP 
func VerifyOTP(c *fiber.Ctx) error {
	collection := repository.GetUserCollection()

	var body struct {
		Email string
		OTP   string
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	email := strings.ToLower(strings.TrimSpace(body.Email))

	var user models.User
	err := collection.FindOne(context.Background(), bson.M{"email": email}).Decode(&user)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "User not found"})
	}

	if user.IsVerified {
		return c.Status(400).JSON(fiber.Map{"error": "Already verified"})
	}

	if user.OTP != body.OTP {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid OTP"})
	}

	if time.Now().After(user.OTPExpiresAt) {
		return c.Status(400).JSON(fiber.Map{"error": "OTP expired"})
	}

	_, err = collection.UpdateOne(context.Background(),
		bson.M{"_id": user.ID},
		bson.M{
			"$set": bson.M{"is_verified": true},
			"$unset": bson.M{
				"otp": "",
				"otp_expires_at": "",
			},
		},
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Verification failed"})
	}

	return c.JSON(fiber.Map{"message": "Account verified"})
}


// LOGIN
func Login(c *fiber.Ctx) error {
	collection := repository.GetUserCollection()

	var body struct {
		Email    string
		Password string
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	email := strings.ToLower(strings.TrimSpace(body.Email))

	var user models.User
	err := collection.FindOne(context.Background(), bson.M{"email": email}).Decode(&user)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "User not found"})
	}

	if !utils.CheckPassword(user.Password, body.Password) {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid credentials"})
	}

	if !user.IsVerified {
		return c.Status(403).JSON(fiber.Map{"error": "Verify OTP first"})
	}

	accessToken, _ := services.GenerateAccessToken(user.ID.Hex())
	refreshToken, _ := services.GenerateRefreshToken(user.ID.Hex())

	collection.UpdateOne(context.Background(),
		bson.M{"_id": user.ID},
		bson.M{
			"$set": bson.M{
				"last_login":    time.Now(),
				"refresh_token": refreshToken,
			},
		},
	)

	return c.JSON(fiber.Map{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}


//  REFRESH TOKEN 
func RefreshToken(c *fiber.Ctx) error {
	collection := repository.GetUserCollection()

	var body struct {
		RefreshToken string
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	claims, err := services.ParseToken(body.RefreshToken)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid refresh token"})
	}

	userID := claims["user_id"].(string)
	objID, _ := primitive.ObjectIDFromHex(userID)
	var user models.User
	err = collection.FindOne(context.Background(), bson.M{"_id": objID}).Decode(&user)
	if err != nil || user.RefreshToken != body.RefreshToken {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid session"})
	}

	newAccess, _ := services.GenerateAccessToken(userID)

	return c.JSON(fiber.Map{"access_token": newAccess})
}

// RESEND OTP
func ResendOTP(c *fiber.Ctx) error {
	collection := repository.GetUserCollection()

	var body struct {
		Email string
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	email := strings.ToLower(strings.TrimSpace(body.Email))
	var user models.User
	err := collection.FindOne(context.Background(), bson.M{"email": email}).Decode(&user)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "User not found"})
	}

	if user.IsVerified {
		return c.Status(400).JSON(fiber.Map{"error": "User already verified"})
	}

	if time.Now().Before(user.OTPExpiresAt.Add(-4 * time.Minute)) {
		return c.Status(429).JSON(fiber.Map{"error": "Wait before requesting new OTP"})
	}

	otp, err := services.GenerateOTP()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate OTP"})
	}

	_, err = collection.UpdateOne(context.Background(),
		bson.M{"_id": user.ID},
		bson.M{
			"$set": bson.M{
				"otp":            otp,
				"otp_expires_at": time.Now().Add(5 * time.Minute),
			},
		},
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update OTP"})
	}

	go services.SendOTPEmail(email, otp)

	return c.JSON(fiber.Map{"message": "OTP resent"})
}


// LOGOUT 
func Logout(c *fiber.Ctx) error {
	collection := repository.GetUserCollection()

	userID := c.Locals("user_id").(string)
	objID, _ := primitive.ObjectIDFromHex(userID)

	collection.UpdateOne(context.Background(),
		bson.M{"_id": objID},
		bson.M{"$unset": bson.M{"refresh_token": ""}},
	)

	return c.JSON(fiber.Map{"message": "Logged out"})
}