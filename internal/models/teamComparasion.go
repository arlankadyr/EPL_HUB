package models

type TeamComparison struct {
	Team1          Team             `json:"team_1"`
	Team2          Team             `json:"team_2"`
	Team1Stats     LeagueTableEntry `json:"team_1_stats"`
	Team2Stats     LeagueTableEntry `json:"team_2_stats"`
	Team1Players   []Player         `json:"team_1_players"`
	Team2Players   []Player         `json:"team_2_players"`
	HeadToHead     []Match          `json:"head_to_head"`
}