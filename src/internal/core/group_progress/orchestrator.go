package group_progress

import (
	"context"
	"errors"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/group"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_goal"
	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_snapshot"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

const maxGoalsPerEvaluation = 5

var ErrGroupNotFound = errors.New("group not found")

type GroupProgressOrchestrator interface {
	RecordSnapshot(ctx context.Context, snapshot group_snapshot.GroupHiscoreSnapshot) (group_snapshot.GroupHiscoreSnapshot, error)

	GetProgress(ctx context.Context, groupId string, window time.Duration) (api.GroupProgress, error)
}

type groupProgressOrchestrator struct {
	monitor         *monitor.Monitor
	groupService    group.GroupService
	snapshotService group_snapshot.GroupSnapshotService
	goalService     group_goal.GroupGoalService
}

func NewGroupProgressOrchestrator(
	mon *monitor.Monitor,
	groupService group.GroupService,
	snapshotService group_snapshot.GroupSnapshotService,
	goalService group_goal.GroupGoalService,
) GroupProgressOrchestrator {
	return &groupProgressOrchestrator{
		monitor:         mon,
		groupService:    groupService,
		snapshotService: snapshotService,
		goalService:     goalService,
	}
}

func (o *groupProgressOrchestrator) RecordSnapshot(ctx context.Context, snapshot group_snapshot.GroupHiscoreSnapshot) (group_snapshot.GroupHiscoreSnapshot, error) {
	ctx, span := o.monitor.StartSpan(ctx, "groupProgressOrchestrator.RecordSnapshot")
	defer span.End()

	created, err := o.snapshotService.CreateSnapshot(ctx, snapshot)
	if err != nil {
		return group_snapshot.GroupHiscoreSnapshot{}, err
	}

	if err := o.evaluateGoals(ctx, created); err != nil {
		o.monitor.Logger().ErrorArgs(ctx, "Failed to evaluate goals for group %s after snapshot %s: %+v", created.GroupId, created.Id, err)
	}

	return created, nil
}

func (o *groupProgressOrchestrator) evaluateGoals(ctx context.Context, snapshot group_snapshot.GroupHiscoreSnapshot) error {
	ctx, span := o.monitor.StartSpan(ctx, "groupProgressOrchestrator.evaluateGoals")
	defer span.End()

	if !snapshot.IsRanked() {
		o.monitor.Logger().DebugArgs(ctx, "Skipping goal evaluation for group %s because the snapshot is unranked", snapshot.GroupId)
		return nil
	}

	for completed := 0; completed < maxGoalsPerEvaluation; completed++ {
		goal, ok, err := o.goalService.GetCurrentGoal(ctx, snapshot.GroupId)
		if err != nil {
			return err
		}
		if !ok {
			return nil
		}

		if goal.Status == group_goal.GoalStatusPending {
			goal, err = o.goalService.Activate(ctx, goal, snapshot.Rank, snapshot.Id, snapshot.Timestamp)
			if err != nil {
				return err
			}
		}

		if !goal.IsMetBy(snapshot.Rank) {
			return nil
		}

		if _, err = o.goalService.MarkAchieved(ctx, goal, snapshot.Rank, snapshot.Id, snapshot.Timestamp); err != nil {
			return err
		}

		o.monitor.Logger().InfoArgs(ctx, "Group %s achieved goal %s at rank %d", snapshot.GroupId, goal.Id, snapshot.Rank)
	}

	o.monitor.Logger().WarnArgs(ctx,
		"Stopped evaluating goals for group %s after completing %d in one snapshot; check the goal queue for targets the group has already passed",
		snapshot.GroupId, maxGoalsPerEvaluation)

	return nil
}

func (o *groupProgressOrchestrator) GetProgress(ctx context.Context, groupId string, window time.Duration) (api.GroupProgress, error) {
	ctx, span := o.monitor.StartSpan(ctx, "groupProgressOrchestrator.GetProgress")
	defer span.End()

	g, err := o.groupService.GetGroupById(ctx, groupId)
	if err != nil {
		if errors.Is(err, group.ErrGroupNotFound) {
			return api.GroupProgress{}, ErrGroupNotFound
		}
		return api.GroupProgress{}, err
	}

	current, err := o.snapshotService.GetLatestSnapshotForGroup(ctx, groupId)
	if err != nil {
		return api.GroupProgress{}, err
	}

	progress := api.GroupProgress{
		Group:      g.ToAPI(),
		Rank:       current.Rank,
		TotalLevel: current.TotalLevel,
		TotalXp:    current.TotalExperience,
		Prestiged:  current.Prestiged,
		AsOf:       current.Timestamp,
	}

	baseline, err := o.snapshotService.GetSnapshotForGroupNearestTimestamp(ctx, groupId, current.Timestamp.Add(-window))
	switch {
	case err != nil && !errors.Is(err, group_snapshot.ErrGroupSnapshotNotFound):
		return api.GroupProgress{}, err
	case err != nil, baseline.Id == current.Id:
		progress.Members = memberTotals(current)
	default:
		progress.HasBaseline = true
		progress.PreviousRank = baseline.Rank
		progress.BaselineAsOf = baseline.Timestamp
		progress.Members = memberProgressBetween(baseline, current)
		progress.LevelsGained = totalLevelsGained(progress.Members)
		progress.ExperienceGained = totalExperienceGained(progress.Members)
		if gained, ok := positionsGained(baseline.Rank, current.Rank); ok {
			progress.PositionsGained = gained
		}
	}

	attachNeighbourMovement(&progress, baseline, current, progress.HasBaseline)

	if err := o.attachGoals(ctx, &progress, current); err != nil {
		return api.GroupProgress{}, err
	}

	return progress, nil
}

func (o *groupProgressOrchestrator) attachGoals(ctx context.Context, progress *api.GroupProgress, current group_snapshot.GroupHiscoreSnapshot) error {
	goals, err := o.goalService.GetGoalsForGroup(ctx, progress.Group.Id)
	if err != nil {
		return err
	}

	for _, goal := range goals {
		if !goal.IsFinished() {
			apiGoal := goal.ToAPI()
			progress.ActiveGoal = &apiGoal
			if current.IsRanked() {
				progress.PositionsToGoal = goal.PositionsRemaining(current.Rank)
			}
			if goal.TargetHolderTotalLevel > current.TotalLevel {
				progress.LevelsToGoal = goal.TargetHolderTotalLevel - current.TotalLevel
			}
			break
		}
	}

	for _, goal := range goals {
		if !goal.NeedsAnnouncement() {
			continue
		}

		achievement, err := o.buildAchievement(ctx, goal, previousAchievement(goals, goal))
		if err != nil {
			return err
		}

		progress.Achievements = append(progress.Achievements, achievement)
	}

	return nil
}

func previousAchievement(goals []group_goal.GroupGoal, goal group_goal.GroupGoal) time.Time {
	var latest time.Time

	for _, candidate := range goals {
		if candidate.Id == goal.Id || !candidate.IsAchieved() {
			continue
		}
		if candidate.Sequence >= goal.Sequence {
			continue
		}
		if candidate.AchievedAt.After(goal.AchievedAt) {
			continue
		}
		if candidate.AchievedAt.After(latest) {
			latest = candidate.AchievedAt
		}
	}

	return latest
}

func resolveChaseStart(goal group_goal.GroupGoal, follows time.Time) (time.Time, time.Time) {
	chaseStartedAt := goal.StartedAt
	if !follows.IsZero() {
		chaseStartedAt = follows
	}

	if chaseStartedAt.After(goal.AchievedAt) {
		return time.Time{}, time.Time{}
	}

	return chaseStartedAt, follows
}

func (o *groupProgressOrchestrator) buildAchievement(ctx context.Context, goal group_goal.GroupGoal, follows time.Time) (api.GroupGoalAchievement, error) {
	chaseStartedAt, followsGoalAchievedAt := resolveChaseStart(goal, follows)
	achievement := api.GroupGoalAchievement{Goal: goal.ToAPI(), FollowsGoalAchievedAt: followsGoalAchievedAt, ChaseStartedAt: chaseStartedAt}

	if gained, ok := positionsGained(goal.StartRank, goal.AchievedRank); ok {
		achievement.PositionsGained = gained
	}

	achieved, err := o.snapshotService.GetSnapshotById(ctx, goal.AchievedSnapshotId)
	if err != nil {
		o.monitor.Logger().WarnArgs(ctx, "Could not load achieving snapshot %s for goal %s: %v", goal.AchievedSnapshotId, goal.Id, err)
		return achievement, nil
	}

	start, err := o.snapshotService.GetSnapshotById(ctx, goal.StartSnapshotId)
	if err != nil {
		o.monitor.Logger().WarnArgs(ctx, "Could not load baseline snapshot %s for goal %s, reporting totals instead: %v", goal.StartSnapshotId, goal.Id, err)
		achievement.Contributions = memberTotals(achieved)
	} else {
		achievement.Contributions = memberProgressBetween(start, achieved)
	}

	next, ok, err := o.goalService.GetNextGoalAfter(ctx, goal)
	if err != nil {
		o.monitor.Logger().WarnArgs(ctx, "Could not load the goal following %s, announcing without a next goal: %v", goal.Id, err)
		return achievement, nil
	}
	if ok {
		apiNext := next.ToAPI()
		achievement.NextGoal = &apiNext
	}

	return achievement, nil
}
