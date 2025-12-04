package models

import (
	"time"
)

type Cart struct {
	ID        string     `json:"id" bson:"_id,omitempty"`
	UserID    string     `json:"user_id" bson:"user_id"`
	Items     []CartItem `json:"items" bson:"items"`
	Subtotal  float64    `json:"subtotal" bson:"subtotal"`
	Total     float64    `json:"total" bson:"total"`
	CreatedAt time.Time  `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" bson:"updated_at"`
}

type CartItem struct {
	ProductID   string  `json:"product_id" bson:"product_id"`
	ProductName string  `json:"product_name" bson:"product_name"`
	Image       string  `json:"image" bson:"image"`
	VariantID   *string `json:"variant_id,omitempty" bson:"variant_id,omitempty"`
	VariantName string  `json:"variant_name" bson:"variant_name"`
	Price       float64 `json:"price" bson:"price"`
	Quantity    int     `json:"quantity" bson:"quantity"`
	Subtotal    float64 `json:"subtotal" bson:"subtotal"`
}

type AddToCartRequest struct {
	ProductID string  `json:"product_id" binding:"required"`
	VariantID *string `json:"variant_id"`
	Quantity  int     `json:"quantity" binding:"required,min=1"`
}

type UpdateCartItemRequest struct {
	Quantity  int     `json:"quantity" binding:"required,min=1"`
	VariantID *string `json:"variant_id"`
}
