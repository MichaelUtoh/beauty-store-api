package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Cart struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID    primitive.ObjectID `json:"user_id" bson:"user_id"`
	Items     []CartItem         `json:"items" bson:"items"`
	Subtotal  float64            `json:"subtotal" bson:"subtotal"`
	Total     float64            `json:"total" bson:"total"`
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time          `json:"updated_at" bson:"updated_at"`
}

type CartItem struct {
	ProductID   primitive.ObjectID  `json:"product_id" bson:"product_id"`
	ProductName string              `json:"product_name" bson:"product_name"`
	Image       string              `json:"image" bson:"image"`
	VariantID   *primitive.ObjectID `json:"variant_id,omitempty" bson:"variant_id,omitempty"`
	VariantName string              `json:"variant_name" bson:"variant_name"`
	Price       float64             `json:"price" bson:"price"`
	Quantity    int                 `json:"quantity" bson:"quantity"`
	Subtotal    float64             `json:"subtotal" bson:"subtotal"`
}
