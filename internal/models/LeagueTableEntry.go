package models

type LeagueTableEntry struct {
	ID            int    `json:"id" bson:"_id,omitempty"`
	TeamID        int    `json:"team_id" bson:"team_id"`
	TeamName      string `json:"team_name" bson:"team_name"`
	Wins          int    `json:"wins" bson:"wins"`
	Losses        int    `json:"losses" bson:"losses"`
	Draws         int    `json:"draws" bson:"draws"`
	GoalsFor      int    `json:"goals_for" bson:"goals_for"`
	GoalsAgainst  int    `json:"goals_against" bson:"goals_against"`
	Points        int    `json:"points" bson:"points"`
	GoalDiff      int    `json:"goal_difference" bson:"goal_difference"`
	MatchesPlayed int    `json:"matches_played" bson:"matches_played"`
}	