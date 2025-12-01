package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
)

type Order struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	OrderNumber string             `json:"order_number" bson:"order_number"`
	UserID      primitive.ObjectID `json:"user_id" bson:"user_id"`

	Items []OrderItem `json:"items" bson:"items"`

	// Pricing
	Subtotal    float64 `json:"subtotal" bson:"subtotal"`
	ShippingFee float64 `json:"shipping_fee" bson:"shipping_fee"`
	Discount    float64 `json:"discount" bson:"discount"`
	Total       float64 `json:"total" bson:"total"`
	Currency    string  `json:"currency" bson:"currency"`

	// Shipping
	ShippingAddress Address `json:"shipping_address" bson:"shipping_address"`
	TrackingNumber  string  `json:"tracking_number" bson:"tracking_number"`

	// Status
	Status        OrderStatus `json:"status" bson:"status"`
	PaymentStatus string      `json:"payment_status" bson:"payment_status"`
	PaymentMethod string      `json:"payment_method" bson:"payment_method"`

	Notes     string    `json:"notes" bson:"notes"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
}

type OrderItem struct {
	ProductID   primitive.ObjectID  `json:"product_id" bson:"product_id"`
	ProductName string              `json:"product_name" bson:"product_name"`
	Image       string              `json:"image" bson:"image"`
	VariantID   *primitive.ObjectID `json:"variant_id,omitempty" bson:"variant_id,omitempty"`
	VariantName string              `json:"variant_name" bson:"variant_name"`
	Price       float64             `json:"price" bson:"price"`
	Quantity    int                 `json:"quantity" bson:"quantity"`
	Subtotal    float64             `json:"subtotal" bson:"subtotal"`
}
