package models

import (
	"time"
)

type SkinType string

const (
	SkinTypeOily        SkinType = "oily"
	SkinTypeDry         SkinType = "dry"
	SkinTypeCombination SkinType = "combination"
	SkinTypeNormal      SkinType = "normal"
	SkinTypeSensitive   SkinType = "sensitive"
)

type User struct {
	ID          string `json:"id" bson:"_id"`
	Email       string `json:"email" bson:"email" binding:"required,email"`
	Password    string `json:"-" bson:"password" binding:"required,min=6"`
	FirstName   string `json:"first_name" bson:"first_name"`
	LastName    string `json:"last_name" bson:"last_name"`
	PhoneNumber string `json:"phone_number" bson:"phone_number"`
	Avatar      string `json:"avatar" bson:"avatar"`
	Role        string `json:"role" bson:"role"`

	// Beauty Profile
	SkinType     SkinType `json:"skin_type" bson:"skin_type"`
	SkinConcerns []string `json:"skin_concerns" bson:"skin_concerns"`
	ShadeMatch   string   `json:"shade_match" bson:"shade_match"`

	// Preferences
	Wishlist  []string  `json:"wishlist" bson:"wishlist"`
	Addresses []Address `json:"addresses" bson:"addresses"`

	IsActive  bool      `json:"is_active" bson:"is_active"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
}

type Address struct {
	ID           string `json:"id" bson:"_id,omitempty"`
	Label        string `json:"label" bson:"label"`
	FullName     string `json:"full_name" bson:"full_name"`
	PhoneNumber  string `json:"phone_number" bson:"phone_number"`
	AddressLine1 string `json:"address_line1" bson:"address_line1"`
	AddressLine2 string `json:"address_line2" bson:"address_line2"`
	City         string `json:"city" bson:"city"`
	State        string `json:"state" bson:"state"`
	Country      string `json:"country" bson:"country"`
	PostalCode   string `json:"postal_code" bson:"postal_code"`
	IsDefault    bool   `json:"is_default" bson:"is_default"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=6"`
	FirstName   string `json:"first_name" binding:"required"`
	LastName    string `json:"last_name" binding:"required"`
	PhoneNumber string `json:"phone_number"`
}

type AuthResponse struct {
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	User         User      `json:"user"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type UpdateUserRequest struct {
	FirstName    string   `json:"first_name"`
	LastName     string   `json:"last_name"`
	PhoneNumber  string   `json:"phone_number"`
	Avatar       string   `json:"avatar"`
	SkinType     string   `json:"skin_type"`
	SkinConcerns []string `json:"skin_concerns"`
	ShadeMatch   string   `json:"shade_match"`
}

type UpdatePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}
