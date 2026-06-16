package store

import (
	"context"
	"fmt"
	"time"

	"fun.happy-dolphin/StackRythm/server/config"
	"fun.happy-dolphin/StackRythm/server/parser"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var MongoDB *MongoStore

type MongoStore struct {
	client        *mongo.Client
	database      *mongo.Database
	opTimeout     time.Duration
	connectTimout time.Duration
}

func InitMongoDBStore(cfg config.MongoDBConfig) error {
	clientOptions := options.Client().
		ApplyURI(cfg.URI).
		SetAppName(cfg.AppName)

	if cfg.MaxPoolSize > 0 {
		clientOptions.SetMaxPoolSize(cfg.MaxPoolSize)
	}

	connectTimeout := time.Duration(cfg.ConnectTimeoutSeconds) * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()

	client, err := mongo.Connect(clientOptions)
	if err != nil {
		return fmt.Errorf("failed to connect to mongodb: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		return fmt.Errorf("failed to ping mongodb: %w", err)
	}

	database := client.Database(cfg.Database)

	store := MongoStore{
		client:        client,
		database:      database,
		opTimeout:     time.Duration(cfg.OperationTimeoutSeconds) * time.Second,
		connectTimout: connectTimeout,
	}

	MongoDB = &store
	return nil
}

func SaveMetrics(ctx context.Context, metrics []parser.Metric) error {
	if len(metrics) == 0 {
		return fmt.Errorf("no metrics to save")
	}

	opCtx, cancel := context.WithTimeout(ctx, MongoDB.opTimeout)
	defer cancel()

	_, err := MongoDB.database.Collection("metrics").InsertMany(opCtx, metrics)

	if err != nil {
		return fmt.Errorf("failed to save metric into mongodb: %w", err)
	}

	return nil
}

func InsertOne(ctx context.Context, collection string, document any) error {

	if document == nil {
		return fmt.Errorf("no document to insert")
	}

	opCtx, cancel := context.WithTimeout(ctx, MongoDB.opTimeout)
	defer cancel()

	_, err := MongoDB.database.Collection(collection).InsertOne(opCtx, document)

	if err != nil {
		return fmt.Errorf("failed to save metric into mongodb: %w", err)
	}

	return nil

}

func Find[T any](ctx context.Context, collection string, filter any) ([]T, error) {
	opCtx, cancel := context.WithTimeout(ctx, MongoDB.opTimeout)
	defer cancel()

	cursor, err := MongoDB.database.Collection(collection).Find(opCtx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to find documents in mongodb: %w", err)
	}
	defer cursor.Close(opCtx)

	var results []T
	if err := cursor.All(opCtx, &results); err != nil {
		return nil, err
	}

	return results, nil
}

func FindWithSort[T any](ctx context.Context, collection string, filter any, sort any) ([]T, error) {
	opCtx, cancel := context.WithTimeout(ctx, MongoDB.opTimeout)
	defer cancel()

	findOptions := options.Find().SetSort(sort)
	cursor, err := MongoDB.database.Collection(collection).Find(opCtx, filter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to find documents in mongodb: %w", err)
	}
	defer cursor.Close(opCtx)

	var results []T
	if err := cursor.All(opCtx, &results); err != nil {
		return nil, err
	}

	return results, nil
}

func GetCount(ctx context.Context, collection string, filter any) (int64, error) {
	opCtx, cancel := context.WithTimeout(ctx, MongoDB.opTimeout)
	defer cancel()

	count, err := MongoDB.database.Collection(collection).CountDocuments(opCtx, filter)
	if err != nil {
		return 0, fmt.Errorf("failed to count documents in mongodb: %w", err)
	}

	return count, nil
}

func FindWithSortByPage[T any](ctx context.Context, collection string, filter any, sort any, pageNo int64, pageSize int64) ([]T, error) {
	opCtx, cancel := context.WithTimeout(ctx, MongoDB.opTimeout)
	defer cancel()

	skip := (pageNo - 1) * pageSize
	findOptions := options.Find().SetSort(sort).SetSkip(skip).SetLimit(pageSize)
	cursor, err := MongoDB.database.Collection(collection).Find(opCtx, filter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to find documents in mongodb: %w", err)
	}
	defer cursor.Close(opCtx)

	var results []T
	if err := cursor.All(opCtx, &results); err != nil {
		return nil, err
	}

	return results, nil
}

func Aggregate[T any](ctx context.Context, collection string, pipeline any) ([]T, error) {
	opCtx, cancel := context.WithTimeout(ctx, MongoDB.opTimeout)
	defer cancel()

	cursor, err := MongoDB.database.Collection(collection).Aggregate(opCtx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate documents in mongodb: %w", err)
	}
	defer cursor.Close(opCtx)

	var results []T
	if err := cursor.All(opCtx, &results); err != nil {
		return nil, err
	}

	return results, nil
}

func DeleteMany(ctx context.Context, collection string, filter any) (int64, error) {
	opCtx, cancel := context.WithTimeout(ctx, MongoDB.opTimeout)
	defer cancel()

	result, err := MongoDB.database.Collection(collection).DeleteMany(opCtx, filter)
	if err != nil {
		return 0, fmt.Errorf("failed to delete documents in mongodb: %w", err)
	}

	return result.DeletedCount, nil
}

func UpdateOne(ctx context.Context, collection string, filter any, update any) (int64, error) {
	opCtx, cancel := context.WithTimeout(ctx, MongoDB.opTimeout)
	defer cancel()

	result, err := MongoDB.database.Collection(collection).UpdateOne(opCtx, filter, update)
	if err != nil {
		return 0, fmt.Errorf("failed to update document in mongodb: %w", err)
	}

	return result.ModifiedCount, nil
}

func Close(ctx context.Context) error {
	shutdownCtx, cancel := context.WithTimeout(ctx, MongoDB.connectTimout)
	defer cancel()

	if err := MongoDB.client.Disconnect(shutdownCtx); err != nil {
		return fmt.Errorf("failed to disconnect mongodb client: %w", err)
	}

	return nil
}
