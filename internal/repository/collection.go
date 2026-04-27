package repository

import (
	"doauth/internal/config"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetUserCollection() *mongo.Collection {
	return config.DB.Collection("users")
}