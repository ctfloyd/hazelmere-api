package group_goal

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/group"
	"github.com/ctfloyd/hazelmere-api/src/internal/database"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
)

type fakeGroupGoalRepository struct {
	goalsById map[string]GroupGoalData
}

func newFakeGroupGoalRepository(existing ...GroupGoalData) *fakeGroupGoalRepository {
	repo := &fakeGroupGoalRepository{goalsById: make(map[string]GroupGoalData)}
	for _, g := range existing {
		repo.goalsById[g.Id] = g
	}
	return repo
}

func (r *fakeGroupGoalRepository) GetGoalById(_ context.Context, id string) (GroupGoalData, error) {
	g, ok := r.goalsById[id]
	if !ok {
		return GroupGoalData{}, database.ErrNotFound
	}
	return g, nil
}

func (r *fakeGroupGoalRepository) GetGoalsForGroup(_ context.Context, groupId string) ([]GroupGoalData, error) {
	var goals []GroupGoalData
	for _, g := range r.goalsById {
		if g.GroupId == groupId {
			goals = append(goals, g)
		}
	}
	sort.Slice(goals, func(i, j int) bool {
		if goals[i].Sequence != goals[j].Sequence {
			return goals[i].Sequence < goals[j].Sequence
		}
		return goals[i].CreatedAt.Before(goals[j].CreatedAt)
	})
	return goals, nil
}

func (r *fakeGroupGoalRepository) InsertGoal(_ context.Context, goal GroupGoalData) (GroupGoalData, error) {
	r.goalsById[goal.Id] = goal
	return goal, nil
}

func (r *fakeGroupGoalRepository) UpdateGoal(_ context.Context, goal GroupGoalData) (GroupGoalData, error) {
	r.goalsById[goal.Id] = goal
	return goal, nil
}

func (r *fakeGroupGoalRepository) MarkAnnounced(_ context.Context, id string, announcedAt time.Time) (GroupGoalData, bool, error) {
	g, ok := r.goalsById[id]
	if !ok {
		return GroupGoalData{}, false, nil
	}
	if !g.AnnouncedAt.IsZero() {
		return g, false, nil
	}
	g.AnnouncedAt = announcedAt
	r.goalsById[id] = g
	return g, true, nil
}

type fakeGroupRepositoryForGoals struct {
	groupsById map[string]group.GroupData
}

func newFakeGroupRepositoryForGoals(existing ...group.GroupData) *fakeGroupRepositoryForGoals {
	repo := &fakeGroupRepositoryForGoals{groupsById: make(map[string]group.GroupData)}
	for _, g := range existing {
		repo.groupsById[g.Id] = g
	}
	return repo
}

func (r *fakeGroupRepositoryForGoals) GetGroupById(_ context.Context, id string) (group.GroupData, error) {
	g, ok := r.groupsById[id]
	if !ok {
		return group.GroupData{}, database.ErrNotFound
	}
	return g, nil
}

func (r *fakeGroupRepositoryForGoals) GetGroupByNameAndSize(_ context.Context, name string, size int) (group.GroupData, error) {
	for _, g := range r.groupsById {
		if g.Name == name && g.Size == size {
			return g, nil
		}
	}
	return group.GroupData{}, database.ErrNotFound
}

func (r *fakeGroupRepositoryForGoals) GetAllGroups(_ context.Context) ([]group.GroupData, error) {
	groups := make([]group.GroupData, 0, len(r.groupsById))
	for _, g := range r.groupsById {
		groups = append(groups, g)
	}
	return groups, nil
}

func (r *fakeGroupRepositoryForGoals) GetGroupsWithTrackingEnabled(_ context.Context) ([]group.GroupData, error) {
	return r.GetAllGroups(context.Background())
}

func (r *fakeGroupRepositoryForGoals) CreateGroup(_ context.Context, g group.GroupData) (group.GroupData, error) {
	r.groupsById[g.Id] = g
	return g, nil
}

func (r *fakeGroupRepositoryForGoals) UpdateGroup(_ context.Context, g group.GroupData) (group.GroupData, error) {
	r.groupsById[g.Id] = g
	return g, nil
}

const testGroupId = "group-1"

func newTestGroupGoalService(goals ...GroupGoalData) (GroupGoalService, *fakeGroupGoalRepository) {
	repo := newFakeGroupGoalRepository(goals...)
	groupRepo := newFakeGroupRepositoryForGoals(group.GroupData{Id: testGroupId, Name: "test"})
	mon := monitor.New(hz_logger.NewZeroLogAdapater(hz_logger.LogLevelError))
	return NewGroupGoalService(mon, repo, groupRepo, NewGroupGoalValidator()), repo
}

func goalData(id string, sequence int, status GoalStatus) GroupGoalData {
	return GroupGoalData{
		Id:         id,
		GroupId:    testGroupId,
		Type:       string(GoalTypePosition),
		TargetRank: 100,
		Status:     string(status),
		Sequence:   sequence,
		CreatedAt:  time.Unix(int64(sequence), 0),
	}
}

