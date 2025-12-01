package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Routine struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Name        string             `json:"name" bson:"name" binding:"required"`
	Description string             `json:"description" bson:"description"`
	Type        string             `json:"type" bson:"type"`
	Steps       []RoutineStep      `json:"steps" bson:"steps"`
	Image       string             `json:"image" bson:"image"`
	SkinTypes   []SkinType         `json:"skin_types" bson:"skin_types"`
	Tags        []string           `json:"tags" bson:"tags"`
	IsActive    bool               `json:"is_active" bson:"is_active"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at" bson:"updated_at"`
}

type RoutineStep struct {
	Order       int                 `json:"order" bson:"order"`
	Name        string              `json:"name" bson:"name"`
	Description string              `json:"description" bson:"description"`
	ProductID   *primitive.ObjectID `json:"product_id,omitempty" bson:"product_id,omitempty"`
	ProductName string              `json:"product_name" bson:"product_name"`
}
