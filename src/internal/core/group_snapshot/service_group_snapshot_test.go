package group_snapshot

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/group"
	"github.com/ctfloyd/hazelmere-api/src/internal/database"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
)

type fakeGroupSnapshotRepository struct {
	snapshotsById map[string]GroupHiscoreSnapshotData
}

func newFakeGroupSnapshotRepository(existing ...GroupHiscoreSnapshotData) *fakeGroupSnapshotRepository {
	repo := &fakeGroupSnapshotRepository{snapshotsById: make(map[string]GroupHiscoreSnapshotData)}
	for _, s := range existing {
		repo.snapshotsById[s.Id] = s
	}
	return repo
}

func (r *fakeGroupSnapshotRepository) GetSnapshotById(_ context.Context, id string) (GroupHiscoreSnapshotData, error) {
	s, ok := r.snapshotsById[id]
	if !ok {
		return GroupHiscoreSnapshotData{}, database.ErrNotFound
	}
	return s, nil
}

func (r *fakeGroupSnapshotRepository) GetLatestSnapshotForGroup(_ context.Context, groupId string) (GroupHiscoreSnapshotData, error) {
	var latest GroupHiscoreSnapshotData
	found := false
	for _, s := range r.snapshotsById {
		if s.GroupId != groupId || s.Status == string(GroupSnapshotStatusDeleted) {
			continue
		}
		if !found || s.Timestamp.After(latest.Timestamp) {
			latest = s
			found = true
		}
	}
	if !found {
		return GroupHiscoreSnapshotData{}, database.ErrNotFound
	}
	return latest, nil
}

func (r *fakeGroupSnapshotRepository) GetSnapshotForGroupNearestTimestamp(_ context.Context, _ string, _ time.Time) (GroupHiscoreSnapshotData, error) {
	return GroupHiscoreSnapshotData{}, database.ErrNotFound
}

func (r *fakeGroupSnapshotRepository) GetSnapshotsInRange(_ context.Context, groupId string, _ time.Time, _ time.Time) ([]GroupHiscoreSnapshotData, error) {
	var results []GroupHiscoreSnapshotData
	for _, s := range r.snapshotsById {
		if s.GroupId == groupId && s.Status != string(GroupSnapshotStatusDeleted) {
			results = append(results, s)
		}
	}
	return results, nil
}

func (r *fakeGroupSnapshotRepository) InsertSnapshot(_ context.Context, s GroupHiscoreSnapshotData) (GroupHiscoreSnapshotData, error) {
	r.snapshotsById[s.Id] = s
	return s, nil
}

func (r *fakeGroupSnapshotRepository) UpdateSnapshot(_ context.Context, s GroupHiscoreSnapshotData) (GroupHiscoreSnapshotData, error) {
	r.snapshotsById[s.Id] = s
	return s, nil
}

type fakeGroupRepositoryForSnapshots struct {
	groupsById map[string]group.GroupData
}

func newFakeGroupRepositoryForSnapshots(existing ...group.GroupData) *fakeGroupRepositoryForSnapshots {
	repo := &fakeGroupRepositoryForSnapshots{groupsById: make(map[string]group.GroupData)}
	for _, g := range existing {
		repo.groupsById[g.Id] = g
	}
	return repo
}

func (r *fakeGroupRepositoryForSnapshots) GetGroupById(_ context.Context, id string) (group.GroupData, error) {
	g, ok := r.groupsById[id]
	if !ok {
		return group.GroupData{}, database.ErrNotFound
	}
	return g, nil
}

func (r *fakeGroupRepositoryForSnapshots) GetGroupByNameAndSize(_ context.Context, _ string, _ int) (group.GroupData, error) {
	return group.GroupData{}, database.ErrNotFound
}

func (r *fakeGroupRepositoryForSnapshots) GetAllGroups(_ context.Context) ([]group.GroupData, error) {
	groups := make([]group.GroupData, 0, len(r.groupsById))
	for _, g := range r.groupsById {
		groups = append(groups, g)
	}
	return groups, nil
}

func (r *fakeGroupRepositoryForSnapshots) GetGroupsWithTrackingEnabled(_ context.Context) ([]group.GroupData, error) {
	return r.GetAllGroups(context.Background())
}

func (r *fakeGroupRepositoryForSnapshots) CreateGroup(_ context.Context, g group.GroupData) (group.GroupData, error) {
	r.groupsById[g.Id] = g
	return g, nil
}

func (r *fakeGroupRepositoryForSnapshots) UpdateGroup(_ context.Context, g group.GroupData) (group.GroupData, error) {
	r.groupsById[g.Id] = g
	return g, nil
}

const testSnapshotGroupId = "group-1"

func newTestGroupSnapshotService(existing ...GroupHiscoreSnapshotData) (GroupSnapshotService, *fakeGroupSnapshotRepository) {
	repo := newFakeGroupSnapshotRepository(existing...)
	groupRepo := newFakeGroupRepositoryForSnapshots(group.GroupData{Id: testSnapshotGroupId, Name: "test", Size: 5})
	mon := monitor.New(hz_logger.NewZeroLogAdapater(hz_logger.LogLevelError))
	return NewGroupSnapshotService(mon, repo, groupRepo, NewGroupSnapshotValidator()), repo
}

