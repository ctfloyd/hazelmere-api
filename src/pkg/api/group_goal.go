package api

import "time"

type GroupGoalType string

const (
	GroupGoalTypePosition GroupGoalType = "POSITION"

	GroupGoalTypeGroup GroupGoalType = "GROUP"
)

func GroupGoalTypeFromValue(value string) GroupGoalType {
	if value == string(GroupGoalTypeGroup) {
		return GroupGoalTypeGroup
	}

	return GroupGoalTypePosition
}

type GroupGoalStatus string

const (
	GroupGoalStatusPending   GroupGoalStatus = "PENDING"
	GroupGoalStatusActive    GroupGoalStatus = "ACTIVE"
	GroupGoalStatusAchieved  GroupGoalStatus = "ACHIEVED"
	GroupGoalStatusCancelled GroupGoalStatus = "CANCELLED"
)

func GroupGoalStatusFromValue(value string) GroupGoalStatus {
	switch value {
	case string(GroupGoalStatusActive):
		return GroupGoalStatusActive
	case string(GroupGoalStatusAchieved):
		return GroupGoalStatusAchieved
	case string(GroupGoalStatusCancelled):
		return GroupGoalStatusCancelled
	default:
		return GroupGoalStatusPending
	}
}

type GroupGoal struct {
	Id      string        `json:"id"`
	GroupId string        `json:"groupId"`
	Type    GroupGoalType `json:"type"`

	TargetRank int `json:"targetRank,omitempty"`

	TargetGroupName string `json:"targetGroupName,omitempty"`

	TargetGroupRank           int       `json:"targetGroupRank,omitempty"`
	TargetGroupRankObservedAt time.Time `json:"targetGroupRankObservedAt,omitempty"`

	TargetHolderName       string `json:"targetHolderName,omitempty"`
	TargetHolderTotalLevel int    `json:"targetHolderTotalLevel,omitempty"`

	Status GroupGoalStatus `json:"status"`

	Sequence  int       `json:"sequence"`
	CreatedAt time.Time `json:"createdAt"`

	StartRank       int       `json:"startRank,omitempty"`
	StartSnapshotId string    `json:"startSnapshotId,omitempty"`
	StartedAt       time.Time `json:"startedAt,omitempty"`

	AchievedRank       int       `json:"achievedRank,omitempty"`
	AchievedSnapshotId string    `json:"achievedSnapshotId,omitempty"`
	AchievedAt         time.Time `json:"achievedAt,omitempty"`

	AnnouncedAt time.Time `json:"announcedAt,omitempty"`
}

func (g *GroupGoal) IsAchieved() bool {
	return g.Status == GroupGoalStatusAchieved
}

func (g *GroupGoal) IsActive() bool {
	return g.Status == GroupGoalStatusActive
}

func (g *GroupGoal) NeedsAnnouncement() bool {
	return g.IsAchieved() && g.AnnouncedAt.IsZero()
}

func (g *GroupGoal) EffectiveTargetRank() (int, bool) {
	if g.Type == GroupGoalTypeGroup {
		if g.TargetGroupRank <= 0 {
			return 0, false
		}
		return g.TargetGroupRank - 1, true
	}

	if g.TargetRank <= 0 {
		return 0, false
	}

	return g.TargetRank, true
}

func (g *GroupGoal) IsMetBy(rank int) bool {
	if rank <= 0 {
		return false
	}

	target, ok := g.EffectiveTargetRank()
	if !ok {
		return false
	}

	return rank <= target
}

func (g *GroupGoal) Describe() string {
	if g.Type == GroupGoalTypeGroup {
		return "overtake " + g.TargetGroupName
	}
	return "break into the top " + formatInt(g.TargetRank)
}

type GetGroupGoalsResponse struct {
	Goals []GroupGoal `json:"goals"`
}

type CreateGroupGoalRequest struct {
	Type            GroupGoalType `json:"type"`
	TargetRank      int           `json:"targetRank"`
	TargetGroupName string        `json:"targetGroupName"`

	Sequence int `json:"sequence"`
}

type CreateGroupGoalResponse struct {
	Goal GroupGoal `json:"goal"`
}

type UpdateGroupGoalTargetRequest struct {
	TargetGroupRank        int    `json:"targetGroupRank"`
	TargetHolderName       string `json:"targetHolderName"`
	TargetHolderTotalLevel int    `json:"targetHolderTotalLevel"`
}

type UpdateGroupGoalResponse struct {
	Goal GroupGoal `json:"goal"`
}

type AnnounceGroupGoalResponse struct {
	Goal GroupGoal `json:"goal"`
}

type CancelGroupGoalResponse struct {
	Goal GroupGoal `json:"goal"`
}

type ReorderGroupGoalRequest struct {
	Sequence int `json:"sequence"`
}

type ReorderGroupGoalResponse struct {
	Goal GroupGoal `json:"goal"`
}

type RetargetGroupGoalRequest struct {
	TargetRank      int    `json:"targetRank"`
	TargetGroupName string `json:"targetGroupName"`
}

type RetargetGroupGoalResponse struct {
	Goal GroupGoal `json:"goal"`
}
