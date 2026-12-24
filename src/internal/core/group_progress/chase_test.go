package group_progress

import (
	"testing"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_goal"
)

func achieved(sequence int, at time.Time) group_goal.GroupGoal {
	return group_goal.GroupGoal{
		Id:         timeKey(sequence),
		Sequence:   sequence,
		Status:     group_goal.GoalStatusAchieved,
		AchievedAt: at,
	}
}

func timeKey(sequence int) string {
	return string(rune('a' + sequence))
}

func TestPreviousAchievementFindsTheGoalJustBefore(t *testing.T) {
	base := time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC)

	first := achieved(1, base)
	second := achieved(2, base.AddDate(0, 0, 10))
	third := achieved(3, base.AddDate(0, 0, 25))

	goals := []group_goal.GroupGoal{first, second, third}

	if got := previousAchievement(goals, third); !got.Equal(second.AchievedAt) {
		t.Fatalf("expected the chase for goal 3 to start when goal 2 was met, got %v", got)
	}
	if got := previousAchievement(goals, second); !got.Equal(first.AchievedAt) {
		t.Fatalf("expected the chase for goal 2 to start when goal 1 was met, got %v", got)
	}
}

func TestPreviousAchievementIsZeroForTheFirstGoal(t *testing.T) {
	base := time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC)
	first := achieved(1, base)

	if got := previousAchievement([]group_goal.GroupGoal{first}, first); !got.IsZero() {
		t.Fatalf("expected no previous achievement for the first goal, got %v", got)
	}
}

func TestPreviousAchievementIgnoresLaterGoals(t *testing.T) {
	base := time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC)

	second := achieved(2, base.AddDate(0, 0, 10))
	third := achieved(3, base.AddDate(0, 0, 25))

	// A goal further down the queue must never be treated as the one this
	// chase followed, even though it was achieved.
	if got := previousAchievement([]group_goal.GroupGoal{second, third}, second); !got.IsZero() {
		t.Fatalf("expected a later goal to be ignored, got %v", got)
	}
}

func TestPreviousAchievementIgnoresUnfinishedGoals(t *testing.T) {
	base := time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC)

	pending := group_goal.GroupGoal{Id: "pending", Sequence: 1, Status: group_goal.GoalStatusActive}
	current := achieved(2, base)

	if got := previousAchievement([]group_goal.GroupGoal{pending, current}, current); !got.IsZero() {
		t.Fatalf("expected an unachieved goal to not start the chase, got %v", got)
	}
}

func TestPreviousAchievementPicksTheMostRecent(t *testing.T) {
	base := time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC)

	first := achieved(1, base)
	second := achieved(2, base.AddDate(0, 0, 10))
	current := achieved(3, base.AddDate(0, 0, 25))

	if got := previousAchievement([]group_goal.GroupGoal{first, second, current}, current); !got.Equal(second.AchievedAt) {
		t.Fatalf("expected the most recent prior achievement, got %v", got)
	}
}

func TestPreviousAchievementExcludesTiedSequences(t *testing.T) {
	base := time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC)

	// Sequence is client-settable via CreateGroupGoalRequest, so two goals can
	// share a sequence. A tie must never be treated as a predecessor.
	tied := achieved(2, base)
	current := achieved(2, base.AddDate(0, 0, 5))

	if got := previousAchievement([]group_goal.GroupGoal{tied, current}, current); !got.IsZero() {
		t.Fatalf("expected a tied sequence to never be treated as a predecessor, got %v", got)
	}
}

func TestPreviousAchievementTieBreaksByLowerSequence(t *testing.T) {
	base := time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC)

	lower := achieved(1, base)
	tied := achieved(2, base.AddDate(0, 0, 3))
	current := achieved(2, base.AddDate(0, 0, 5))

	got := previousAchievement([]group_goal.GroupGoal{lower, tied, current}, current)
	if !got.Equal(lower.AchievedAt) {
		t.Fatalf("expected only the strictly-lower sequence to count as a predecessor, got %v", got)
	}
}

func TestResolveChaseStartUsesFollowsWhenPresent(t *testing.T) {
	base := time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC)
	follows := base.AddDate(0, 0, 10)
	goal := group_goal.GroupGoal{StartedAt: base, AchievedAt: base.AddDate(0, 0, 20)}

	chaseStartedAt, followsGoalAchievedAt := resolveChaseStart(goal, follows)
	if !chaseStartedAt.Equal(follows) {
		t.Fatalf("expected chase to start when the prior goal was achieved, got %v", chaseStartedAt)
	}
	if !followsGoalAchievedAt.Equal(follows) {
		t.Fatalf("expected FollowsGoalAchievedAt to be preserved, got %v", followsGoalAchievedAt)
	}
}

func TestResolveChaseStartFallsBackToGoalStartedAt(t *testing.T) {
	base := time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC)
	goal := group_goal.GroupGoal{StartedAt: base, AchievedAt: base.AddDate(0, 0, 20)}

	chaseStartedAt, followsGoalAchievedAt := resolveChaseStart(goal, time.Time{})
	if !chaseStartedAt.Equal(goal.StartedAt) {
		t.Fatalf("expected chase to start when the goal itself started, got %v", chaseStartedAt)
	}
	if !followsGoalAchievedAt.IsZero() {
		t.Fatalf("expected no FollowsGoalAchievedAt without a predecessor, got %v", followsGoalAchievedAt)
	}
}

func TestResolveChaseStartFloorsNegativeDurationFromUnenforcedTimestamps(t *testing.T) {
	base := time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		goal    group_goal.GroupGoal
		follows time.Time
	}{
		{
			name:    "chase started after the goal's own StartedAt",
			goal:    group_goal.GroupGoal{StartedAt: base.AddDate(0, 0, 5), AchievedAt: base},
			follows: time.Time{},
		},
		{
			name:    "chase started after the goal via a predecessor's achievement",
			goal:    group_goal.GroupGoal{StartedAt: base, AchievedAt: base},
			follows: base.AddDate(0, 0, 1),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chaseStartedAt, followsGoalAchievedAt := resolveChaseStart(tt.goal, tt.follows)
			if !chaseStartedAt.IsZero() {
				t.Fatalf("expected ChaseStartedAt to be zeroed when it would precede AchievedAt, got %v", chaseStartedAt)
			}
			if !followsGoalAchievedAt.IsZero() {
				t.Fatalf("expected FollowsGoalAchievedAt to be zeroed alongside ChaseStartedAt, got %v", followsGoalAchievedAt)
			}
		})
	}
}
