package backfill

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/ctfloyd/hazelmere-api/src/internal/initialize"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_config"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func RunGoalTargetHolder(configPath string, args []string) error {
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
	collName := config.ValueOrPanic("mongo.database.collections.groupGoal")
	goals := client.Database(dbName).Collection(collName)

	fmt.Println("=== Goal Target Holder Backfill ===")
	fmt.Printf("Database: %s\n", dbName)
	fmt.Printf("Goal Collection: %s\n\n", collName)

	filter := bson.M{
		"$or": bson.A{
			bson.M{"targetHolderName": bson.M{"$exists": false}},
			bson.M{"targetHolderTotalLevel": bson.M{"$exists": false}},
		},
	}

	pending, err := goals.CountDocuments(ctx, filter)
	if err != nil {
		return fmt.Errorf("failed to count goals missing holder fields: %w", err)
	}

	if pending == 0 {
		fmt.Println("Every goal already carries the holder fields. Nothing to do.")
		return nil
	}

	fmt.Printf("Found %d goal(s) without holder fields.\n", pending)

	result, err := goals.UpdateMany(ctx, filter, bson.M{
		"$set": bson.M{"targetHolderName": "", "targetHolderTotalLevel": 0},
	})
	if err != nil {
		return fmt.Errorf("failed to backfill holder fields: %w", err)
	}

	fmt.Printf("Updated %d goal(s). The worker fills in real values on its next cycle.\n", result.ModifiedCount)

	return nil
}
