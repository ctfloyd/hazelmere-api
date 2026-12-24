package group

import (
	"context"
	"errors"
	"strings"

	"github.com/ctfloyd/hazelmere-api/src/internal/database"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/google/uuid"
)

var ErrGroupGeneric = errors.New("an error occurred while performing the group operation")
var ErrGroupNotFound = errors.New("group not found")
var ErrGroupValidation = errors.New("group is invalid")
var ErrGroupTracked = errors.New("group already tracked")

type GroupService interface {
	GetGroupById(ctx context.Context, id string) (Group, error)
	GetAllGroups(ctx context.Context) ([]Group, error)
	GetGroupsWithTrackingEnabled(ctx context.Context) ([]Group, error)
	CreateGroup(ctx context.Context, group Group) (Group, error)
	UpdateGroup(ctx context.Context, group Group) (Group, error)
	DeleteGroup(ctx context.Context, id string) (Group, error)
}

type groupService struct {
	monitor    *monitor.Monitor
	validator  GroupValidator
	repository GroupRepository
}

func NewGroupService(mon *monitor.Monitor, repository GroupRepository, validator GroupValidator) GroupService {
	return &groupService{
		monitor:    mon,
		validator:  validator,
		repository: repository,
	}
}

func (gs *groupService) GetGroupById(ctx context.Context, id string) (Group, error) {
	ctx, span := gs.monitor.StartSpan(ctx, "groupService.GetGroupById")
	defer span.End()

	data, err := gs.repository.GetGroupById(ctx, id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return Group{}, ErrGroupNotFound
		}

		return Group{}, errors.Join(ErrGroupGeneric, err)
	}

	return Group{}.FromData(data), nil
}

func (gs *groupService) GetAllGroups(ctx context.Context) ([]Group, error) {
	ctx, span := gs.monitor.StartSpan(ctx, "groupService.GetAllGroups")
	defer span.End()

	data, err := gs.repository.GetAllGroups(ctx)
	if err != nil {
		return []Group{}, errors.Join(ErrGroupGeneric, err)
	}

	groups := Group{}.ManyFromData(data)
	active := make([]Group, 0, len(groups))
	for _, g := range groups {
		if g.TrackingStatus == TrackingStatusDisabled {
			continue
		}
		active = append(active, g)
	}
	return active, nil
}

func (gs *groupService) GetGroupsWithTrackingEnabled(ctx context.Context) ([]Group, error) {
	ctx, span := gs.monitor.StartSpan(ctx, "groupService.GetGroupsWithTrackingEnabled")
	defer span.End()

	data, err := gs.repository.GetGroupsWithTrackingEnabled(ctx)
	if err != nil {
		return []Group{}, errors.Join(ErrGroupGeneric, err)
	}

	return Group{}.ManyFromData(data), nil
}

func (gs *groupService) CreateGroup(ctx context.Context, group Group) (Group, error) {
	ctx, span := gs.monitor.StartSpan(ctx, "groupService.CreateGroup")
	defer span.End()

	group.Id = uuid.New().String()
	group.Name = strings.TrimSpace(group.Name)

	if group.DiscordChannelId == "" {
		group.DiscordChannelId = api.DefaultDiscordChannelId
	}

	if err := gs.validator.ValidateGroup(group); err != nil {
		return Group{}, errors.Join(ErrGroupValidation, err)
	}

	_, err := gs.repository.GetGroupByNameAndSize(ctx, group.Name, group.Size)
	if err == nil {
		return Group{}, ErrGroupTracked
	}
	if !errors.Is(err, database.ErrNotFound) {
		return Group{}, errors.Join(ErrGroupGeneric, err)
	}

	data, err := gs.repository.CreateGroup(ctx, group.ToData())
	if err != nil {
		return Group{}, errors.Join(ErrGroupGeneric, err)
	}

	return Group{}.FromData(data), nil
}

func (gs *groupService) UpdateGroup(ctx context.Context, group Group) (Group, error) {
	ctx, span := gs.monitor.StartSpan(ctx, "groupService.UpdateGroup")
	defer span.End()

	existing, err := gs.GetGroupById(ctx, group.Id)
	if err != nil {
		return Group{}, err
	}

	group.Name = strings.TrimSpace(group.Name)

	if group.DiscordChannelId == "" {
		group.DiscordChannelId = existing.DiscordChannelId
	}
	if group.Name == "" {
		group.Name = existing.Name
	}
	if group.Size == 0 {
		group.Size = existing.Size
	}
	if group.Theme == "" {
		group.Theme = existing.Theme
	}
	if group.GameMode == "" {
		group.GameMode = existing.GameMode
	}
	if group.TrackingStatus == "" {
		group.TrackingStatus = existing.TrackingStatus
	}

	if err := gs.validator.ValidateGroup(group); err != nil {
		return Group{}, errors.Join(ErrGroupValidation, err)
	}

	conflicting, err := gs.repository.GetGroupByNameAndSize(ctx, group.Name, group.Size)
	if err != nil {
		if !errors.Is(err, database.ErrNotFound) {
			return Group{}, errors.Join(ErrGroupGeneric, err)
		}
	} else if conflicting.Id != group.Id {
		return Group{}, ErrGroupTracked
	}

	data, err := gs.repository.UpdateGroup(ctx, group.ToData())
	if err != nil {
		return Group{}, errors.Join(ErrGroupGeneric, err)
	}

	return Group{}.FromData(data), nil
}

func (gs *groupService) DeleteGroup(ctx context.Context, id string) (Group, error) {
	ctx, span := gs.monitor.StartSpan(ctx, "groupService.DeleteGroup")
	defer span.End()

	existing, err := gs.GetGroupById(ctx, id)
	if err != nil {
		return Group{}, err
	}

	existing.TrackingStatus = TrackingStatusDisabled

	data, err := gs.repository.UpdateGroup(ctx, existing.ToData())
	if err != nil {
		return Group{}, errors.Join(ErrGroupGeneric, err)
	}

	return Group{}.FromData(data), nil
}
