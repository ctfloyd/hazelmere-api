package group

import (
	"fmt"
	"strings"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

type GroupValidator interface {
	ValidateGroup(group Group) error
}

type groupValidator struct {
}

func NewGroupValidator() GroupValidator {
	return &groupValidator{}
}

func (gv *groupValidator) ValidateGroup(group Group) error {
	name := strings.TrimSpace(group.Name)
	if name == "" {
		return fmt.Errorf("group name must not be empty")
	}

	if len(name) > api.MaxGroupNameLength {
		return fmt.Errorf("group name must be at most %d characters, got %d", api.MaxGroupNameLength, len(name))
	}

	if group.Size < api.MinGroupSize || group.Size > api.MaxGroupSize {
		return fmt.Errorf("group size must be between %d and %d, got %d", api.MinGroupSize, api.MaxGroupSize, group.Size)
	}

	if group.DiscordChannelId == "" {
		return fmt.Errorf("group must have a discord channel id")
	}

	if group.GameMode != GameModeGroupIronman && group.GameMode != GameModeHardcoreGroupIronman {
		return fmt.Errorf("unknown group game mode %q", group.GameMode)
	}

	if group.TrackingStatus != TrackingStatusEnabled && group.TrackingStatus != TrackingStatusDisabled {
		return fmt.Errorf("unknown tracking status %q", group.TrackingStatus)
	}

	return nil
}
