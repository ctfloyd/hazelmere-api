package group_snapshot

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

type GroupSnapshotRepository interface {
	GetSnapshotById(ctx context.Context, id string) (GroupHiscoreSnapshotData, error)
	GetLatestSnapshotForGroup(ctx context.Context, groupId string) (GroupHiscoreSnapshotData, error)
	GetSnapshotForGroupNearestTimestamp(ctx context.Context, groupId string, timestamp time.Time) (GroupHiscoreSnapshotData, error)
	GetSnapshotsInRange(ctx context.Context, groupId string, startTime time.Time, endTime time.Time) ([]GroupHiscoreSnapshotData, error)
	InsertSnapshot(ctx context.Context, snapshot GroupHiscoreSnapshotData) (GroupHiscoreSnapshotData, error)
	UpdateSnapshot(ctx context.Context, snapshot GroupHiscoreSnapshotData) (GroupHiscoreSnapshotData, error)
}

var notDeletedFilter = bson.M{"$ne": string(GroupSnapshotStatusDeleted)}

type mongoGroupSnapshotRepository struct {
	monitor    *monitor.Monitor
	collection *mongo.Collection
}

func NewGroupSnapshotRepository(collection *mongo.Collection, mon *monitor.Monitor) GroupSnapshotRepository {
	return &mongoGroupSnapshotRepository{
		collection: collection,
		monitor:    mon,
	}
}

func (r *mongoGroupSnapshotRepository) GetSnapshotById(ctx context.Context, id string) (GroupHiscoreSnapshotData, error) {
	ctx, span := r.monitor.StartSpan(ctx, "mongoGroupSnapshotRepository.GetSnapshotById")
	defer span.End()

	return r.findOne(ctx, bson.M{"_id": id}, nil)
}

func (r *mongoGroupSnapshotRepository) GetLatestSnapshotForGroup(ctx context.Context, groupId string) (GroupHiscoreSnapshotData, error) {
	ctx, span := r.monitor.StartSpan(ctx, "mongoGroupSnapshotRepository.GetLatestSnapshotForGroup")
	defer span.End()

	opts := options.FindOne().SetSort(bson.D{{Key: "timestamp", Value: -1}})
	return r.findOne(ctx, bson.M{"groupId": groupId, "status": notDeletedFilter}, opts)
}

func (r *mongoGroupSnapshotRepository) GetSnapshotForGroupNearestTimestamp(ctx context.Context, groupId string, timestamp time.Time) (GroupHiscoreSnapshotData, error) {
	ctx, span := r.monitor.StartSpan(ctx, "mongoGroupSnapshotRepository.GetSnapshotForGroupNearestTimestamp")
	defer span.End()

	before, beforeErr := r.findOne(ctx,
		bson.M{"groupId": groupId, "timestamp": bson.M{"$lte": timestamp}, "status": notDeletedFilter},
		options.FindOne().SetSort(bson.D{{Key: "timestamp", Value: -1}}),
	)
	after, afterErr := r.findOne(ctx,
		bson.M{"groupId": groupId, "timestamp": bson.M{"$gte": timestamp}, "status": notDeletedFilter},
		options.FindOne().SetSort(bson.D{{Key: "timestamp", Value: 1}}),
	)

	switch {
	case beforeErr != nil && afterErr != nil:
		if errors.Is(beforeErr, database.ErrNotFound) && errors.Is(afterErr, database.ErrNotFound) {
			return GroupHiscoreSnapshotData{}, database.ErrNotFound
		}
		if !errors.Is(beforeErr, database.ErrNotFound) {
			return GroupHiscoreSnapshotData{}, beforeErr
		}
		return GroupHiscoreSnapshotData{}, afterErr
	case beforeErr != nil:
		if !errors.Is(beforeErr, database.ErrNotFound) {
			return GroupHiscoreSnapshotData{}, beforeErr
		}
		return after, nil
	case afterErr != nil:
		if !errors.Is(afterErr, database.ErrNotFound) {
			return GroupHiscoreSnapshotData{}, afterErr
		}
		return before, nil
	}

	if timestamp.Sub(before.Timestamp) <= after.Timestamp.Sub(timestamp) {
		return before, nil
	}
	return after, nil
}

func (r *mongoGroupSnapshotRepository) GetSnapshotsInRange(ctx context.Context, groupId string, startTime time.Time, endTime time.Time) ([]GroupHiscoreSnapshotData, error) {
	ctx, span := r.monitor.StartSpan(ctx, "mongoGroupSnapshotRepository.GetSnapshotsInRange")
	defer span.End()

	filter := bson.M{
		"groupId":   groupId,
		"timestamp": bson.M{"$gte": startTime, "$lte": endTime},
		"status":    notDeletedFilter,
	}
	opts := options.Find().SetSort(bson.D{{Key: "timestamp", Value: 1}})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, errors.Join(database.ErrGeneric, err)
	}

	var results []GroupHiscoreSnapshotData
	if err = cursor.All(ctx, &results); err != nil {
		return nil, errors.Join(database.ErrGeneric, err)
	}

	return results, nil
}

func (r *mongoGroupSnapshotRepository) InsertSnapshot(ctx context.Context, snapshot GroupHiscoreSnapshotData) (GroupHiscoreSnapshotData, error) {
	ctx, span := r.monitor.StartSpan(ctx, "mongoGroupSnapshotRepository.InsertSnapshot")
	defer span.End()

	_, err := r.collection.InsertOne(ctx, snapshot)
	if err != nil {
		return GroupHiscoreSnapshotData{}, errors.Join(database.ErrGeneric, err)
	}

	return snapshot, nil
}

func (r *mongoGroupSnapshotRepository) UpdateSnapshot(ctx context.Context, snapshot GroupHiscoreSnapshotData) (GroupHiscoreSnapshotData, error) {
	ctx, span := r.monitor.StartSpan(ctx, "mongoGroupSnapshotRepository.UpdateSnapshot")
	defer span.End()

	filter := bson.M{"_id": snapshot.Id}
	update := bson.M{"$set": snapshot}

	_, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return GroupHiscoreSnapshotData{}, errors.Join(database.ErrGeneric, err)
	}

	return snapshot, nil
}

func (r *mongoGroupSnapshotRepository) findOne(ctx context.Context, filter any, opts *options.FindOneOptionsBuilder) (GroupHiscoreSnapshotData, error) {
	var result *mongo.SingleResult
	if opts == nil {
		result = r.collection.FindOne(ctx, filter)
	} else {
		result = r.collection.FindOne(ctx, filter, opts)
	}

	if result.Err() != nil {
		if errors.Is(result.Err(), mongo.ErrNoDocuments) {
			return GroupHiscoreSnapshotData{}, database.ErrNotFound
		}
		return GroupHiscoreSnapshotData{}, errors.Join(database.ErrGeneric, result.Err())
	}

	var snapshot GroupHiscoreSnapshotData
	if err := result.Decode(&snapshot); err != nil {
		return GroupHiscoreSnapshotData{}, errors.Join(database.ErrGeneric, err)
	}

	return snapshot, nil
}
