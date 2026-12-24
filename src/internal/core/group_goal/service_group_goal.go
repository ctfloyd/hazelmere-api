package group_goal

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/group"
	"github.com/ctfloyd/hazelmere-api/src/internal/database"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/google/uuid"
)

type TargetObservation struct {
	GroupRank        int
	HolderName       string
	HolderTotalLevel int
}

var ErrGoalGeneric = errors.New("an error occurred while performing the group goal operation")
var ErrGoalNotFound = errors.New("group goal not found")
var ErrGoalValidation = errors.New("group goal is invalid")
var ErrGroupNotFound = errors.New("group not found")

type GroupGoalService interface {
	GetGoalById(ctx context.Context, id string) (GroupGoal, error)
	GetGoalsForGroup(ctx context.Context, groupId string) ([]GroupGoal, error)

	GetCurrentGoal(ctx context.Context, groupId string) (GroupGoal, bool, error)

	GetNextGoalAfter(ctx context.Context, goal GroupGoal) (GroupGoal, bool, error)
	CreateGoal(ctx context.Context, goal GroupGoal) (GroupGoal, error)

	Activate(ctx context.Context, goal GroupGoal, rank int, snapshotId string, at time.Time) (GroupGoal, error)
	MarkAchieved(ctx context.Context, goal GroupGoal, rank int, snapshotId string, at time.Time) (GroupGoal, error)
	MarkAnnounced(ctx context.Context, id string) (GroupGoal, error)
	UpdateTarget(ctx context.Context, id string, target TargetObservation) (GroupGoal, error)

	Cancel(ctx context.Context, id string) (GroupGoal, error)
	Reorder(ctx context.Context, id string, targetSequence int) (GroupGoal, error)
	Retarget(ctx context.Context, id string, targetRank int, targetGroupName string) (GroupGoal, error)
}

type groupGoalService struct {
	monitor         *monitor.Monitor
	repository      GroupGoalRepository
	groupRepository group.GroupRepository
	validator       GroupGoalValidator
}

func NewGroupGoalService(
	mon *monitor.Monitor,
	repository GroupGoalRepository,
	groupRepository group.GroupRepository,
	validator GroupGoalValidator,
) GroupGoalService {
	return &groupGoalService{
		monitor:         mon,
		repository:      repository,
		groupRepository: groupRepository,
		validator:       validator,
	}
}

func (s *groupGoalService) GetGoalById(ctx context.Context, id string) (GroupGoal, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupGoalService.GetGoalById")
	defer span.End()

	data, err := s.repository.GetGoalById(ctx, id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return GroupGoal{}, ErrGoalNotFound
		}
		return GroupGoal{}, errors.Join(ErrGoalGeneric, err)
	}

	return GroupGoal{}.FromData(data), nil
}

func (s *groupGoalService) GetGoalsForGroup(ctx context.Context, groupId string) ([]GroupGoal, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupGoalService.GetGoalsForGroup")
	defer span.End()

	data, err := s.repository.GetGoalsForGroup(ctx, groupId)
	if err != nil {
		return nil, errors.Join(ErrGoalGeneric, err)
	}

	return GroupGoal{}.ManyFromData(data), nil
}

func (s *groupGoalService) GetCurrentGoal(ctx context.Context, groupId string) (GroupGoal, bool, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupGoalService.GetCurrentGoal")
	defer span.End()

	goals, err := s.GetGoalsForGroup(ctx, groupId)
	if err != nil {
		return GroupGoal{}, false, err
	}

	for _, goal := range goals {
		if !goal.IsFinished() {
			return goal, true, nil
		}
	}

	return GroupGoal{}, false, nil
}

func (s *groupGoalService) GetNextGoalAfter(ctx context.Context, goal GroupGoal) (GroupGoal, bool, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupGoalService.GetNextGoalAfter")
	defer span.End()

	goals, err := s.GetGoalsForGroup(ctx, goal.GroupId)
	if err != nil {
		return GroupGoal{}, false, err
	}

	for _, candidate := range goals {
		if candidate.Id == goal.Id || candidate.IsFinished() {
			continue
		}

		return candidate, true, nil
	}

	return GroupGoal{}, false, nil
}

