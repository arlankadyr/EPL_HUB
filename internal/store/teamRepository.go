package store

import (
	"context"
	"time"

	"assignment3/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type TeamRepository struct {
	collection *mongo.Collection
	counters   *CounterRepository
}

func NewTeamRepository(db *mongo.Database) *TeamRepository {
	return &TeamRepository{
		collection: db.Collection("teams"),
		counters:   NewCounterRepository(db),
	}
}

func (r *TeamRepository) GetAll() ([]models.Team, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := r.collection.Find(ctx, bson.M{}, options.Find().SetSort(bson.M{"name": 1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	teams := make([]models.Team, 0)
	if err := cursor.All(ctx, &teams); err != nil {
		return nil, err
	}
	
	for i := range teams {
		if teams[i].Icon == "" {
			teams[i].Icon = "⚽"
		}
	}

	return teams, nil
}

func (r *TeamRepository) GetByID(id int) (*models.Team, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var t models.Team
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&t)
	if err != nil {
		return nil, err
	}
	
	if t.Icon == "" {
		t.Icon = "⚽"
	}

	return &t, nil
}

func (r *TeamRepository) Create(team *models.Team) (*models.Team, error) {
	id, err := r.counters.GetNextID("teams")
	if err != nil {
		return nil, err
	}
	team.ID = id

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = r.collection.InsertOne(ctx, team)
	if err != nil {
		return nil, err
	}
	
	return team, nil
}

func (r *TeamRepository) Update(team *models.Team) (*models.Team, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": team.ID}, team)
	if err != nil {
		return nil, err
	}
	
	return team, nil
}

func (r *TeamRepository) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}
