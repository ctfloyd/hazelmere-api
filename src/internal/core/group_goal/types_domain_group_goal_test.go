package group_goal

import "testing"

const unrankedRank = -1

func positionGoal(targetRank int) GroupGoal {
	return GroupGoal{Type: GoalTypePosition, TargetRank: targetRank}
}

func rivalGoal(rivalRank int) GroupGoal {
	return GroupGoal{Type: GoalTypeGroup, TargetGroupName: "broh", TargetGroupRank: rivalRank}
}

func TestPositionGoalIsMetAtOrBetterThanTarget(t *testing.T) {
	goal := positionGoal(100)

	if !goal.IsMetBy(100) {
		t.Fatal("expected landing exactly on the target position to meet the goal")
	}
	if !goal.IsMetBy(37) {
		t.Fatal("expected a better position to meet the goal")
	}
	if goal.IsMetBy(101) {
		t.Fatal("expected a worse position to not meet the goal")
	}
}

func TestGroupGoalRequiresRankingAboveTheRival(t *testing.T) {
	goal := rivalGoal(50)

	if goal.IsMetBy(50) {
		t.Fatal("expected sharing the rival's position to not count as overtaking")
	}
	if !goal.IsMetBy(49) {
		t.Fatal("expected ranking above the rival to meet the goal")
	}
}

func TestGoalIsNeverMetWhileUnranked(t *testing.T) {
	if positionGoal(100).IsMetBy(-1) {
		t.Fatal("expected an unranked group to not meet a position goal")
	}
	if positionGoal(100).IsMetBy(0) {
		t.Fatal("expected a zero rank to not meet a position goal")
	}
}

func TestGroupGoalIsNotMetBeforeTheRivalIsLocated(t *testing.T) {
	goal := rivalGoal(0)

	if _, ok := goal.EffectiveTargetRank(); ok {
		t.Fatal("expected no target while the rival has never been located")
	}
	if goal.IsMetBy(1) {
		t.Fatal("expected a goal with an unknown rival to not be met, even from first place")
	}
}

func TestPositionsRemaining(t *testing.T) {
	goal := positionGoal(100)

	if got := goal.PositionsRemaining(250); got != 150 {
		t.Fatalf("expected 150 positions remaining, got %d", got)
	}
	if got := goal.PositionsRemaining(100); got != 0 {
		t.Fatalf("expected 0 positions remaining on the target, got %d", got)
	}
	if got := goal.PositionsRemaining(42); got != 0 {
		t.Fatalf("expected remaining to clamp at 0 once passed, got %d", got)
	}
}

func TestPositionsRemainingIsZeroWhenUnranked(t *testing.T) {
	if got := positionGoal(100).PositionsRemaining(unrankedRank); got != 0 {
		t.Fatalf("expected 0 positions remaining while unranked, got %d", got)
	}
}

func TestNeedsAnnouncementOnlyForUncelebratedAchievements(t *testing.T) {
	goal := positionGoal(100)
	goal.Status = GoalStatusAchieved

	if !goal.NeedsAnnouncement() {
		t.Fatal("expected a freshly achieved goal to need announcing")
	}

	announced := goal
	announced.AnnouncedAt = announced.CreatedAt.AddDate(0, 0, 1)
	if announced.NeedsAnnouncement() {
		t.Fatal("expected an announced goal to not be announced again")
	}

	pending := positionGoal(100)
	if pending.NeedsAnnouncement() {
		t.Fatal("expected an unmet goal to not need announcing")
	}
}

func TestIsFinishedCoversAchievedAndCancelled(t *testing.T) {
	for _, status := range []GoalStatus{GoalStatusAchieved, GoalStatusCancelled} {
		goal := positionGoal(100)
		goal.Status = status
		if !goal.IsFinished() {
			t.Fatalf("expected status %q to be finished", status)
		}
	}

	for _, status := range []GoalStatus{GoalStatusPending, GoalStatusActive} {
		goal := positionGoal(100)
		goal.Status = status
		if goal.IsFinished() {
			t.Fatalf("expected status %q to still be in the running", status)
		}
	}
}

func TestToDataCarriesTheTargetHolder(t *testing.T) {
	goal := positionGoal(350)
	goal.TargetHolderName = "ijzeremannen"
	goal.TargetHolderTotalLevel = 5411

	data := goal.ToData()

	if data.TargetHolderName != "ijzeremannen" {
		t.Fatalf("expected the holder name to survive ToData, got %q", data.TargetHolderName)
	}

	if data.TargetHolderTotalLevel != 5411 {
		t.Fatalf("expected the holder total level to survive ToData, got %d", data.TargetHolderTotalLevel)
	}
}

func TestTargetHolderRoundTripsThroughData(t *testing.T) {
	goal := positionGoal(350)
	goal.TargetHolderName = "quadraxis"
	goal.TargetHolderTotalLevel = 5410

	restored := GroupGoal{}.FromData(goal.ToData())

	if restored.TargetHolderName != goal.TargetHolderName {
		t.Fatalf("expected %q after a data round trip, got %q", goal.TargetHolderName, restored.TargetHolderName)
	}

	if restored.TargetHolderTotalLevel != goal.TargetHolderTotalLevel {
		t.Fatalf("expected %d after a data round trip, got %d", goal.TargetHolderTotalLevel, restored.TargetHolderTotalLevel)
	}
}
