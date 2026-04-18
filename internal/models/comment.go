package models

import "time"

type Comment struct {
	ID        int       `json:"id" bson:"_id,omitempty"`
	MatchID   int       `json:"match_id" bson:"match_id"`
	NewsID    int       `json:"news_id" bson:"news_id"`
	UserID    int       `json:"user_id" bson:"user_id"`
	Content   string    `json:"content" bson:"content"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
}