func (s *groupGoalService) CreateGoal(ctx context.Context, goal GroupGoal) (GroupGoal, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupGoalService.CreateGoal")
	defer span.End()

	goal.TargetGroupName = strings.TrimSpace(goal.TargetGroupName)

	if err := s.validator.ValidateGoal(goal); err != nil {
		return GroupGoal{}, errors.Join(ErrGoalValidation, err)
	}

	if _, err := s.groupRepository.GetGroupById(ctx, goal.GroupId); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return GroupGoal{}, ErrGroupNotFound
		}
		return GroupGoal{}, errors.Join(ErrGoalGeneric, err)
	}

	existing, err := s.GetGoalsForGroup(ctx, goal.GroupId)
	if err != nil {
		return GroupGoal{}, err
	}

	if goal.Sequence <= 0 {
		goal.Sequence = 1
		for _, candidate := range existing {
			if candidate.Sequence >= goal.Sequence {
				goal.Sequence = candidate.Sequence + 1
			}
		}
	}

	goal.Id = uuid.New().String()
	goal.Status = GoalStatusPending
	goal.CreatedAt = time.Now()

	data, err := s.repository.InsertGoal(ctx, goal.ToData())
	if err != nil {
		return GroupGoal{}, errors.Join(ErrGoalGeneric, err)
	}

	return GroupGoal{}.FromData(data), nil
}

func (s *groupGoalService) Activate(ctx context.Context, goal GroupGoal, rank int, snapshotId string, at time.Time) (GroupGoal, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupGoalService.Activate")
	defer span.End()

	goal.Status = GoalStatusActive
	goal.StartRank = rank
	goal.StartSnapshotId = snapshotId
	goal.StartedAt = at

	return s.save(ctx, goal)
}

func (s *groupGoalService) MarkAchieved(ctx context.Context, goal GroupGoal, rank int, snapshotId string, at time.Time) (GroupGoal, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupGoalService.MarkAchieved")
	defer span.End()

	goal.Status = GoalStatusAchieved
	goal.AchievedRank = rank
	goal.AchievedSnapshotId = snapshotId
	goal.AchievedAt = at

	return s.save(ctx, goal)
}

func (s *groupGoalService) MarkAnnounced(ctx context.Context, id string) (GroupGoal, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupGoalService.MarkAnnounced")
	defer span.End()

	data, claimed, err := s.repository.MarkAnnounced(ctx, id, time.Now())
	if err != nil {
		return GroupGoal{}, errors.Join(ErrGoalGeneric, err)
	}

	if claimed {
		return GroupGoal{}.FromData(data), nil
	}

	return s.GetGoalById(ctx, id)
}

func (s *groupGoalService) UpdateTarget(ctx context.Context, id string, target TargetObservation) (GroupGoal, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupGoalService.UpdateTarget")
	defer span.End()

	goal, err := s.GetGoalById(ctx, id)
	if err != nil {
		return GroupGoal{}, err
	}

	if target.GroupRank > 0 {
		if goal.Type != GoalTypeGroup {
			return GroupGoal{}, errors.Join(ErrGoalValidation, errors.New("only a group goal has a target group rank"))
		}
		goal.TargetGroupRank = target.GroupRank
	}

	if target.HolderName != "" {
		goal.TargetHolderName = target.HolderName
	}

	if target.HolderTotalLevel > 0 {
		goal.TargetHolderTotalLevel = target.HolderTotalLevel
	}

	goal.TargetGroupRankObservedAt = time.Now()

	return s.save(ctx, goal)
}

func (s *groupGoalService) Cancel(ctx context.Context, id string) (GroupGoal, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupGoalService.Cancel")
	defer span.End()

	goal, err := s.GetGoalById(ctx, id)
	if err != nil {
		return GroupGoal{}, err
	}

	if goal.IsFinished() {
		return GroupGoal{}, errors.Join(ErrGoalValidation, errors.New("cannot cancel a goal that is already achieved or cancelled"))
	}

	goal.Status = GoalStatusCancelled

	return s.save(ctx, goal)
}

