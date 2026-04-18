package models

type Team struct {
	ID      int    `json:"id" bson:"_id,omitempty"`
	Name    string `json:"name" bson:"name"`
	Stadium string `json:"stadium" bson:"stadium"`
	City    string `json:"city" bson:"city"`
	Coach   string `json:"coach" bson:"coach"`
	Icon    string `json:"icon" bson:"icon"`
}