package group

import (
	"context"
	"errors"
	"regexp"

	"github.com/ctfloyd/hazelmere-api/src/internal/database"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type GroupRepository interface {
	GetGroupById(ctx context.Context, id string) (GroupData, error)
	GetGroupByNameAndSize(ctx context.Context, name string, size int) (GroupData, error)
	GetAllGroups(ctx context.Context) ([]GroupData, error)
	GetGroupsWithTrackingEnabled(ctx context.Context) ([]GroupData, error)
	CreateGroup(ctx context.Context, group GroupData) (GroupData, error)
	UpdateGroup(ctx context.Context, group GroupData) (GroupData, error)
}

type mongoGroupRepository struct {
	monitor    *monitor.Monitor
	collection *mongo.Collection
}

func NewGroupRepository(groupCollection *mongo.Collection, mon *monitor.Monitor) GroupRepository {
	return &mongoGroupRepository{
		collection: groupCollection,
		monitor:    mon,
	}
}

func (gr *mongoGroupRepository) GetGroupById(ctx context.Context, id string) (GroupData, error) {
	ctx, span := gr.monitor.StartSpan(ctx, "mongoGroupRepository.GetGroupById")
	defer span.End()

	return gr.findOne(ctx, bson.M{"_id": id})
}

func (gr *mongoGroupRepository) GetGroupByNameAndSize(ctx context.Context, name string, size int) (GroupData, error) {
	ctx, span := gr.monitor.StartSpan(ctx, "mongoGroupRepository.GetGroupByNameAndSize")
	defer span.End()

	filter := bson.M{
		"name": bson.M{"$regex": "^" + regexEscape(name) + "$", "$options": "i"},
		"size": size,
	}

	return gr.findOne(ctx, filter)
}

func (gr *mongoGroupRepository) GetAllGroups(ctx context.Context) ([]GroupData, error) {
	ctx, span := gr.monitor.StartSpan(ctx, "mongoGroupRepository.GetAllGroups")
	defer span.End()

	return gr.find(ctx, bson.D{})
}

func (gr *mongoGroupRepository) GetGroupsWithTrackingEnabled(ctx context.Context) ([]GroupData, error) {
	ctx, span := gr.monitor.StartSpan(ctx, "mongoGroupRepository.GetGroupsWithTrackingEnabled")
	defer span.End()

	return gr.find(ctx, bson.M{"trackingStatus": string(TrackingStatusEnabled)})
}

func (gr *mongoGroupRepository) CreateGroup(ctx context.Context, group GroupData) (GroupData, error) {
	ctx, span := gr.monitor.StartSpan(ctx, "mongoGroupRepository.CreateGroup")
	defer span.End()

	_, err := gr.collection.InsertOne(ctx, group)
	if err != nil {
		return GroupData{}, errors.Join(database.ErrGeneric, err)
	}

	return group, nil
}

func (gr *mongoGroupRepository) UpdateGroup(ctx context.Context, group GroupData) (GroupData, error) {
	ctx, span := gr.monitor.StartSpan(ctx, "mongoGroupRepository.UpdateGroup")
	defer span.End()

	filter := bson.M{"_id": group.Id}
	update := bson.M{"$set": group}

	_, err := gr.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return GroupData{}, errors.Join(database.ErrGeneric, err)
	}

	return group, nil
}

func (gr *mongoGroupRepository) findOne(ctx context.Context, filter any) (GroupData, error) {
	result := gr.collection.FindOne(ctx, filter)
	if result.Err() != nil {
		if errors.Is(result.Err(), mongo.ErrNoDocuments) {
			return GroupData{}, database.ErrNotFound
		}

		return GroupData{}, errors.Join(database.ErrGeneric, result.Err())
	}

	var group GroupData
	if err := result.Decode(&group); err != nil {
		return GroupData{}, errors.Join(database.ErrGeneric, err)
	}

	return group, nil
}

func (gr *mongoGroupRepository) find(ctx context.Context, filter any) ([]GroupData, error) {
	cursor, err := gr.collection.Find(ctx, filter)
	if err != nil {
		return []GroupData{}, errors.Join(database.ErrGeneric, err)
	}

	var results []GroupData
	if err = cursor.All(ctx, &results); err != nil {
		return []GroupData{}, errors.Join(database.ErrGeneric, err)
	}

	return results, nil
}

func regexEscape(value string) string {
	return regexp.QuoteMeta(value)
}
