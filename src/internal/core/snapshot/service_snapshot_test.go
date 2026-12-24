package snapshot

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/internal/database"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
)

type fakeSnapshotRepository struct {
	snapshotsById map[string]HiscoreSnapshotData
}

func newFakeSnapshotRepository(existing ...HiscoreSnapshotData) *fakeSnapshotRepository {
	repo := &fakeSnapshotRepository{snapshotsById: make(map[string]HiscoreSnapshotData)}
	for _, s := range existing {
		repo.snapshotsById[s.Id] = s
	}
	return repo
}

func (r *fakeSnapshotRepository) GetSnapshotById(_ context.Context, id string) (HiscoreSnapshotData, error) {
	s, ok := r.snapshotsById[id]
	if !ok {
		return HiscoreSnapshotData{}, database.ErrNotFound
	}
	return s, nil
}

func (r *fakeSnapshotRepository) GetLatestSnapshotForUser(_ context.Context, userId string) (HiscoreSnapshotData, error) {
	var latest HiscoreSnapshotData
	found := false
	for _, s := range r.snapshotsById {
		if s.UserId != userId || s.Status == string(SnapshotStatusDeleted) {
			continue
		}
		if !found || s.Timestamp.After(latest.Timestamp) {
			latest = s
			found = true
		}
	}
	if !found {
		return HiscoreSnapshotData{}, database.ErrNotFound
	}
	return latest, nil
}

func (r *fakeSnapshotRepository) GetSnapshotInterval(_ context.Context, _ string, _ time.Time, _ time.Time, _ api.AggregationWindow) (SnapshotIntervalResult, error) {
	return SnapshotIntervalResult{}, nil
}

func (r *fakeSnapshotRepository) GetSnapshotsInRange(_ context.Context, _ string, _ time.Time, _ time.Time) ([]HiscoreSnapshotData, error) {
	return nil, nil
}

func (r *fakeSnapshotRepository) GetAllSnapshotsForUser(_ context.Context, userId string) ([]HiscoreSnapshotData, error) {
	var results []HiscoreSnapshotData
	for _, s := range r.snapshotsById {
		if s.UserId == userId && s.Status != string(SnapshotStatusDeleted) {
			results = append(results, s)
		}
	}
	return results, nil
}

func (r *fakeSnapshotRepository) GetAllTimestampsForUser(_ context.Context, _ string) ([]HiscoreTimestampData, error) {
	return nil, nil
}

func (r *fakeSnapshotRepository) InsertSnapshot(_ context.Context, s HiscoreSnapshotData) (HiscoreSnapshotData, error) {
	r.snapshotsById[s.Id] = s
	return s, nil
}

func (r *fakeSnapshotRepository) UpdateSnapshot(_ context.Context, s HiscoreSnapshotData) (HiscoreSnapshotData, error) {
	r.snapshotsById[s.Id] = s
	return s, nil
}

func (r *fakeSnapshotRepository) GetSnapshotForUserNearestTimestamp(_ context.Context, _ string, _ time.Time) (HiscoreSnapshotData, error) {
	return HiscoreSnapshotData{}, database.ErrNotFound
}

func (r *fakeSnapshotRepository) GetOldestSnapshotForUser(_ context.Context, _ string) (HiscoreSnapshotData, error) {
	return HiscoreSnapshotData{}, database.ErrNotFound
}

func newTestSnapshotService(existing ...HiscoreSnapshotData) (SnapshotService, *fakeSnapshotRepository) {
	repo := newFakeSnapshotRepository(existing...)
	mon := monitor.New(hz_logger.NewZeroLogAdapater(hz_logger.LogLevelError))
	return NewSnapshotService(mon, repo, NewSnapshotValidator(), nil), repo
}

func snapshotWithSkills(id string, userId string, skills ...SkillSnapshot) HiscoreSnapshotData {
	return HiscoreSnapshot{
		Id:        id,
		UserId:    userId,
		Timestamp: time.Now(),
		Skills:    skills,
	}.ToData()
}

func TestDeleteSnapshotMarksStatusDeleted(t *testing.T) {
	existing := snapshotWithSkills("snap-1", "user-1")

	service, repo := newTestSnapshotService(existing)

	got, err := service.DeleteSnapshot(context.Background(), "snap-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Status != SnapshotStatusDeleted {
		t.Fatalf("expected status DELETED, got %q", got.Status)
	}

	stored, err := repo.GetSnapshotById(context.Background(), "snap-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stored.Status != string(SnapshotStatusDeleted) {
		t.Fatalf("expected the stored snapshot to be DELETED, got %q", stored.Status)
	}
}

