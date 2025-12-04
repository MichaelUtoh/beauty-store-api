package models

import (
	"time"
)

type Wishlist struct {
	ID        string         `json:"id" bson:"_id,omitempty"`
	UserID    string         `json:"user_id" bson:"user_id"`
	Items     []WishlistItem `json:"items" bson:"items"`
	CreatedAt time.Time      `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time      `json:"updated_at" bson:"updated_at"`
}

type WishlistItem struct {
	ProductID   string    `json:"product_id" bson:"product_id"`
	ProductName string    `json:"product_name" bson:"product_name"`
	Image       string    `json:"image" bson:"image"`
	Price       float64   `json:"price" bson:"price"`
	Brand       string    `json:"brand" bson:"brand"`
	IsAvailable bool      `json:"is_available" bson:"is_available"`
	InStock     bool      `json:"in_stock" bson:"in_stock"`
	AddedAt     time.Time `json:"added_at" bson:"added_at"`
}

type AddToWishlistRequest struct {
	ProductID string `json:"product_id" binding:"required"`
}
