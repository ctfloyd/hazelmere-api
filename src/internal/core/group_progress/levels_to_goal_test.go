package group_progress

import (
	"testing"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_goal"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_snapshot"
)

func levelsToGoal(goal group_goal.GroupGoal, current group_snapshot.GroupHiscoreSnapshot) int {
	if goal.TargetHolderTotalLevel > current.TotalLevel {
		return goal.TargetHolderTotalLevel - current.TotalLevel
	}
	return 0
}

func TestLevelsToGoalReportsTheGap(t *testing.T) {
	goal := group_goal.GroupGoal{TargetHolderTotalLevel: 5464}
	current := group_snapshot.GroupHiscoreSnapshot{TotalLevel: 5410}

	if got := levelsToGoal(goal, current); got != 54 {
		t.Fatalf("expected 54 levels to the holder, got %d", got)
	}
}

func TestLevelsToGoalIsZeroWhenAlreadyAhead(t *testing.T) {
	// Ahead on levels but still behind on rank means the gap is experience,
	// not levels, so reporting a negative number would be nonsense.
	goal := group_goal.GroupGoal{TargetHolderTotalLevel: 5400}
	current := group_snapshot.GroupHiscoreSnapshot{TotalLevel: 5410}

	if got := levelsToGoal(goal, current); got != 0 {
		t.Fatalf("expected no level gap when already ahead, got %d", got)
	}
}

func TestLevelsToGoalIsZeroWhenHolderUnknown(t *testing.T) {
	goal := group_goal.GroupGoal{}
	current := group_snapshot.GroupHiscoreSnapshot{TotalLevel: 5410}

	if got := levelsToGoal(goal, current); got != 0 {
		t.Fatalf("expected no gap when the holder has not been observed, got %d", got)
	}
}