func (s *groupGoalService) Reorder(ctx context.Context, id string, targetSequence int) (GroupGoal, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupGoalService.Reorder")
	defer span.End()

	goal, err := s.GetGoalById(ctx, id)
	if err != nil {
		return GroupGoal{}, err
	}

	if goal.IsFinished() {
		return GroupGoal{}, errors.Join(ErrGoalValidation, errors.New("cannot reorder a goal that is already finished"))
	}

	siblings, err := s.GetGoalsForGroup(ctx, goal.GroupId)
	if err != nil {
		return GroupGoal{}, err
	}

	reordered := reorderGoals(siblings, id, targetSequence)

	var result GroupGoal
	found := false
	for i := range reordered {
		saved, err := s.save(ctx, reordered[i])
		if err != nil {
			return GroupGoal{}, err
		}
		if saved.Id == id {
			result = saved
			found = true
		}
	}

	if !found {
		return GroupGoal{}, ErrGoalNotFound
	}

	return result, nil
}

func (s *groupGoalService) Retarget(ctx context.Context, id string, targetRank int, targetGroupName string) (GroupGoal, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupGoalService.Retarget")
	defer span.End()

	goal, err := s.GetGoalById(ctx, id)
	if err != nil {
		return GroupGoal{}, err
	}

	if goal.IsFinished() {
		return GroupGoal{}, errors.Join(ErrGoalValidation, errors.New("cannot retarget a goal that is already finished"))
	}

	targetGroupName = strings.TrimSpace(targetGroupName)

	if targetRank > 0 && targetGroupName != "" {
		return GroupGoal{}, errors.Join(ErrGoalValidation, errors.New("targetRank and targetGroupName are mutually exclusive"))
	}

	if targetRank <= 0 && targetGroupName == "" {
		return GroupGoal{}, errors.Join(ErrGoalValidation, errors.New("retargeting a goal requires either a targetRank or a targetGroupName"))
	}

	updated := goal
	if targetRank > 0 {
		updated.Type = GoalTypePosition
		updated.TargetRank = targetRank
		updated.TargetGroupName = ""
	} else {
		updated.Type = GoalTypeGroup
		updated.TargetGroupName = targetGroupName
		updated.TargetRank = 0
	}

	if err := s.validator.ValidateGoal(updated); err != nil {
		return GroupGoal{}, errors.Join(ErrGoalValidation, err)
	}

	updated.TargetGroupRank = 0
	updated.TargetGroupRankObservedAt = time.Time{}
	updated.TargetHolderName = ""
	updated.TargetHolderTotalLevel = 0

	return s.save(ctx, updated)
}

func reorderGoals(goals []GroupGoal, goalId string, targetSequence int) []GroupGoal {
	index := -1
	for i, goal := range goals {
		if goal.Id == goalId {
			index = i
			break
		}
	}

	if index == -1 {
		return goals
	}

	moved := goals[index]

	remaining := make([]GroupGoal, 0, len(goals)-1)
	remaining = append(remaining, goals[:index]...)
	remaining = append(remaining, goals[index+1:]...)

	insertAt := targetSequence - 1
	if insertAt < 0 {
		insertAt = 0
	}
	if insertAt > len(remaining) {
		insertAt = len(remaining)
	}

	reordered := make([]GroupGoal, 0, len(goals))
	reordered = append(reordered, remaining[:insertAt]...)
	reordered = append(reordered, moved)
	reordered = append(reordered, remaining[insertAt:]...)

	for i := range reordered {
		reordered[i].Sequence = i + 1
	}

	return reordered
}

func (s *groupGoalService) save(ctx context.Context, goal GroupGoal) (GroupGoal, error) {
	data, err := s.repository.UpdateGoal(ctx, goal.ToData())
	if err != nil {
		return GroupGoal{}, errors.Join(ErrGoalGeneric, err)
	}

	return GroupGoal{}.FromData(data), nil
}