func TestCancelTransitionsFromEachStatus(t *testing.T) {
	tests := []struct {
		name      string
		status    GoalStatus
		expectErr bool
	}{
		{"pending", GoalStatusPending, false},
		{"active", GoalStatusActive, false},
		{"achieved", GoalStatusAchieved, true},
		{"cancelled", GoalStatusCancelled, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, _ := newTestGroupGoalService(goalData("goal-1", 1, tt.status))

			got, err := service.Cancel(context.Background(), "goal-1")

			if tt.expectErr {
				if err == nil {
					t.Fatalf("expected cancelling a %q goal to fail", tt.status)
				}
				if !errors.Is(err, ErrGoalValidation) {
					t.Fatalf("expected ErrGoalValidation, got %v", err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Status != GoalStatusCancelled {
				t.Fatalf("expected status CANCELLED, got %q", got.Status)
			}
		})
	}
}

func TestReorderRenumbersSiblingsContiguously(t *testing.T) {
	tests := []struct {
		name          string
		targetGoal    string
		targetSeq     int
		expectedOrder []string
	}{
		{"moveUp", "c", 1, []string{"c", "a", "b"}},
		{"moveDown", "a", 3, []string{"b", "c", "a"}},
		{"moveToFrontBeyondRange", "c", -5, []string{"c", "a", "b"}},
		{"moveToEndBeyondRange", "a", 99, []string{"b", "c", "a"}},
		{"noop", "b", 2, []string{"a", "b", "c"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, repo := newTestGroupGoalService(
				goalData("a", 1, GoalStatusPending),
				goalData("b", 2, GoalStatusPending),
				goalData("c", 3, GoalStatusPending),
			)

			if _, err := service.Reorder(context.Background(), tt.targetGoal, tt.targetSeq); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			siblings, err := repo.GetGoalsForGroup(context.Background(), testGroupId)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(siblings) != len(tt.expectedOrder) {
				t.Fatalf("expected %d goals, got %d", len(tt.expectedOrder), len(siblings))
			}

			for i, g := range siblings {
				if g.Id != tt.expectedOrder[i] {
					t.Fatalf("expected order %v, got %v", tt.expectedOrder, idsOf(siblings))
				}
				if g.Sequence != i+1 {
					t.Fatalf("expected sequence %d at position %d, got %d", i+1, i, g.Sequence)
				}
			}
		})
	}
}

func idsOf(goals []GroupGoalData) []string {
	ids := make([]string, len(goals))
	for i, g := range goals {
		ids[i] = g.Id
	}
	return ids
}

func TestReorderRejectsAFinishedGoal(t *testing.T) {
	for _, status := range []GoalStatus{GoalStatusAchieved, GoalStatusCancelled} {
		t.Run(string(status), func(t *testing.T) {
			service, _ := newTestGroupGoalService(goalData("a", 1, status))

			if _, err := service.Reorder(context.Background(), "a", 1); !errors.Is(err, ErrGoalValidation) {
				t.Fatalf("expected ErrGoalValidation for a %q goal, got %v", status, err)
			}
		})
	}
}

func TestRetargetClearsCachedHolderFields(t *testing.T) {
	existing := goalData("a", 1, GoalStatusActive)
	existing.TargetGroupRank = 5
	existing.TargetGroupRankObservedAt = time.Now()
	existing.TargetHolderName = "rival"
	existing.TargetHolderTotalLevel = 2000

	service, _ := newTestGroupGoalService(existing)

	got, err := service.Retarget(context.Background(), "a", 50, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.TargetRank != 50 {
		t.Fatalf("expected the new target rank to apply, got %d", got.TargetRank)
	}
	if got.TargetGroupRank != 0 {
		t.Fatalf("expected the cached target group rank to be cleared, got %d", got.TargetGroupRank)
	}
	if !got.TargetGroupRankObservedAt.IsZero() {
		t.Fatalf("expected the cached observation time to be cleared, got %v", got.TargetGroupRankObservedAt)
	}
	if got.TargetHolderName != "" {
		t.Fatalf("expected the cached holder name to be cleared, got %q", got.TargetHolderName)
	}
	if got.TargetHolderTotalLevel != 0 {
		t.Fatalf("expected the cached holder total level to be cleared, got %d", got.TargetHolderTotalLevel)
	}
}

func TestRetargetToAGroupClearsTheRankAndSwitchesType(t *testing.T) {
	existing := goalData("a", 1, GoalStatusActive)

	service, _ := newTestGroupGoalService(existing)

	got, err := service.Retarget(context.Background(), "a", 0, "rivals")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.Type != GoalTypeGroup {
		t.Fatalf("expected the goal to become a group goal, got %q", got.Type)
	}
	if got.TargetGroupName != "rivals" {
		t.Fatalf("expected the target group name to apply, got %q", got.TargetGroupName)
	}
	if got.TargetRank != 0 {
		t.Fatalf("expected the old target rank to be cleared, got %d", got.TargetRank)
	}
}

func TestRetargetRejectsBothOptions(t *testing.T) {
	service, _ := newTestGroupGoalService(goalData("a", 1, GoalStatusActive))

	if _, err := service.Retarget(context.Background(), "a", 50, "rivals"); !errors.Is(err, ErrGoalValidation) {
		t.Fatalf("expected ErrGoalValidation when both options are supplied, got %v", err)
	}
}

func TestRetargetRejectsNeitherOption(t *testing.T) {
	service, _ := newTestGroupGoalService(goalData("a", 1, GoalStatusActive))

	if _, err := service.Retarget(context.Background(), "a", 0, ""); !errors.Is(err, ErrGoalValidation) {
		t.Fatalf("expected ErrGoalValidation when neither option is supplied, got %v", err)
	}
}

func TestRetargetRejectsAFinishedGoal(t *testing.T) {
	for _, status := range []GoalStatus{GoalStatusAchieved, GoalStatusCancelled} {
		t.Run(string(status), func(t *testing.T) {
			service, _ := newTestGroupGoalService(goalData("a", 1, status))

			if _, err := service.Retarget(context.Background(), "a", 50, ""); !errors.Is(err, ErrGoalValidation) {
				t.Fatalf("expected ErrGoalValidation for a %q goal, got %v", status, err)
			}
		})
	}
}
