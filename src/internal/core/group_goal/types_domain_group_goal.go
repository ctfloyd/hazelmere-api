package group_goal

import (
	"time"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

type GoalType string

const (
	GoalTypePosition GoalType = "POSITION"
	GoalTypeGroup    GoalType = "GROUP"
)

func GoalTypeFromValue(value string) GoalType {
	if value == string(GoalTypeGroup) {
		return GoalTypeGroup
	}

	return GoalTypePosition
}

type GoalStatus string

const (
	GoalStatusPending   GoalStatus = "PENDING"
	GoalStatusActive    GoalStatus = "ACTIVE"
	GoalStatusAchieved  GoalStatus = "ACHIEVED"
	GoalStatusCancelled GoalStatus = "CANCELLED"
)

func GoalStatusFromValue(value string) GoalStatus {
	switch value {
	case string(GoalStatusActive):
		return GoalStatusActive
	case string(GoalStatusAchieved):
		return GoalStatusAchieved
	case string(GoalStatusCancelled):
		return GoalStatusCancelled
	default:
		return GoalStatusPending
	}
}

type GroupGoal struct {
	Id                        string
	GroupId                   string
	Type                      GoalType
	TargetRank                int
	TargetGroupName           string
	TargetGroupRank           int
	TargetGroupRankObservedAt time.Time
	TargetHolderName          string
	TargetHolderTotalLevel    int
	Status                    GoalStatus
	Sequence                  int
	CreatedAt                 time.Time
	StartRank                 int
	StartSnapshotId           string
	StartedAt                 time.Time
	AchievedRank              int
	AchievedSnapshotId        string
	AchievedAt                time.Time
	AnnouncedAt               time.Time
}

func (g GroupGoal) IsActive() bool {
	return g.Status == GoalStatusActive
}

func (g GroupGoal) IsAchieved() bool {
	return g.Status == GoalStatusAchieved
}

func (g GroupGoal) IsFinished() bool {
	return g.Status == GoalStatusAchieved || g.Status == GoalStatusCancelled
}

func (g GroupGoal) NeedsAnnouncement() bool {
	return g.IsAchieved() && g.AnnouncedAt.IsZero()
}

func (g GroupGoal) EffectiveTargetRank() (int, bool) {
	if g.Type == GoalTypeGroup {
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

func (g GroupGoal) IsMetBy(rank int) bool {
	if rank <= 0 {
		return false
	}

	target, ok := g.EffectiveTargetRank()
	if !ok {
		return false
	}

	return rank <= target
}

func (g GroupGoal) PositionsRemaining(rank int) int {
	target, ok := g.EffectiveTargetRank()
	if !ok || rank <= 0 {
		return 0
	}

	remaining := rank - target
	if remaining < 0 {
		return 0
	}

	return remaining
}

func (g GroupGoal) ToAPI() api.GroupGoal {
	return api.GroupGoal{
		Id:                        g.Id,
		GroupId:                   g.GroupId,
		Type:                      api.GroupGoalTypeFromValue(string(g.Type)),
		TargetRank:                g.TargetRank,
		TargetGroupName:           g.TargetGroupName,
		TargetGroupRank:           g.TargetGroupRank,
		TargetGroupRankObservedAt: g.TargetGroupRankObservedAt,
		TargetHolderName:          g.TargetHolderName,
		TargetHolderTotalLevel:    g.TargetHolderTotalLevel,
		Status:                    api.GroupGoalStatusFromValue(string(g.Status)),
		Sequence:                  g.Sequence,
		CreatedAt:                 g.CreatedAt,
		StartRank:                 g.StartRank,
		StartSnapshotId:           g.StartSnapshotId,
		StartedAt:                 g.StartedAt,
		AchievedRank:              g.AchievedRank,
		AchievedSnapshotId:        g.AchievedSnapshotId,
		AchievedAt:                g.AchievedAt,
		AnnouncedAt:               g.AnnouncedAt,
	}
}

func (GroupGoal) FromCreateRequest(groupId string, request api.CreateGroupGoalRequest) GroupGoal {
	return GroupGoal{
		GroupId:         groupId,
		Type:            GoalTypeFromValue(string(request.Type)),
		TargetRank:      request.TargetRank,
		TargetGroupName: request.TargetGroupName,
		Sequence:        request.Sequence,
	}
}

func (g GroupGoal) ToData() GroupGoalData {
	return GroupGoalData{
		Id:                        g.Id,
		GroupId:                   g.GroupId,
		Type:                      string(g.Type),
		TargetRank:                g.TargetRank,
		TargetGroupName:           g.TargetGroupName,
		TargetGroupRank:           g.TargetGroupRank,
		TargetGroupRankObservedAt: g.TargetGroupRankObservedAt,
		TargetHolderName:          g.TargetHolderName,
		TargetHolderTotalLevel:    g.TargetHolderTotalLevel,
		Status:                    string(g.Status),
		Sequence:                  g.Sequence,
		CreatedAt:                 g.CreatedAt,
		StartRank:                 g.StartRank,
		StartSnapshotId:           g.StartSnapshotId,
		StartedAt:                 g.StartedAt,
		AchievedRank:              g.AchievedRank,
		AchievedSnapshotId:        g.AchievedSnapshotId,
		AchievedAt:                g.AchievedAt,
		AnnouncedAt:               g.AnnouncedAt,
	}
}

func (GroupGoal) FromData(data GroupGoalData) GroupGoal {
	return GroupGoal{
		Id:                        data.Id,
		GroupId:                   data.GroupId,
		Type:                      GoalTypeFromValue(data.Type),
		TargetRank:                data.TargetRank,
		TargetGroupName:           data.TargetGroupName,
		TargetGroupRank:           data.TargetGroupRank,
		TargetGroupRankObservedAt: data.TargetGroupRankObservedAt,
		TargetHolderName:          data.TargetHolderName,
		TargetHolderTotalLevel:    data.TargetHolderTotalLevel,
		Status:                    GoalStatusFromValue(data.Status),
		Sequence:                  data.Sequence,
		CreatedAt:                 data.CreatedAt,
		StartRank:                 data.StartRank,
		StartSnapshotId:           data.StartSnapshotId,
		StartedAt:                 data.StartedAt,
		AchievedRank:              data.AchievedRank,
		AchievedSnapshotId:        data.AchievedSnapshotId,
		AchievedAt:                data.AchievedAt,
		AnnouncedAt:               data.AnnouncedAt,
	}
}

func (GroupGoal) ManyFromData(data []GroupGoalData) []GroupGoal {
	goals := make([]GroupGoal, len(data))
	for i := range data {
		goals[i] = GroupGoal{}.FromData(data[i])
	}
	return goals
}

func (GroupGoal) ManyToAPI(goals []GroupGoal) []api.GroupGoal {
	apiGoals := make([]api.GroupGoal, len(goals))
	for i := range goals {
		apiGoals[i] = goals[i].ToAPI()
	}
	return apiGoals
}
