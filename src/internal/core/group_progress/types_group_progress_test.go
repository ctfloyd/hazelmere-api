package group_progress

import (
	"testing"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_snapshot"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

func snapshot(members ...group_snapshot.GroupMemberSnapshot) group_snapshot.GroupHiscoreSnapshot {
	return group_snapshot.GroupHiscoreSnapshot{GroupId: "group-1", Members: members}
}

func member(name string, level int, xp int64) group_snapshot.GroupMemberSnapshot {
	return group_snapshot.GroupMemberSnapshot{RunescapeName: name, Level: level, Experience: xp}
}

func TestMemberProgressDiffsLevelsAndExperience(t *testing.T) {
	from := snapshot(member("Jester", 2000, 500), member("Khexar", 1000, 100))
	to := snapshot(member("Jester", 2010, 700), member("Khexar", 1001, 150))

	progress := memberProgressBetween(from, to)

	if len(progress) != 2 {
		t.Fatalf("expected 2 members, got %d", len(progress))
	}

	if progress[0].RunescapeName != "Jester" {
		t.Fatalf("expected the biggest contributor first, got %s", progress[0].RunescapeName)
	}
	if progress[0].LevelsGained != 10 || progress[0].ExperienceGained != 200 {
		t.Fatalf("unexpected gains for Jester: %+v", progress[0])
	}
	if progress[1].LevelsGained != 1 || progress[1].ExperienceGained != 50 {
		t.Fatalf("unexpected gains for Khexar: %+v", progress[1])
	}
}

func TestMemberProgressCreditsJoinersWithTheirTotals(t *testing.T) {
	from := snapshot(member("Jester", 2000, 500))
	to := snapshot(member("Jester", 2000, 500), member("Maximoff", 1500, 300))

	progress := memberProgressBetween(from, to)

	joined, found := findMember(progress, "Maximoff")
	if !found {
		t.Fatal("expected a member who joined mid-window to appear")
	}
	if joined.LevelsGained != 1500 || joined.ExperienceGained != 300 {
		t.Fatalf("expected a joiner to be credited with their totals, got %+v", joined)
	}
}

func TestMemberProgressDropsMembersWhoLeft(t *testing.T) {
	from := snapshot(member("Jester", 2000, 500), member("Khexar", 1000, 100))
	to := snapshot(member("Jester", 2000, 500))

	progress := memberProgressBetween(from, to)

	if _, found := findMember(progress, "Khexar"); found {
		t.Fatal("expected a departed member to be omitted rather than reported as a loss")
	}
	if len(progress) != 1 {
		t.Fatalf("expected only the remaining member, got %d", len(progress))
	}
}

func TestMemberProgressIsStableForEqualGains(t *testing.T) {
	from := snapshot(member("Zebra", 100, 10), member("Alpha", 100, 10))
	to := snapshot(member("Zebra", 105, 20), member("Alpha", 105, 20))

	progress := memberProgressBetween(from, to)

	if progress[0].RunescapeName != "Alpha" {
		t.Fatalf("expected ties to break on name, got %s first", progress[0].RunescapeName)
	}
}

func TestPositionsGainedTreatsLowerRankAsBetter(t *testing.T) {
	gained, ok := positionsGained(250, 100)
	if !ok {
		t.Fatal("expected two ranked positions to produce a delta")
	}
	if gained != 150 {
		t.Fatalf("expected climbing 150 places, got %d", gained)
	}

	lost, ok := positionsGained(100, 120)
	if !ok || lost != -20 {
		t.Fatalf("expected slipping 20 places to be -20, got %d (ok=%v)", lost, ok)
	}
}

func TestPositionsGainedRejectsUnranked(t *testing.T) {
	if _, ok := positionsGained(-1, 100); ok {
		t.Fatal("expected a move from unranked to not be a number of places")
	}
	if _, ok := positionsGained(100, -1); ok {
		t.Fatal("expected a move to unranked to not be a number of places")
	}
}

func TestMemberTotalsAttributeNoGains(t *testing.T) {
	totals := memberTotals(snapshot(member("Jester", 2000, 500)))

	if len(totals) != 1 {
		t.Fatalf("expected 1 member, got %d", len(totals))
	}
	if totals[0].LevelsGained != 0 || totals[0].ExperienceGained != 0 {
		t.Fatalf("expected no gains without a baseline, got %+v", totals[0])
	}
	if totals[0].Level != 2000 {
		t.Fatalf("expected the current total to be reported, got %d", totals[0].Level)
	}
}

func TestTotalsSumMemberContributions(t *testing.T) {
	from := snapshot(member("Jester", 2000, 500), member("Khexar", 1000, 100))
	to := snapshot(member("Jester", 2010, 700), member("Khexar", 1001, 150))

	progress := memberProgressBetween(from, to)

	if got := totalLevelsGained(progress); got != 11 {
		t.Fatalf("expected 11 levels gained, got %d", got)
	}
	if got := totalExperienceGained(progress); got != 250 {
		t.Fatalf("expected 250 experience gained, got %d", got)
	}
}

func findMember(progress []api.GroupMemberProgress, name string) (api.GroupMemberProgress, bool) {
	for _, entry := range progress {
		if entry.RunescapeName == name {
			return entry, true
		}
	}
	return api.GroupMemberProgress{}, false
}
