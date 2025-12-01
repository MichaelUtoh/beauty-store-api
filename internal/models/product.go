package models

import (
	"time"
)

type Product struct {
	ID           string `json:"id" bson:"_id,omitempty"`
	Name         string `json:"name" bson:"name" binding:"required"`
	Description  string `json:"description" bson:"description"`
	CategoryID   string `json:"category_id" bson:"category_id"`
	CategoryName string `json:"category_name" bson:"category_name"`

	Price          float64 `json:"price" bson:"price" binding:"required"`
	CompareAtPrice float64 `json:"compare_at_price" bson:"compare_at_price"`
	Currency       string  `json:"currency" bson:"currency"`

	Images    []string `json:"images" bson:"images"`
	Thumbnail string   `json:"thumbnail" bson:"thumbnail"`

	// Inventory
	SKU           string `json:"sku" bson:"sku"`
	Stock         int    `json:"stock" bson:"stock"`
	LowStockAlert int    `json:"low_stock_alert" bson:"low_stock_alert"`

	// Product Details
	Brand       string   `json:"brand" bson:"brand"`
	Ingredients []string `json:"ingredients" bson:"ingredients"`
	HowToUse    string   `json:"how_to_use" bson:"how_to_use"`

	// Categorization
	Tags      []string   `json:"tags" bson:"tags"`
	SkinTypes []SkinType `json:"skin_types" bson:"skin_types"`
	Concerns  []string   `json:"concerns" bson:"concerns"`

	// Variants (for shades, sizes)
	Variants []ProductVariant `json:"variants" bson:"variants"`

	// Metrics
	Rating      float64 `json:"rating" bson:"rating"`
	ReviewCount int     `json:"review_count" bson:"review_count"`
	SalesCount  int     `json:"sales_count" bson:"sales_count"`
	ViewCount   int     `json:"view_count" bson:"view_count"`

	// Status
	IsFeatured bool `json:"is_featured" bson:"is_featured"`
	IsTrending bool `json:"is_trending" bson:"is_trending"`
	IsActive   bool `json:"is_active" bson:"is_active"`

	User      string    `json:"user" bson:"user,omitempty"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
}

type ProductVariant struct {
	ID    string  `json:"id" bson:"_id,omitempty"`
	Name  string  `json:"name" bson:"name"`
	Value string  `json:"value" bson:"value"`
	SKU   string  `json:"sku" bson:"sku"`
	Price float64 `json:"price" bson:"price"`
	Stock int     `json:"stock" bson:"stock"`
	Image string  `json:"image" bson:"image"`
}
