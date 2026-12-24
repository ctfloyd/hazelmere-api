package group_goal

import (
	"fmt"
	"strings"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

type GroupGoalValidator interface {
	ValidateGoal(goal GroupGoal) error
}

type groupGoalValidator struct {
}

func NewGroupGoalValidator() GroupGoalValidator {
	return &groupGoalValidator{}
}

func (v *groupGoalValidator) ValidateGoal(goal GroupGoal) error {
	if goal.GroupId == "" {
		return fmt.Errorf("goal must reference a group")
	}

	switch goal.Type {
	case GoalTypePosition:
		if goal.TargetRank < 1 {
			return fmt.Errorf("a position goal must target rank 1 or better than %d", goal.TargetRank)
		}
		if goal.TargetGroupName != "" {
			return fmt.Errorf("a position goal must not also name a target group")
		}
	case GoalTypeGroup:
		name := strings.TrimSpace(goal.TargetGroupName)
		if name == "" {
			return fmt.Errorf("a group goal must name the group to overtake")
		}
		if len(name) > api.MaxGroupNameLength {
			return fmt.Errorf("target group name must be at most %d characters, got %d", api.MaxGroupNameLength, len(name))
		}
		if goal.TargetRank != 0 {
			return fmt.Errorf("a group goal must not also target a fixed rank")
		}
	default:
		return fmt.Errorf("unknown goal type %q", goal.Type)
	}

	return nil
}
