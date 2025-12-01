package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Guide struct {
	ID              primitive.ObjectID   `json:"id" bson:"_id,omitempty"`
	Title           string               `json:"title" bson:"title" binding:"required"`
	Description     string               `json:"description" bson:"description"`
	Content         string               `json:"content" bson:"content"`
	Images          []string             `json:"images" bson:"images"`
	Thumbnail       string               `json:"thumbnail" bson:"thumbnail"`
	Duration        string               `json:"duration" bson:"duration"`
	Tags            []string             `json:"tags" bson:"tags"`
	RelatedProducts []primitive.ObjectID `json:"related_products" bson:"related_products"`
	ViewCount       int                  `json:"view_count" bson:"view_count"`
	IsActive        bool                 `json:"is_active" bson:"is_active"`
	CreatedAt       time.Time            `json:"created_at" bson:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at" bson:"updated_at"`
}
