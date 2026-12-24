package group_snapshot

import (
	"fmt"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

type GroupSnapshotValidator interface {
	ValidateSnapshot(snapshot GroupHiscoreSnapshot) error
}

type groupSnapshotValidator struct {
}

func NewGroupSnapshotValidator() GroupSnapshotValidator {
	return &groupSnapshotValidator{}
}

func (v *groupSnapshotValidator) ValidateSnapshot(snapshot GroupHiscoreSnapshot) error {
	if snapshot.GroupId == "" {
		return fmt.Errorf("group snapshot must reference a group")
	}

	if len(snapshot.Members) == 0 {
		return fmt.Errorf("group snapshot must contain at least one member")
	}

	if snapshot.Rank == 0 {
		return fmt.Errorf("group snapshot rank must be positive or %d when unranked", UnrankedRank)
	}

	if snapshot.Rank < UnrankedRank {
		return fmt.Errorf("group snapshot rank %d is not a valid position", snapshot.Rank)
	}

	if snapshot.TotalLevel < 0 {
		return fmt.Errorf("group snapshot total level must not be negative, got %d", snapshot.TotalLevel)
	}

	if snapshot.TotalExperience < 0 {
		return fmt.Errorf("group snapshot total experience must not be negative, got %d", snapshot.TotalExperience)
	}

	if len(snapshot.Members) > api.MaxGroupSize {
		return fmt.Errorf("group snapshot has %d members, more than the %d a group can hold", len(snapshot.Members), api.MaxGroupSize)
	}

	return nil
}
