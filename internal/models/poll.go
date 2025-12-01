package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Poll struct {
	ID         primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Question   string             `json:"question" bson:"question" binding:"required"`
	Options    []PollOption       `json:"options" bson:"options"`
	TotalVotes int                `json:"total_votes" bson:"total_votes"`
	IsActive   bool               `json:"is_active" bson:"is_active"`
	EndsAt     *time.Time         `json:"ends_at,omitempty" bson:"ends_at,omitempty"`
	CreatedAt  time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at" bson:"updated_at"`
}

type PollOption struct {
	ID         primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Text       string             `json:"text" bson:"text"`
	VoteCount  int                `json:"vote_count" bson:"vote_count"`
	Percentage float64            `json:"percentage" bson:"percentage"`
}
