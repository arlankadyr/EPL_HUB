package store

import (
	"context"
	"time"

	"assignment3/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type MatchEventRepository struct {
	collection *mongo.Collection
	counters   *CounterRepository
}

func NewMatchEventRepository(db *mongo.Database) *MatchEventRepository {
	return &MatchEventRepository{
		collection: db.Collection("match_events"),
		counters:   NewCounterRepository(db),
	}
}

func (r *MatchEventRepository) GetByMatch(matchID int) ([]models.MatchEvent, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"match_id": matchID}}},
		{{Key: "$lookup", Value: bson.M{
			"from":         "users",
			"localField":   "user_id",
			"foreignField": "_id",
			"as":           "user_info",
		}}},
		{{Key: "$unwind", Value: bson.M{
			"path":                       "$user_info",
			"preserveNullAndEmptyArrays": true,
		}}},
		{{Key: "$project", Value: bson.M{
			"id":                "$_id",
			"match_id":          1,
			"user_id":           1,
			"type":              1,
			"content":           1,
			"minute":            1,
			"created_at":        1,
			"user_display_name": "$user_info.display_name", 
			"user_role":         "$user_info.role",         
		}}},
		{{Key: "$sort", Value: bson.M{"created_at": 1}}},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	events := make([]models.MatchEvent, 0)
	if err := cursor.All(ctx, &events); err != nil {
		return nil, err
	}
	return events, nil
}

func (r *MatchEventRepository) Create(e *models.MatchEvent) (*models.MatchEvent, error) {
	id, err := r.counters.GetNextID("match_events")
	if err != nil {
		return nil, err
	}
	e.ID = id
	e.CreatedAt = time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = r.collection.InsertOne(ctx, e)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (r *MatchEventRepository) GetByID(id int) (*models.MatchEvent, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var e models.MatchEvent
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&e)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *MatchEventRepository) Update(e *models.MatchEvent) (*models.MatchEvent, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": e.ID}, e)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func (r *MatchEventRepository) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

