package storage

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"log-server/models"
)

// MongoStorage implements Storage interface using MongoDB
type MongoStorage struct {
	client     *mongo.Client
	database   *mongo.Database
	collection *mongo.Collection
}

// NewMongoStorage creates a new MongoDB storage instance
func NewMongoStorage(ctx context.Context, uri, dbName, collName string) (*MongoStorage, error) {
	// Set connection options with timeout
	clientOpts := options.Client().
		ApplyURI(uri).
		SetMaxPoolSize(100).
		SetMinPoolSize(10).
		SetMaxConnIdleTime(30 * time.Second)

	// Connect to MongoDB
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, err
	}

	// Verify connection
	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	db := client.Database(dbName)
	coll := db.Collection(collName)

	// Create indexes for better query performance
	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "timestamp", Value: -1}}},
		{Keys: bson.D{{Key: "service", Value: 1}}},
		{Keys: bson.D{{Key: "severity", Value: 1}}},
		{Keys: bson.D{{Key: "username", Value: 1}}},
		{Keys: bson.D{{Key: "is_blacklisted", Value: 1}}},
		{Keys: bson.D{{Key: "event_category", Value: 1}}},
	}

	_, err = coll.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		// Log warning but don't fail - indexes may already exist
	}

	return &MongoStorage{
		client:     client,
		database:   db,
		collection: coll,
	}, nil
}

// Insert adds a new log entry to MongoDB
func (m *MongoStorage) Insert(ctx context.Context, log *models.LogEntry) error {
	log.ReceivedAt = time.Now()
	_, err := m.collection.InsertOne(ctx, log)
	return err
}

// Query retrieves logs based on filter criteria
func (m *MongoStorage) Query(ctx context.Context, query *models.LogQuery) ([]models.LogEntry, error) {
	// Build filter
	filter := bson.M{}

	if query.Service != "" {
		filter["service"] = query.Service
	}
	if query.Level != "" {
		filter["severity"] = query.Level
	}
	if query.Username != "" {
		filter["username"] = query.Username
	}
	if query.IsBlacklisted != nil {
		filter["is_blacklisted"] = *query.IsBlacklisted
	}

	// Set default limit
	limit := int64(100)
	if query.Limit > 0 && query.Limit <= 1000 {
		limit = int64(query.Limit)
	}

	// Build options
	opts := options.Find().SetLimit(limit)

	// Set sort order
	if query.Sort != "" {
		sortOrder := -1 // Default descending
		opts.SetSort(bson.D{{Key: query.Sort, Value: sortOrder}})
	} else {
		opts.SetSort(bson.D{{Key: "timestamp", Value: -1}})
	}

	// Execute query
	cursor, err := m.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	// Decode results
	var logs []models.LogEntry
	if err := cursor.All(ctx, &logs); err != nil {
		return nil, err
	}

	return logs, nil
}

// GetTotalCount returns total number of logs in collection
func (m *MongoStorage) GetTotalCount(ctx context.Context) (int64, error) {
	return m.collection.CountDocuments(ctx, bson.M{})
}

// GetCountByCategory returns log counts grouped by event category
func (m *MongoStorage) GetCountByCategory(ctx context.Context) (map[string]int64, error) {
	return m.aggregateCount(ctx, "$event_category")
}

// GetCountBySeverity returns log counts grouped by severity level
func (m *MongoStorage) GetCountBySeverity(ctx context.Context) (map[string]int64, error) {
	return m.aggregateCount(ctx, "$severity")
}

// aggregateCount performs aggregation to count documents by field
func (m *MongoStorage) aggregateCount(ctx context.Context, field string) (map[string]int64, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: field},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
	}

	cursor, err := m.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	result := make(map[string]int64)
	for cursor.Next(ctx) {
		var doc struct {
			ID    string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		if err := cursor.Decode(&doc); err != nil {
			continue
		}
		if doc.ID != "" {
			result[doc.ID] = doc.Count
		}
	}

	return result, nil
}

// Close closes the MongoDB connection
func (m *MongoStorage) Close(ctx context.Context) error {
	return m.client.Disconnect(ctx)
}

// Ping verifies the MongoDB connection is alive
func (m *MongoStorage) Ping(ctx context.Context) error {
	return m.client.Ping(ctx, nil)
}
