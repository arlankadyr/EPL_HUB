package store

import (
	"context"
	"time"

	"assignment3/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type PlayerRepository struct {
	collection *mongo.Collection
	counters   *CounterRepository
}

func NewPlayerRepository(db *mongo.Database) *PlayerRepository {
	return &PlayerRepository{
		collection: db.Collection("players"),
		counters:   NewCounterRepository(db),
	}
}

func (r *PlayerRepository) GetAll() ([]models.Player, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := r.collection.Find(ctx, bson.M{}, options.Find().SetSort(bson.M{"name": 1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	players := make([]models.Player, 0)
	if err := cursor.All(ctx, &players); err != nil {
		return nil, err
	}

	for i := range players {
		if players[i].Icon == "" {
			players[i].Icon = "👤"
		}
	}

	return players, nil
}

func (r *PlayerRepository) GetByID(id int) (*models.Player, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var p models.Player
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&p)
	if err != nil {
		return nil, err
	}

	if p.Icon == "" {
		p.Icon = "👤"
	}

	return &p, nil
}

func (r *PlayerRepository) GetByTeam(teamID int) ([]models.Player, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := r.collection.Find(ctx, bson.M{"team_id": teamID}, options.Find().SetSort(bson.M{"goals": -1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	players := make([]models.Player, 0)
	if err := cursor.All(ctx, &players); err != nil {
		return nil, err
	}

	for i := range players {
		if players[i].Icon == "" {
			players[i].Icon = "👤"
		}
	}

	return players, nil
}

func (r *PlayerRepository) Create(player *models.Player) (*models.Player, error) {
	id, err := r.counters.GetNextID("players")
	if err != nil {
		return nil, err
	}
	player.ID = id

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = r.collection.InsertOne(ctx, player)
	if err != nil {
		return nil, err
	}
	
	return player, nil
}

func (r *PlayerRepository) Update(player *models.Player) (*models.Player, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": player.ID}, player)
	if err != nil {
		return nil, err
	}
	
	return player, nil
}

func (r *PlayerRepository) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *PlayerRepository) Count() (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return r.collection.CountDocuments(ctx, bson.M{})
}