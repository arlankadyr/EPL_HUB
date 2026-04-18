package store

import (
	"context"
	"time"

	"assignment3/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type StandingsRepository struct {
	collection *mongo.Collection
	counters   *CounterRepository
	teams      *mongo.Collection
}

func NewStandingsRepository(db *mongo.Database) *StandingsRepository {
	return &StandingsRepository{
		collection: db.Collection("league_table"),
		counters:   NewCounterRepository(db),
		teams:      db.Collection("teams"),
	}
}

func (r *StandingsRepository) GetStandings() ([]models.LeagueTableEntry, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	pipeline := mongo.Pipeline{
		{{Key: "$lookup", Value: bson.M{
			"from":         "teams",
			"localField":   "team_id",
			"foreignField": "_id",
			"as":           "team_info",
		}}},
		{{Key: "$unwind", Value: "$team_info"}},
		{{Key: "$project", Value: bson.M{
			"_id":           1,
			"team_id":       1,
			"team_name":     "$team_info.name",
			"wins":          1,
			"losses":        1,
			"draws":         1,
			"goals_for":     1,
			"goals_against": 1,
			"points":        1,
		}}},
		{{Key: "$sort", Value: bson.D{
			{Key: "points", Value: -1},
			{Key: "goal_difference", Value: -1},
		}}},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	standings := make([]models.LeagueTableEntry, 0)
	if err := cursor.All(ctx, &standings); err != nil {
		return nil, err
	}

	for i := range standings {
		standings[i].GoalDiff = standings[i].GoalsFor - standings[i].GoalsAgainst
		standings[i].MatchesPlayed = standings[i].Wins + standings[i].Losses + standings[i].Draws
	}

	return standings, nil
}

func (r *StandingsRepository) GetTeamStats(teamID int) (*models.LeagueTableEntry, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"team_id": teamID}}},
		{{Key: "$lookup", Value: bson.M{
			"from":         "teams",
			"localField":   "team_id",
			"foreignField": "_id",
			"as":           "team_info",
		}}},
		{{Key: "$unwind", Value: "$team_info"}},
		{{Key: "$project", Value: bson.M{
			"_id":           1,
			"team_id":       1,
			"team_name":     "$team_info.name",
			"wins":          1,
			"losses":        1,
			"draws":         1,
			"goals_for":     1,
			"goals_against": 1,
			"points":        1,
		}}},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if cursor.Next(ctx) {
		var entry models.LeagueTableEntry
		if err := cursor.Decode(&entry); err != nil {
			return nil, err
		}
		entry.GoalDiff = entry.GoalsFor - entry.GoalsAgainst
		entry.MatchesPlayed = entry.Wins + entry.Losses + entry.Draws
		return &entry, nil
	}

	return nil, mongo.ErrNoDocuments
}

func (r *StandingsRepository) Create(entry *models.LeagueTableEntry) (*models.LeagueTableEntry, error) {
	id, err := r.counters.GetNextID("league_table")
	if err != nil {
		return nil, err
	}
	entry.ID = id

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = r.collection.InsertOne(ctx, entry)
	if err != nil {
		return nil, err
	}
	
	return entry, nil
}

func (r *StandingsRepository) Update(entry *models.LeagueTableEntry) (*models.LeagueTableEntry, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.collection.UpdateOne(ctx, bson.M{"team_id": entry.TeamID}, bson.M{"$set": entry})
	if err != nil {
		return nil, err
	}
	
	return entry, nil
}

func (r *StandingsRepository) Delete(teamID int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.collection.DeleteOne(ctx, bson.M{"team_id": teamID})
	return err
}