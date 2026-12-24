package group

import (
	"context"
	"errors"
	"testing"

	"github.com/ctfloyd/hazelmere-api/src/internal/database"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
)

type fakeGroupRepository struct {
	groupsById map[string]GroupData
}

func newFakeGroupRepository(existing ...GroupData) *fakeGroupRepository {
	repo := &fakeGroupRepository{groupsById: make(map[string]GroupData)}
	for _, g := range existing {
		repo.groupsById[g.Id] = g
	}
	return repo
}

func (r *fakeGroupRepository) GetGroupById(_ context.Context, id string) (GroupData, error) {
	g, ok := r.groupsById[id]
	if !ok {
		return GroupData{}, database.ErrNotFound
	}
	return g, nil
}

func (r *fakeGroupRepository) GetGroupByNameAndSize(_ context.Context, name string, size int) (GroupData, error) {
	for _, g := range r.groupsById {
		if g.Name == name && g.Size == size {
			return g, nil
		}
	}
	return GroupData{}, database.ErrNotFound
}

func (r *fakeGroupRepository) GetAllGroups(_ context.Context) ([]GroupData, error) {
	groups := make([]GroupData, 0, len(r.groupsById))
	for _, g := range r.groupsById {
		groups = append(groups, g)
	}
	return groups, nil
}

func (r *fakeGroupRepository) GetGroupsWithTrackingEnabled(_ context.Context) ([]GroupData, error) {
	var groups []GroupData
	for _, g := range r.groupsById {
		if g.TrackingStatus == string(TrackingStatusEnabled) {
			groups = append(groups, g)
		}
	}
	return groups, nil
}

func (r *fakeGroupRepository) CreateGroup(_ context.Context, g GroupData) (GroupData, error) {
	r.groupsById[g.Id] = g
	return g, nil
}

func (r *fakeGroupRepository) UpdateGroup(_ context.Context, g GroupData) (GroupData, error) {
	r.groupsById[g.Id] = g
	return g, nil
}

func newTestGroupService(existing ...GroupData) (GroupService, *fakeGroupRepository) {
	repo := newFakeGroupRepository(existing...)
	mon := monitor.New(hz_logger.NewZeroLogAdapater(hz_logger.LogLevelError))
	return NewGroupService(mon, repo, NewGroupValidator()), repo
}

func TestDeleteGroupDisablesTracking(t *testing.T) {
	existing := GroupData{
		Id:               "group-1",
		Name:             "Pimps",
		Size:             5,
		GameMode:         string(GameModeGroupIronman),
		DiscordChannelId: "channel-1",
		TrackingStatus:   string(TrackingStatusEnabled),
	}

	service, repo := newTestGroupService(existing)

	got, err := service.DeleteGroup(context.Background(), "group-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.TrackingStatus != TrackingStatusDisabled {
		t.Fatalf("expected tracking status to become DISABLED, got %q", got.TrackingStatus)
	}

	stored, err := repo.GetGroupById(context.Background(), "group-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stored.TrackingStatus != string(TrackingStatusDisabled) {
		t.Fatalf("expected the stored group to be disabled, got %q", stored.TrackingStatus)
	}
}

func TestDeleteGroupIsIdempotent(t *testing.T) {
	existing := GroupData{
		Id:               "group-1",
		Name:             "Pimps",
		Size:             5,
		GameMode:         string(GameModeGroupIronman),
		DiscordChannelId: "channel-1",
		TrackingStatus:   string(TrackingStatusEnabled),
	}

	service, _ := newTestGroupService(existing)

	if _, err := service.DeleteGroup(context.Background(), "group-1"); err != nil {
		t.Fatalf("unexpected error on first delete: %v", err)
	}

	got, err := service.DeleteGroup(context.Background(), "group-1")
	if err != nil {
		t.Fatalf("unexpected error on second delete: %v", err)
	}
	if got.TrackingStatus != TrackingStatusDisabled {
		t.Fatalf("expected tracking status to remain DISABLED, got %q", got.TrackingStatus)
	}
}

func TestDeleteGroupOnMissingGroupReturnsNotFound(t *testing.T) {
	service, _ := newTestGroupService()

	if _, err := service.DeleteGroup(context.Background(), "missing"); !errors.Is(err, ErrGroupNotFound) {
		t.Fatalf("expected ErrGroupNotFound, got %v", err)
	}
}

func TestGetAllGroupsExcludesDeletedGroupsButGetGroupByIdStillFindsThem(t *testing.T) {
	active := GroupData{Id: "group-1", Name: "Active", Size: 5, GameMode: string(GameModeGroupIronman), DiscordChannelId: "c1", TrackingStatus: string(TrackingStatusEnabled)}
	deleted := GroupData{Id: "group-2", Name: "Deleted", Size: 5, GameMode: string(GameModeGroupIronman), DiscordChannelId: "c2", TrackingStatus: string(TrackingStatusDisabled)}

	service, _ := newTestGroupService(active, deleted)

	all, err := service.GetAllGroups(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(all) != 1 || all[0].Id != "group-1" {
		t.Fatalf("expected only the active group to be listed, got %+v", all)
	}

	fetched, err := service.GetGroupById(context.Background(), "group-2")
	if err != nil {
		t.Fatalf("expected a deleted group to still be fetchable by id: %v", err)
	}
	if fetched.TrackingStatus != TrackingStatusDisabled {
		t.Fatalf("expected the fetched group to report DISABLED, got %q", fetched.TrackingStatus)
	}
}
