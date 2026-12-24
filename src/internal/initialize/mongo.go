package initialize

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/event"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func MongoClient(uri string, username string, password string, commandMonitor *event.CommandMonitor) (*mongo.Client, error) {
	credentials := options.Credential{Username: username, Password: password}
	clientOptions := options.Client().ApplyURI(uri).SetAuth(credentials)
	if commandMonitor != nil {
		clientOptions = clientOptions.SetMonitor(commandMonitor)
	}
	return mongo.Connect(clientOptions)
}

func MongoCleanup(ctx context.Context, client *mongo.Client) {
	if client == nil {
		return
	}

	if err := client.Disconnect(ctx); err != nil {
		panic(err)
	}
}
