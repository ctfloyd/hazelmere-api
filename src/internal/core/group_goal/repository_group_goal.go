package group_goal

import (
	"context"
	"errors"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/internal/database"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type GroupGoalRepository interface {
	GetGoalById(ctx context.Context, id string) (GroupGoalData, error)
	GetGoalsForGroup(ctx context.Context, groupId string) ([]GroupGoalData, error)
	InsertGoal(ctx context.Context, goal GroupGoalData) (GroupGoalData, error)
	UpdateGoal(ctx context.Context, goal GroupGoalData) (GroupGoalData, error)
	MarkAnnounced(ctx context.Context, id string, announcedAt time.Time) (GroupGoalData, bool, error)
}

type mongoGroupGoalRepository struct {
	monitor    *monitor.Monitor
	collection *mongo.Collection
}

func NewGroupGoalRepository(collection *mongo.Collection, mon *monitor.Monitor) GroupGoalRepository {
	return &mongoGroupGoalRepository{
		collection: collection,
		monitor:    mon,
	}
}

func (r *mongoGroupGoalRepository) GetGoalById(ctx context.Context, id string) (GroupGoalData, error) {
	ctx, span := r.monitor.StartSpan(ctx, "mongoGroupGoalRepository.GetGoalById")
	defer span.End()

	result := r.collection.FindOne(ctx, bson.M{"_id": id})
	if result.Err() != nil {
		if errors.Is(result.Err(), mongo.ErrNoDocuments) {
			return GroupGoalData{}, database.ErrNotFound
		}
		return GroupGoalData{}, errors.Join(database.ErrGeneric, result.Err())
	}

	var goal GroupGoalData
	if err := result.Decode(&goal); err != nil {
		return GroupGoalData{}, errors.Join(database.ErrGeneric, err)
	}

	return goal, nil
}

func (r *mongoGroupGoalRepository) GetGoalsForGroup(ctx context.Context, groupId string) ([]GroupGoalData, error) {
	ctx, span := r.monitor.StartSpan(ctx, "mongoGroupGoalRepository.GetGoalsForGroup")
	defer span.End()

	opts := options.Find().SetSort(bson.D{{Key: "sequence", Value: 1}, {Key: "createdAt", Value: 1}})

	cursor, err := r.collection.Find(ctx, bson.M{"groupId": groupId}, opts)
	if err != nil {
		return nil, errors.Join(database.ErrGeneric, err)
	}

	var results []GroupGoalData
	if err = cursor.All(ctx, &results); err != nil {
		return nil, errors.Join(database.ErrGeneric, err)
	}

	return results, nil
}

func (r *mongoGroupGoalRepository) InsertGoal(ctx context.Context, goal GroupGoalData) (GroupGoalData, error) {
	ctx, span := r.monitor.StartSpan(ctx, "mongoGroupGoalRepository.InsertGoal")
	defer span.End()

	if _, err := r.collection.InsertOne(ctx, goal); err != nil {
		return GroupGoalData{}, errors.Join(database.ErrGeneric, err)
	}

	return goal, nil
}

func (r *mongoGroupGoalRepository) MarkAnnounced(ctx context.Context, id string, announcedAt time.Time) (GroupGoalData, bool, error) {
	ctx, span := r.monitor.StartSpan(ctx, "mongoGroupGoalRepository.MarkAnnounced")
	defer span.End()

	filter := bson.M{
		"_id": id,
		"$or": bson.A{
			bson.M{"announcedAt": bson.M{"$exists": false}},
			bson.M{"announcedAt": time.Time{}},
			bson.M{"announcedAt": nil},
		},
	}

	result := r.collection.FindOneAndUpdate(ctx,
		filter,
		bson.M{"$set": bson.M{"announcedAt": announcedAt}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)

	if result.Err() != nil {
		if errors.Is(result.Err(), mongo.ErrNoDocuments) {
			return GroupGoalData{}, false, nil
		}
		return GroupGoalData{}, false, errors.Join(database.ErrGeneric, result.Err())
	}

	var goal GroupGoalData
	if err := result.Decode(&goal); err != nil {
		return GroupGoalData{}, false, errors.Join(database.ErrGeneric, err)
	}

	return goal, true, nil
}

func (r *mongoGroupGoalRepository) UpdateGoal(ctx context.Context, goal GroupGoalData) (GroupGoalData, error) {
	ctx, span := r.monitor.StartSpan(ctx, "mongoGroupGoalRepository.UpdateGoal")
	defer span.End()

	if _, err := r.collection.UpdateOne(ctx, bson.M{"_id": goal.Id}, bson.M{"$set": goal}); err != nil {
		return GroupGoalData{}, errors.Join(database.ErrGeneric, err)
	}

	return goal, nil
}
