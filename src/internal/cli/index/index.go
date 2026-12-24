package index

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"text/tabwriter"

	"github.com/ctfloyd/hazelmere-api/src/internal/initialize"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_config"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const groupNameSizeIndex = "group_name_size_unique"

func RunEnsure(configPath string, args []string) error {
	flags := flag.NewFlagSet("index ensure", flag.ContinueOnError)
	apply := flags.Bool("apply", false, "create missing indexes; without it the command only reports what it would do")
	if err := flags.Parse(args); err != nil {
		return err
	}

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

	database := client.Database(config.ValueOrPanic("mongo.database.name"))
	groups := database.Collection(config.ValueOrPanic("mongo.database.collections.group"))

	existing, err := indexNames(ctx, groups)
	if err != nil {
		return err
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "COLLECTION\tINDEX\tSTATE")

	if existing[groupNameSizeIndex] {
		fmt.Fprintf(writer, "group\t%s\tpresent\n", groupNameSizeIndex)
		return writer.Flush()
	}

	if !*apply {
		fmt.Fprintf(writer, "group\t%s\twould create\n", groupNameSizeIndex)
		if err := writer.Flush(); err != nil {
			return err
		}
		fmt.Println("\nRe-run with -apply to create.")
		return nil
	}

	if err := createGroupNameSizeIndex(ctx, groups); err != nil {
		fmt.Fprintf(writer, "group\t%s\tfailed\n", groupNameSizeIndex)
		_ = writer.Flush()
		return err
	}

	fmt.Fprintf(writer, "group\t%s\tcreated\n", groupNameSizeIndex)

	return writer.Flush()
}

func createGroupNameSizeIndex(ctx context.Context, groups *mongo.Collection) error {
	model := mongo.IndexModel{
		Keys: bson.D{{Key: "name", Value: 1}, {Key: "size", Value: 1}},
		Options: options.Index().
			SetName(groupNameSizeIndex).
			SetUnique(true).
			SetCollation(&options.Collation{Locale: "en", Strength: 2}),
	}

	if _, err := groups.Indexes().CreateOne(ctx, model); err != nil {
		if isDuplicateData(err) {
			return fmt.Errorf("cannot create %s: the collection already holds two groups with the same name and size; resolve the duplicates first: %w", groupNameSizeIndex, err)
		}
		return fmt.Errorf("failed to create %s: %w", groupNameSizeIndex, err)
	}

	return nil
}

func indexNames(ctx context.Context, collection *mongo.Collection) (map[string]bool, error) {
	cursor, err := collection.Indexes().List(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list indexes: %w", err)
	}

	var specs []struct {
		Name string `bson:"name"`
	}
	if err := cursor.All(ctx, &specs); err != nil {
		return nil, fmt.Errorf("failed to read indexes: %w", err)
	}

	names := make(map[string]bool, len(specs))
	for _, spec := range specs {
		names[spec.Name] = true
	}

	return names, nil
}

func isDuplicateData(err error) bool {
	var writeException mongo.WriteException
	if errors.As(err, &writeException) {
		for _, writeError := range writeException.WriteErrors {
			if writeError.Code == 11000 {
				return true
			}
		}
	}

	var commandError mongo.CommandError
	if errors.As(err, &commandError) {
		return commandError.Code == 11000
	}

	return false
}
