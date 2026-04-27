package models

import (
    "time"
    "go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
    ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
    Name         string             `bson:"name"`
    Email        string             `bson:"email"`
    Password     string             `bson:"password"`
    IsVerified   bool               `bson:"is_verified"`
    OTP          string             `bson:"otp,omitempty"`
    OTPExpiresAt time.Time          `bson:"otp_expires_at,omitempty"`
    CreatedAt    time.Time          `bson:"created_at"`
	LastLogin    time.Time          `bson:"last_login"`
}