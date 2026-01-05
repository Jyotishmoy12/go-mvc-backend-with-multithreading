package config

import (
	"context"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	dbInstance *mongo.Database
	once       sync.Once
)

// GetDB returns the database instance or creates it if it doesn't exist
func GetDB() *mongo.Database {
	// Initialize the database instance once
	once.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
		if err != nil {
			panic(err)
		}
		dbInstance = client.Database("users_db")
		defer cancel()
	})

	return dbInstance
}
