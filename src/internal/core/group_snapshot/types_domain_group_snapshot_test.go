package group_snapshot

import (
	"testing"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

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

func TestNeighboursRoundTripThroughApiAndData(t *testing.T) {
	apiSnapshot := api.GroupHiscoreSnapshot{
		GroupId: "group-1",
		Rank:    374,
		Neighbours: []api.GroupNeighbour{
			{Rank: 373, Name: "ijzeremannen", TotalLevel: 5411, TotalExperience: 1},
			{Rank: 375, Name: "quadraxis", TotalLevel: 5410, TotalExperience: 2},
		},
	}

	domain := GroupHiscoreSnapshot{}.FromAPI(apiSnapshot)
	data := domain.ToData()
	roundTrippedDomain := GroupHiscoreSnapshot{}.FromData(data)
	roundTrippedApi := roundTrippedDomain.ToAPI()

	if len(roundTrippedApi.Neighbours) != 2 {
		t.Fatalf("expected 2 neighbours to survive the round trip, got %d", len(roundTrippedApi.Neighbours))
	}
	if roundTrippedApi.Neighbours[0] != apiSnapshot.Neighbours[0] || roundTrippedApi.Neighbours[1] != apiSnapshot.Neighbours[1] {
		t.Fatalf("expected neighbours to be preserved exactly, got %+v", roundTrippedApi.Neighbours)
	}
}

func TestNeighboursAreOptionalAndDoNotPanicWhenAbsent(t *testing.T) {
	apiSnapshot := api.GroupHiscoreSnapshot{GroupId: "group-1", Rank: 374}

	domain := GroupHiscoreSnapshot{}.FromAPI(apiSnapshot)
	data := domain.ToData()
	roundTrippedDomain := GroupHiscoreSnapshot{}.FromData(data)
	roundTrippedApi := roundTrippedDomain.ToAPI()

	if len(roundTrippedApi.Neighbours) != 0 {
		t.Fatalf("expected no neighbours when none were provided, got %+v", roundTrippedApi.Neighbours)
	}
}
