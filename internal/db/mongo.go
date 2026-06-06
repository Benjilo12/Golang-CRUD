package db

import (
    "context"
    "fmt"
    "time"

    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"

    "notes-api/internal/config"
)

//* Connect establishes a connection to MongoDB using the provided configuration and returns the client and database instances
func Connect(cfg config.Config) (*mongo.Client, *mongo.Database, error) {
    // prevents app from freezing on startup
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    clientOpts := options.Client().ApplyURI(cfg.MongoURI)

    // connect to MongoDB
    client, err := mongo.Connect(ctx, clientOpts)
    if err != nil {
        return nil, nil, fmt.Errorf("failed to connect to MongoDB: %v", err)
    }

    // ping to verify connection is alive
    if err := client.Ping(ctx, nil); err != nil {
        return nil, nil, fmt.Errorf("failed to ping MongoDB: %v", err)
    }

    database := client.Database(cfg.MongoDBName)

    return client, database, nil
}

//* Disconnect gracefully disconnects from MongoDB
func Disconnect(client *mongo.Client) error {
	// prevents app from freezing on shutdown
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    return client.Disconnect(ctx)
}