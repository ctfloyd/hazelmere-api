package backfill

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/ctfloyd/hazelmere-api/src/internal/initialize"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_config"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func RunMessageStatus(configPath string, args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	config := hz_config.NewConfigFromPath(configPath)
	if err := config.Read(); err != nil {
		return fmt.Errorf("failed to read config: %w", err)
	}

	client, err := initialize.MongoClient(
		config.ValueOrPanic("mongo.connection.host"),
		config.ValueOrPanic("mongo.connection.username"),
		config.ValueOrPanic("mongo.connection.password"),
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to connect to MongoDB: %w", err)
	}
	defer initialize.MongoCleanup(ctx, client)

	dbName := config.ValueOrPanic("mongo.database.name")
	userCollName := config.ValueOrPanic("mongo.database.collections.user")
	userCollection := client.Database(dbName).Collection(userCollName)

	fmt.Println("=== Message Status Backfill Script ===")
	fmt.Printf("Database: %s\n", dbName)
	fmt.Printf("User Collection: %s\n", userCollName)
	fmt.Printf("Default Status: %s\n\n", api.MessageStatusEnabled)

	filter := bson.M{
		"$or": bson.A{
			bson.M{"messageStatus": bson.M{"$exists": false}},
			bson.M{"messageStatus": ""},
			bson.M{"messageStatus": nil},
		},
	}

	pending, err := userCollection.CountDocuments(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to count users missing a message status: %w", err)
	}

	if pending == 0 {
		fmt.Println("Every user already has a message status. Nothing to do.")
		return nil
	}

	fmt.Printf("Found %d user(s) without a message status.\n", pending)

	result, err := userCollection.UpdateMany(ctx, filter,
		bson.M{"$set": bson.M{"messageStatus": string(api.MessageStatusEnabled)}})
	if err != nil {
		return fmt.Errorf("failed to backfill message status: %w", err)
	}

	fmt.Printf("Updated %d user(s) to %s.\n", result.ModifiedCount, api.MessageStatusEnabled)

	return nil
}
