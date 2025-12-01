package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Review struct {
	ID           primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	ProductID    primitive.ObjectID `json:"product_id" bson:"product_id"`
	UserID       primitive.ObjectID `json:"user_id" bson:"user_id"`
	UserName     string             `json:"user_name" bson:"user_name"`
	UserAvatar   string             `json:"user_avatar" bson:"user_avatar"`
	Rating       int                `json:"rating" bson:"rating" binding:"required,min=1,max=5"`
	Title        string             `json:"title" bson:"title"`
	Comment      string             `json:"comment" bson:"comment"`
	Images       []string           `json:"images" bson:"images"`
	IsVerified   bool               `json:"is_verified" bson:"is_verified"`
	HelpfulCount int                `json:"helpful_count" bson:"helpful_count"`
	CreatedAt    time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at" bson:"updated_at"`
}
