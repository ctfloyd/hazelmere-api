package group_progress

import (
	"testing"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_snapshot"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

func neighbour(rank int, name string) group_snapshot.GroupNeighbour {
	return group_snapshot.GroupNeighbour{Rank: rank, Name: name, TotalLevel: 5000, TotalExperience: 1_000_000}
}

func rankedSnapshot(rank int, neighbours ...group_snapshot.GroupNeighbour) group_snapshot.GroupHiscoreSnapshot {
	return group_snapshot.GroupHiscoreSnapshot{GroupId: "group-1", Rank: rank, Neighbours: neighbours}
}

func TestPassedGroupsFromDiffIdentifiesGroupsCrossedFromAheadToBehind(t *testing.T) {
	baseline := rankedSnapshot(376,
		neighbour(373, "ijzeremannen"),
		neighbour(374, "canned bread"),
		neighbour(375, "quadraxis"),
		neighbour(377, "staying ahead"),
	)
	current := rankedSnapshot(374,
		neighbour(373, "ijzeremannen"),
		neighbour(375, "quadraxis"),
		neighbour(376, "tumor timmys"),
	)

	passed := passedGroupsFromDiff(baseline, current)

	if len(passed) != 1 {
		t.Fatalf("expected 1 passed group, got %d: %+v", len(passed), passed)
	}
	if passed[0].Name != "quadraxis" || passed[0].PreviousRank != 375 || passed[0].CurrentRank != 375 {
		t.Fatalf("unexpected passed group: %+v", passed[0])
	}
}

func TestPassedGroupsFromDiffMatchesByNormalisedName(t *testing.T) {
	baseline := rankedSnapshot(376, neighbour(375, "  Quadraxis  "))
	current := rankedSnapshot(374, neighbour(375, "quadraxis"))

	passed := passedGroupsFromDiff(baseline, current)

	if len(passed) != 1 || passed[0].Name != "quadraxis" {
		t.Fatalf("expected a case/whitespace-insensitive match, got %+v", passed)
	}
}

func TestPassedGroupsFromDiffSortsByCurrentRankAscending(t *testing.T) {
	baseline := rankedSnapshot(378,
		neighbour(375, "a"),
		neighbour(376, "b"),
		neighbour(377, "c"),
	)
	current := rankedSnapshot(374,
		neighbour(375, "a"),
		neighbour(376, "b"),
		neighbour(377, "c"),
	)

	passed := passedGroupsFromDiff(baseline, current)

	if len(passed) != 3 {
		t.Fatalf("expected 3 passed groups, got %d", len(passed))
	}
	if passed[0].Name != "a" || passed[1].Name != "b" || passed[2].Name != "c" {
		t.Fatalf("expected ascending rank order, got %+v", passed)
	}
}

func TestPassedGroupsFromDiffIgnoresGroupsThatWereAlreadyBehind(t *testing.T) {
	baseline := rankedSnapshot(376, neighbour(377, "staying behind"))
	current := rankedSnapshot(374, neighbour(377, "staying behind"))

	passed := passedGroupsFromDiff(baseline, current)

	if len(passed) != 0 {
		t.Fatalf("expected no passed groups, got %+v", passed)
	}
}

func TestPassedGroupsFromFallbackPicksRankRangeFromPositionsGained(t *testing.T) {
	current := rankedSnapshot(374,
		neighbour(373, "ijzeremannen"),
		neighbour(375, "quadraxis"),
		neighbour(376, "tumor timmys"),
		neighbour(377, "too far back"),
	)

	passed := passedGroupsFromFallback(current, 2)

	if len(passed) != 2 {
		t.Fatalf("expected 2 passed groups, got %d: %+v", len(passed), passed)
	}
	if passed[0].Name != "quadraxis" || passed[0].PreviousRank != 0 {
		t.Fatalf("expected quadraxis first with unknown previous rank, got %+v", passed[0])
	}
	if passed[1].Name != "tumor timmys" {
		t.Fatalf("expected tumor timmys second, got %+v", passed[1])
	}
}

func TestPassedGroupsFromFallbackRequiresPositiveGain(t *testing.T) {
	current := rankedSnapshot(374, neighbour(375, "quadraxis"))

	if passed := passedGroupsFromFallback(current, 0); passed != nil {
		t.Fatalf("expected no passed groups with zero gain, got %+v", passed)
	}
	if passed := passedGroupsFromFallback(current, -1); passed != nil {
		t.Fatalf("expected no passed groups with negative gain, got %+v", passed)
	}
}

func TestPassedGroupsFromFallbackRequiresRankedAndNeighbours(t *testing.T) {
	unranked := group_snapshot.GroupHiscoreSnapshot{GroupId: "group-1", Rank: api.UnrankedGroupRank}
	if passed := passedGroupsFromFallback(unranked, 5); passed != nil {
		t.Fatalf("expected no passed groups for an unranked snapshot, got %+v", passed)
	}

	noNeighbours := rankedSnapshot(374)
	if passed := passedGroupsFromFallback(noNeighbours, 5); passed != nil {
		t.Fatalf("expected no passed groups without neighbours, got %+v", passed)
	}
}

func TestHeadlinePassedSetWhenThePreviouslyShownRivalWasPassed(t *testing.T) {
	baseline := rankedSnapshot(376, neighbour(375, "quadraxis"))
	passed := []api.PassedGroup{{Name: "quadraxis", PreviousRank: 375, CurrentRank: 375}}

	if got := headlinePassed(baseline, passed); got != "quadraxis" {
		t.Fatalf("expected quadraxis as the headline, got %q", got)
	}
}

func TestHeadlinePassedEmptyWhenPreviousRivalWasNotPassed(t *testing.T) {
	baseline := rankedSnapshot(376, neighbour(375, "quadraxis"))
	passed := []api.PassedGroup{{Name: "someone else", CurrentRank: 380}}

	if got := headlinePassed(baseline, passed); got != "" {
		t.Fatalf("expected no headline when the rival was not passed, got %q", got)
	}
}

func TestHeadlinePassedEmptyWhenBaselineHasNoRivalNeighbour(t *testing.T) {
	baseline := rankedSnapshot(376)
	passed := []api.PassedGroup{{Name: "quadraxis", CurrentRank: 375}}

	if got := headlinePassed(baseline, passed); got != "" {
		t.Fatalf("expected no headline without a baseline rival, got %q", got)
	}
}

func TestRivalAheadResolvesNeighbourAtRankMinusOne(t *testing.T) {
	current := rankedSnapshot(374, neighbour(373, "ijzeremannen"), neighbour(375, "quadraxis"))

	rival := rivalAhead(current)

	if rival == nil || rival.Name != "ijzeremannen" || rival.Rank != 373 {
		t.Fatalf("expected ijzeremannen as the rival ahead, got %+v", rival)
	}
}

func TestRivalAheadNilWhenRankMinusOneNotInWindow(t *testing.T) {
	current := rankedSnapshot(374, neighbour(375, "quadraxis"))

	if rival := rivalAhead(current); rival != nil {
		t.Fatalf("expected no rival ahead when rank-1 is absent, got %+v", rival)
	}
}

func TestRivalAheadNilWhenUnranked(t *testing.T) {
	unranked := group_snapshot.GroupHiscoreSnapshot{GroupId: "group-1", Rank: api.UnrankedGroupRank, Neighbours: []group_snapshot.GroupNeighbour{neighbour(1, "someone")}}

	if rival := rivalAhead(unranked); rival != nil {
		t.Fatalf("expected no rival ahead when unranked, got %+v", rival)
	}
}

func TestAttachNeighbourMovementUsesFallbackWhenBaselinePredatesNeighbours(t *testing.T) {
	baseline := group_snapshot.GroupHiscoreSnapshot{GroupId: "group-1", Rank: 376}
	current := rankedSnapshot(374, neighbour(373, "ijzeremannen"), neighbour(375, "quadraxis"), neighbour(376, "tumor timmys"))

	progress := &api.GroupProgress{PositionsGained: 2}
	attachNeighbourMovement(progress, baseline, current, true)

	if len(progress.PassedGroups) != 2 {
		t.Fatalf("expected the fallback path to produce 2 passed groups, got %+v", progress.PassedGroups)
	}
	if progress.HeadlinePassed != "" {
		t.Fatalf("expected no headline on the fallback path, got %q", progress.HeadlinePassed)
	}
	if progress.RivalAhead == nil || progress.RivalAhead.Name != "ijzeremannen" {
		t.Fatalf("expected ijzeremannen as the rival ahead, got %+v", progress.RivalAhead)
	}
}

func TestAttachNeighbourMovementEmptyWithoutBaseline(t *testing.T) {
	baseline := group_snapshot.GroupHiscoreSnapshot{}
	current := rankedSnapshot(374, neighbour(375, "quadraxis"))

	progress := &api.GroupProgress{}
	attachNeighbourMovement(progress, baseline, current, false)

	if progress.PassedGroups != nil {
		t.Fatalf("expected no passed groups without a baseline, got %+v", progress.PassedGroups)
	}
	if progress.HeadlinePassed != "" {
		t.Fatalf("expected no headline without a baseline, got %q", progress.HeadlinePassed)
	}
	if progress.RivalAhead != nil {
		t.Fatalf("expected no rival ahead when rank-1 is absent, got %+v", progress.RivalAhead)
	}
}

func TestAttachNeighbourMovementEmptyWhenBaselineEqualsCurrent(t *testing.T) {
	same := rankedSnapshot(374, neighbour(373, "ijzeremannen"))

	progress := &api.GroupProgress{}
	attachNeighbourMovement(progress, same, same, false)

	if progress.PassedGroups != nil {
		t.Fatalf("expected no passed groups when baseline equals current, got %+v", progress.PassedGroups)
	}
	if progress.RivalAhead == nil || progress.RivalAhead.Name != "ijzeremannen" {
		t.Fatalf("expected the rival ahead to still resolve from the current snapshot, got %+v", progress.RivalAhead)
	}
}

func TestAttachNeighbourMovementEmptyWhenNeitherSnapshotHasNeighbours(t *testing.T) {
	baseline := group_snapshot.GroupHiscoreSnapshot{GroupId: "group-1", Rank: 376}
	current := group_snapshot.GroupHiscoreSnapshot{GroupId: "group-1", Rank: 374}

	progress := &api.GroupProgress{PositionsGained: 2}
	attachNeighbourMovement(progress, baseline, current, true)

	if progress.PassedGroups != nil {
		t.Fatalf("expected no passed groups without any neighbour data, got %+v", progress.PassedGroups)
	}
	if progress.RivalAhead != nil {
		t.Fatalf("expected no rival ahead without neighbour data, got %+v", progress.RivalAhead)
	}
}