func TestDeleteSnapshotIsIdempotent(t *testing.T) {
	existing := snapshotWithSkills("snap-1", "user-1")

	service, _ := newTestSnapshotService(existing)

	if _, err := service.DeleteSnapshot(context.Background(), "snap-1"); err != nil {
		t.Fatalf("unexpected error on first delete: %v", err)
	}

	got, err := service.DeleteSnapshot(context.Background(), "snap-1")
	if err != nil {
		t.Fatalf("unexpected error on second delete: %v", err)
	}
	if got.Status != SnapshotStatusDeleted {
		t.Fatalf("expected status to remain DELETED, got %q", got.Status)
	}
}

func TestDeleteSnapshotOnMissingSnapshotReturnsNotFound(t *testing.T) {
	service, _ := newTestSnapshotService()

	if _, err := service.DeleteSnapshot(context.Background(), "missing"); !errors.Is(err, ErrSnapshotNotFound) {
		t.Fatalf("expected ErrSnapshotNotFound, got %v", err)
	}
}

func TestGetAllSnapshotsForUserExcludesDeletedButGetByIdStillFindsThem(t *testing.T) {
	active := snapshotWithSkills("snap-1", "user-1")
	deleted := snapshotWithSkills("snap-2", "user-1")
	deleted.Status = string(SnapshotStatusDeleted)

	service, _ := newTestSnapshotService(active, deleted)

	all, err := service.GetAllSnapshotsForUser(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(all) != 1 || all[0].Id != "snap-1" {
		t.Fatalf("expected only the active snapshot to be listed, got %+v", all)
	}

	fetched, err := service.GetSnapshotById(context.Background(), "snap-2")
	if err != nil {
		t.Fatalf("expected a deleted snapshot to still be fetchable by id: %v", err)
	}
	if fetched.Status != SnapshotStatusDeleted {
		t.Fatalf("expected the fetched snapshot to report DELETED, got %q", fetched.Status)
	}
}

func TestUpdateSkillChangesOnlyTheTargetedSkill(t *testing.T) {
	existing := snapshotWithSkills("snap-1", "user-1",
		SkillSnapshot{ActivityType: ActivityTypeAttack, Name: "Attack", Level: 50, Experience: 100000, Rank: 1000},
		SkillSnapshot{ActivityType: ActivityTypeDefence, Name: "Defence", Level: 40, Experience: 50000, Rank: 2000},
	)
	existing.Bosses = []BossSnapshotData{{ActivityType: string(ActivityTypeZulrah), Name: "Zulrah", KillCount: 10, Rank: 5}}
	existing.Activities = []ActivitySnapshotData{{ActivityType: string(ActivityTypeLeaguePoints), Name: "League Points", Score: 1, Rank: 1}}

	service, _ := newTestSnapshotService(existing)

	level := 99
	experience := 13034431
	got, err := service.UpdateSkill(context.Background(), "snap-1", ActivityTypeAttack, &level, &experience, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	attack := got.GetSkill(ActivityTypeAttack)
	if attack.Level != 99 || attack.Experience != 13034431 {
		t.Fatalf("expected the targeted skill to be updated, got %+v", attack)
	}
	if attack.Rank != 1000 {
		t.Fatalf("expected the omitted rank to be preserved, got %d", attack.Rank)
	}

	defence := got.GetSkill(ActivityTypeDefence)
	if defence.Level != 40 || defence.Experience != 50000 || defence.Rank != 2000 {
		t.Fatalf("expected the untargeted skill to be byte-identical, got %+v", defence)
	}

	if len(got.Bosses) != 1 || got.Bosses[0].ActivityType != ActivityTypeZulrah || got.Bosses[0].KillCount != 10 {
		t.Fatalf("expected bosses to be unchanged, got %+v", got.Bosses)
	}
	if len(got.Activities) != 1 || got.Activities[0].ActivityType != ActivityTypeLeaguePoints || got.Activities[0].Score != 1 {
		t.Fatalf("expected activities to be unchanged, got %+v", got.Activities)
	}
}

func TestUpdateSkillRejectsAnActivityTypeNotOnTheSnapshot(t *testing.T) {
	existing := snapshotWithSkills("snap-1", "user-1",
		SkillSnapshot{ActivityType: ActivityTypeAttack, Name: "Attack", Level: 50},
	)

	service, _ := newTestSnapshotService(existing)

	level := 99
	if _, err := service.UpdateSkill(context.Background(), "snap-1", ActivityTypeDefence, &level, nil, nil); !errors.Is(err, ErrSnapshotValidation) {
		t.Fatalf("expected ErrSnapshotValidation, got %v", err)
	}
}
