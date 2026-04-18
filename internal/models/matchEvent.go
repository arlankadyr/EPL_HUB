package models

import "time"

type MatchEvent struct {
	ID              int       `json:"id" bson:"_id,omitempty"`
	MatchID         int       `json:"match_id" bson:"match_id"`
	UserID          int       `json:"user_id" bson:"user_id"`
	UserDisplayName string    `json:"user_display_name" bson:"-"`
	UserRole        string    `json:"user_role" bson:"-"`
	Type            string    `json:"type" bson:"type"`
	Content         string    `json:"content" bson:"content"`
	Minute          int       `json:"minute" bson:"minute"`
	CreatedAt       time.Time `json:"created_at" bson:"created_at"`
}

