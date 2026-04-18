package store

import (
	"context"
	"time"

	"assignment3/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type NewsRepository struct {
	collection *mongo.Collection
	counters   *CounterRepository
}

func NewNewsRepository(db *mongo.Database) *NewsRepository {
	return &NewsRepository{
		collection: db.Collection("news"),
		counters:   NewCounterRepository(db),
	}
}

func (r *NewsRepository) GetAll() ([]models.News, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := r.collection.Find(ctx, bson.M{}, options.Find().SetSort(bson.M{"created_at": -1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	items := make([]models.News, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *NewsRepository) GetByID(id int) (*models.News, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var n models.News
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&n)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *NewsRepository) Create(n *models.News) (*models.News, error) {
	id, err := r.counters.GetNextID("news")
	if err != nil {
		return nil, err
	}
	n.ID = id
	n.CreatedAt = time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = r.collection.InsertOne(ctx, n)
	if err != nil {
		return nil, err
	}
	return n, nil
}

func (r *NewsRepository) Update(n *models.News) (*models.News, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": n.ID}, n)
	if err != nil {
		return nil, err
	}
	return n, nil
}

func (r *NewsRepository) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *NewsRepository) Count() (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return r.collection.CountDocuments(ctx, bson.M{})
}

