package group_snapshot

import "testing"

func snapshotWithMembers(groupId string, totalLevel int, totalXp int64, members ...GroupMemberSnapshot) GroupHiscoreSnapshot {
	return GroupHiscoreSnapshot{
		GroupId:         groupId,
		TotalLevel:      totalLevel,
		TotalExperience: totalXp,
		Members:         members,
	}
}

func TestGetMemberIsCaseInsensitive(t *testing.T) {
	snapshot := snapshotWithMembers("group-1", 100, 1000,
		GroupMemberSnapshot{RunescapeName: "Deli Cashier", Level: 50, Experience: 500},
	)

	member, ok := snapshot.GetMember("deli cashier")
	if !ok {
		t.Fatal("expected member lookup to ignore casing, because the hiscores do not preserve it")
	}
	if member.Level != 50 {
		t.Fatalf("expected the matched member, got level %d", member.Level)
	}
}

func TestIsRankedRejectsUnranked(t *testing.T) {
	snapshot := snapshotWithMembers("group-1", 100, 1000)
	snapshot.Rank = UnrankedRank

	if snapshot.IsRanked() {
		t.Fatal("expected an unranked snapshot to not report a position")
	}
}
