package group_snapshot

import "testing"

func validSnapshot() GroupHiscoreSnapshot {
	return GroupHiscoreSnapshot{
		GroupId:         "group-1",
		Rank:            42,
		TotalLevel:      6633,
		TotalExperience: 580495630,
		Members: []GroupMemberSnapshot{
			{RunescapeName: "Jester", Level: 2376, Experience: 646170065},
		},
	}
}

func TestValidateSnapshotAcceptsValid(t *testing.T) {
	if err := NewGroupSnapshotValidator().ValidateSnapshot(validSnapshot()); err != nil {
		t.Fatalf("expected a valid snapshot to pass, got %v", err)
	}
}

func TestValidateSnapshotAcceptsUnranked(t *testing.T) {
	snapshot := validSnapshot()
	snapshot.Rank = UnrankedRank

	if err := NewGroupSnapshotValidator().ValidateSnapshot(snapshot); err != nil {
		t.Fatalf("expected an explicitly unranked snapshot to pass, got %v", err)
	}
}

func TestValidateSnapshotRejectsZeroRank(t *testing.T) {
	snapshot := validSnapshot()
	snapshot.Rank = 0

	if err := NewGroupSnapshotValidator().ValidateSnapshot(snapshot); err == nil {
		t.Fatal("expected an unset rank to be rejected")
	}
}

func TestValidateSnapshotRejectsMissingGroup(t *testing.T) {
	snapshot := validSnapshot()
	snapshot.GroupId = ""

	if err := NewGroupSnapshotValidator().ValidateSnapshot(snapshot); err == nil {
		t.Fatal("expected a snapshot without a group to be rejected")
	}
}

func TestValidateSnapshotRejectsNoMembers(t *testing.T) {
	snapshot := validSnapshot()
	snapshot.Members = nil

	if err := NewGroupSnapshotValidator().ValidateSnapshot(snapshot); err == nil {
		t.Fatal("expected a snapshot without members to be rejected")
	}
}

func TestValidateSnapshotRejectsTooManyMembers(t *testing.T) {
	snapshot := validSnapshot()
	snapshot.Members = make([]GroupMemberSnapshot, 6)

	if err := NewGroupSnapshotValidator().ValidateSnapshot(snapshot); err == nil {
		t.Fatal("expected more members than a group can hold to be rejected")
	}
}

func TestValidateSnapshotRejectsNegativeTotals(t *testing.T) {
	snapshot := validSnapshot()
	snapshot.TotalExperience = -1

	if err := NewGroupSnapshotValidator().ValidateSnapshot(snapshot); err == nil {
		t.Fatal("expected negative total experience to be rejected")
	}
}
