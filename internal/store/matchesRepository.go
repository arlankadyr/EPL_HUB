package store

import (
	"context"
	"time"

	"assignment3/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MatchRepository struct {
	collection *mongo.Collection
	counters   *CounterRepository
}

func NewMatchRepository(db *mongo.Database) *MatchRepository {
	return &MatchRepository{
		collection: db.Collection("matches"),
		counters:   NewCounterRepository(db),
	}
}

func (r *MatchRepository) GetAll() ([]models.Match, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := r.collection.Find(ctx, bson.M{}, options.Find().SetSort(bson.M{"match_date": -1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	matches := make([]models.Match, 0)
	if err := cursor.All(ctx, &matches); err != nil {
		return nil, err
	}
	return matches, nil
}

func (r *MatchRepository) GetByID(id int) (*models.Match, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var m models.Match
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&m)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *MatchRepository) GetHeadToHead(team1ID, team2ID int) ([]models.Match, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{
		"$or": []bson.M{
			{"home_team_id": team1ID, "away_team_id": team2ID},
			{"home_team_id": team2ID, "away_team_id": team1ID},
		},
	}
	opts := options.Find().SetSort(bson.M{"match_date": -1}).SetLimit(10)

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	matches := make([]models.Match, 0)
	if err := cursor.All(ctx, &matches); err != nil {
		return nil, err
	}
	return matches, nil
}

func (r *MatchRepository) Create(match *models.Match) (*models.Match, error) {
	id, err := r.counters.GetNextID("matches")
	if err != nil {
		return nil, err
	}
	match.ID = id

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = r.collection.InsertOne(ctx, match)
	if err != nil {
		return nil, err
	}
	
	return match, nil
}

func (r *MatchRepository) Update(match *models.Match) (*models.Match, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": match.ID}, match)
	if err != nil {
		return nil, err
	}
	
	return match, nil
}

func (r *MatchRepository) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *MatchRepository) Count() (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return r.collection.CountDocuments(ctx, bson.M{})
}