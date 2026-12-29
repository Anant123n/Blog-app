package db

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/x/mongo/driver/connstring"
)

type Mongo struct {
	Client *mongo.Client
	DB     *mongo.Database
}

func Connect(mongoURI, dbNameOverride string) (*Mongo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		return nil, fmt.Errorf("connect mongo: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("ping mongo: %w", err)
	}

	dbName := dbNameOverride
	if dbName == "" {
		if cs, parseErr := connstring.ParseAndValidate(mongoURI); parseErr == nil && cs.Database != "" {
			dbName = cs.Database
		}
	}
	if dbName == "" {
		dbName = "BlogApp"
	}

	database := client.Database(dbName)

	// Ensure unique index on users.email (matches Mongoose schema).
	if _, err := database.Collection("users").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		log.Printf("warning: failed to ensure unique email index: %v", err)
	}

	log.Printf("Connected to MongoDB (database: %s)", dbName)
	return &Mongo{Client: client, DB: database}, nil
}

func (m *Mongo) Users() *mongo.Collection {
	return m.DB.Collection("users")
}

func (m *Mongo) Blogs() *mongo.Collection {
	return m.DB.Collection("blogs")
}

func (m *Mongo) Disconnect(ctx context.Context) error {
	return m.Client.Disconnect(ctx)
}
