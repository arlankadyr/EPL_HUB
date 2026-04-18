package models

type Player struct {
	ID            int    `json:"id" bson:"_id,omitempty"`
	Name          string `json:"name" bson:"name"`
	Position      string `json:"position" bson:"position"`
	TeamID        int    `json:"team_id" bson:"team_id"`
	Goals         int    `json:"goals" bson:"goals"`
	Assists       int    `json:"assists" bson:"assists"`
	MatchesPlayed int    `json:"matches_played" bson:"matches_played"`
	Icon          string `json:"icon" bson:"icon"`
}