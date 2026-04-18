package models

import "time"

type Match struct {
	ID         int       `json:"id" bson:"_id,omitempty"`
	HomeTeamID int       `json:"home_team_id" bson:"home_team_id"`
	AwayTeamID int       `json:"away_team_id" bson:"away_team_id"`
	HomeScore  int       `json:"home_score" bson:"home_score"`
	AwayScore  int       `json:"away_score" bson:"away_score"`
	MatchDate  time.Time `json:"match_date" bson:"match_date"`
	Stadium    string    `json:"stadium" bson:"stadium"`
	Round      int       `json:"round" bson:"round"`
}