func groupSnapshotWithSkills(id string, skills ...GroupSkillSnapshot) GroupHiscoreSnapshotData {
	return GroupHiscoreSnapshot{
		Id:        id,
		GroupId:   testSnapshotGroupId,
		Timestamp: time.Now(),
		Rank:      1,
		Members:   []GroupMemberSnapshot{{RunescapeName: "player", Level: 100, Experience: 1000}},
		Skills:    skills,
	}.ToData()
}

func TestDeleteGroupSnapshotMarksStatusDeleted(t *testing.T) {
	existing := groupSnapshotWithSkills("snap-1")

	service, repo := newTestGroupSnapshotService(existing)

	got, err := service.DeleteSnapshot(context.Background(), "snap-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Status != GroupSnapshotStatusDeleted {
		t.Fatalf("expected status DELETED, got %q", got.Status)
	}

	stored, err := repo.GetSnapshotById(context.Background(), "snap-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stored.Status != string(GroupSnapshotStatusDeleted) {
		t.Fatalf("expected the stored snapshot to be DELETED, got %q", stored.Status)
	}
}

func TestDeleteGroupSnapshotIsIdempotent(t *testing.T) {
	existing := groupSnapshotWithSkills("snap-1")

	service, _ := newTestGroupSnapshotService(existing)

	if _, err := service.DeleteSnapshot(context.Background(), "snap-1"); err != nil {
		t.Fatalf("unexpected error on first delete: %v", err)
	}

	got, err := service.DeleteSnapshot(context.Background(), "snap-1")
	if err != nil {
		t.Fatalf("unexpected error on second delete: %v", err)
	}
	if got.Status != GroupSnapshotStatusDeleted {
		t.Fatalf("expected status to remain DELETED, got %q", got.Status)
	}
}

func TestDeleteGroupSnapshotOnMissingSnapshotReturnsNotFound(t *testing.T) {
	service, _ := newTestGroupSnapshotService()

	if _, err := service.DeleteSnapshot(context.Background(), "missing"); !errors.Is(err, ErrGroupSnapshotNotFound) {
		t.Fatalf("expected ErrGroupSnapshotNotFound, got %v", err)
	}
}

func TestGetLatestSnapshotForGroupExcludesDeletedButGetByIdStillFindsThem(t *testing.T) {
	older := groupSnapshotWithSkills("snap-1")
	older.Timestamp = time.Now().Add(-time.Hour)

	newest := groupSnapshotWithSkills("snap-2")
	newest.Status = string(GroupSnapshotStatusDeleted)

	service, _ := newTestGroupSnapshotService(older, newest)

	latest, err := service.GetLatestSnapshotForGroup(context.Background(), testSnapshotGroupId)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if latest.Id != "snap-1" {
		t.Fatalf("expected the deleted newer snapshot to be skipped, got %q", latest.Id)
	}

	fetched, err := service.GetSnapshotById(context.Background(), "snap-2")
	if err != nil {
		t.Fatalf("expected a deleted snapshot to still be fetchable by id: %v", err)
	}
	if fetched.Status != GroupSnapshotStatusDeleted {
		t.Fatalf("expected the fetched snapshot to report DELETED, got %q", fetched.Status)
	}
}

func TestGroupSnapshotUpdateSkillChangesOnlyTheTargetedSkill(t *testing.T) {
	existing := groupSnapshotWithSkills("snap-1",
		GroupSkillSnapshot{ActivityType: "ATTACK", Name: "Attack", Level: 50, Experience: 100000},
		GroupSkillSnapshot{ActivityType: "DEFENCE", Name: "Defence", Level: 40, Experience: 50000},
	)

	service, _ := newTestGroupSnapshotService(existing)

	level := 99
	experience := int64(13034431)
	got, err := service.UpdateSkill(context.Background(), "snap-1", "ATTACK", &level, &experience)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var attack, defence GroupSkillSnapshot
	for _, s := range got.Skills {
		if s.ActivityType == "ATTACK" {
			attack = s
		}
		if s.ActivityType == "DEFENCE" {
			defence = s
		}
	}

	if attack.Level != 99 || attack.Experience != 13034431 {
		t.Fatalf("expected the targeted skill to be updated, got %+v", attack)
	}
	if defence.Level != 40 || defence.Experience != 50000 {
		t.Fatalf("expected the untargeted skill to be byte-identical, got %+v", defence)
	}
}

func TestGroupSnapshotUpdateSkillRejectsAnActivityTypeNotOnTheSnapshot(t *testing.T) {
	existing := groupSnapshotWithSkills("snap-1",
		GroupSkillSnapshot{ActivityType: "ATTACK", Name: "Attack", Level: 50},
	)

	service, _ := newTestGroupSnapshotService(existing)

	level := 99
	if _, err := service.UpdateSkill(context.Background(), "snap-1", "DEFENCE", &level, nil); !errors.Is(err, ErrGroupSnapshotValidation) {
		t.Fatalf("expected ErrGroupSnapshotValidation, got %v", err)
	}
}
