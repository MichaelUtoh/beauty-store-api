package models

import (
	"time"
)

type Category struct {
	ID          string    `json:"id" bson:"_id,omitempty"`
	Name        string    `json:"name" bson:"name" binding:"required"`
	Slug        string    `json:"slug" bson:"slug"`
	Description string    `json:"description" bson:"description"`
	Image       string    `json:"image" bson:"image"`
	Icon        string    `json:"icon" bson:"icon"`
	ParentID    *string   `json:"parent_id,omitempty" bson:"parent_id,omitempty"`
	Order       int       `json:"order" bson:"order"`
	IsActive    bool      `json:"is_active" bson:"is_active"`
	CreatedAt   time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" bson:"updated_at"`
}

type NewCategoryRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Icon        string  `json:"icon"`
	ParentID    *string `json:"parent_id"`
	Order       int     `json:"order"`
}
