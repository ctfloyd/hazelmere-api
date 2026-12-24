package group_snapshot

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/group"
	"github.com/ctfloyd/hazelmere-api/src/internal/database"
	"github.com/ctfloyd/hazelmere-api/src/internal/foundation/monitor"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/google/uuid"
)

var ErrGroupSnapshotGeneric = errors.New("an error occurred while performing the group snapshot operation")
var ErrGroupSnapshotNotFound = errors.New("group snapshot not found")
var ErrGroupSnapshotValidation = errors.New("group snapshot is invalid")
var ErrGroupNotFound = errors.New("group not found")

type GroupSnapshotService interface {
	GetSnapshotById(ctx context.Context, id string) (GroupHiscoreSnapshot, error)
	GetLatestSnapshotForGroup(ctx context.Context, groupId string) (GroupHiscoreSnapshot, error)
	GetSnapshotForGroupNearestTimestamp(ctx context.Context, groupId string, timestamp time.Time) (GroupHiscoreSnapshot, error)
	GetSnapshotsInRange(ctx context.Context, groupId string, startTime time.Time, endTime time.Time) ([]GroupHiscoreSnapshot, error)
	GetRankHistory(ctx context.Context, groupId string, startTime time.Time, endTime time.Time) ([]api.GroupRankPoint, error)
	CreateSnapshot(ctx context.Context, snapshot GroupHiscoreSnapshot) (GroupHiscoreSnapshot, error)
	DeleteSnapshot(ctx context.Context, id string) (GroupHiscoreSnapshot, error)
	UpdateSkill(ctx context.Context, id string, activityType string, level *int, experience *int64) (GroupHiscoreSnapshot, error)
}

type groupSnapshotService struct {
	monitor         *monitor.Monitor
	repository      GroupSnapshotRepository
	groupRepository group.GroupRepository
	validator       GroupSnapshotValidator
}

func NewGroupSnapshotService(
	mon *monitor.Monitor,
	repository GroupSnapshotRepository,
	groupRepository group.GroupRepository,
	validator GroupSnapshotValidator,
) GroupSnapshotService {
	return &groupSnapshotService{
		monitor:         mon,
		repository:      repository,
		groupRepository: groupRepository,
		validator:       validator,
	}
}

func (s *groupSnapshotService) GetSnapshotById(ctx context.Context, id string) (GroupHiscoreSnapshot, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupSnapshotService.GetSnapshotById")
	defer span.End()

	data, err := s.repository.GetSnapshotById(ctx, id)
	if err != nil {
		return GroupHiscoreSnapshot{}, s.wrap(err)
	}

	return GroupHiscoreSnapshot{}.FromData(data), nil
}

func (s *groupSnapshotService) GetLatestSnapshotForGroup(ctx context.Context, groupId string) (GroupHiscoreSnapshot, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupSnapshotService.GetLatestSnapshotForGroup")
	defer span.End()

	data, err := s.repository.GetLatestSnapshotForGroup(ctx, groupId)
	if err != nil {
		return GroupHiscoreSnapshot{}, s.wrap(err)
	}

	return GroupHiscoreSnapshot{}.FromData(data), nil
}

func (s *groupSnapshotService) GetSnapshotForGroupNearestTimestamp(ctx context.Context, groupId string, timestamp time.Time) (GroupHiscoreSnapshot, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupSnapshotService.GetSnapshotForGroupNearestTimestamp")
	defer span.End()

	data, err := s.repository.GetSnapshotForGroupNearestTimestamp(ctx, groupId, timestamp)
	if err != nil {
		return GroupHiscoreSnapshot{}, s.wrap(err)
	}

	return GroupHiscoreSnapshot{}.FromData(data), nil
}

func (s *groupSnapshotService) GetSnapshotsInRange(ctx context.Context, groupId string, startTime time.Time, endTime time.Time) ([]GroupHiscoreSnapshot, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupSnapshotService.GetSnapshotsInRange")
	defer span.End()

	data, err := s.repository.GetSnapshotsInRange(ctx, groupId, startTime, endTime)
	if err != nil {
		return nil, s.wrap(err)
	}

	return GroupHiscoreSnapshot{}.ManyFromData(data), nil
}

func (s *groupSnapshotService) GetRankHistory(ctx context.Context, groupId string, startTime time.Time, endTime time.Time) ([]api.GroupRankPoint, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupSnapshotService.GetRankHistory")
	defer span.End()

	snapshots, err := s.GetSnapshotsInRange(ctx, groupId, startTime, endTime)
	if err != nil {
		return nil, err
	}

	points := make([]api.GroupRankPoint, 0, len(snapshots))
	for _, snapshot := range snapshots {
		if !snapshot.IsRanked() {
			continue
		}

		points = append(points, api.GroupRankPoint{
			Timestamp:       snapshot.Timestamp,
			Rank:            snapshot.Rank,
			TotalLevel:      snapshot.TotalLevel,
			TotalExperience: snapshot.TotalExperience,
		})
	}

	return points, nil
}

func (s *groupSnapshotService) CreateSnapshot(ctx context.Context, snapshot GroupHiscoreSnapshot) (GroupHiscoreSnapshot, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupSnapshotService.CreateSnapshot")
	defer span.End()

	if err := s.validator.ValidateSnapshot(snapshot); err != nil {
		return GroupHiscoreSnapshot{}, errors.Join(ErrGroupSnapshotValidation, err)
	}

	if _, err := s.groupRepository.GetGroupById(ctx, snapshot.GroupId); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return GroupHiscoreSnapshot{}, ErrGroupNotFound
		}
		return GroupHiscoreSnapshot{}, errors.Join(ErrGroupSnapshotGeneric, err)
	}

	snapshot.Id = uuid.New().String()
	if snapshot.Timestamp.IsZero() {
		snapshot.Timestamp = time.Now()
	}

	data, err := s.repository.InsertSnapshot(ctx, snapshot.ToData())
	if err != nil {
		return GroupHiscoreSnapshot{}, errors.Join(ErrGroupSnapshotGeneric, err)
	}

	return GroupHiscoreSnapshot{}.FromData(data), nil
}

func (s *groupSnapshotService) DeleteSnapshot(ctx context.Context, id string) (GroupHiscoreSnapshot, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupSnapshotService.DeleteSnapshot")
	defer span.End()

	data, err := s.repository.GetSnapshotById(ctx, id)
	if err != nil {
		return GroupHiscoreSnapshot{}, s.wrap(err)
	}

	existing := GroupHiscoreSnapshot{}.FromData(data)
	existing.Status = GroupSnapshotStatusDeleted

	updated, err := s.repository.UpdateSnapshot(ctx, existing.ToData())
	if err != nil {
		return GroupHiscoreSnapshot{}, errors.Join(ErrGroupSnapshotGeneric, err)
	}

	return GroupHiscoreSnapshot{}.FromData(updated), nil
}

func (s *groupSnapshotService) UpdateSkill(ctx context.Context, id string, activityType string, level *int, experience *int64) (GroupHiscoreSnapshot, error) {
	ctx, span := s.monitor.StartSpan(ctx, "groupSnapshotService.UpdateSkill")
	defer span.End()

	data, err := s.repository.GetSnapshotById(ctx, id)
	if err != nil {
		return GroupHiscoreSnapshot{}, s.wrap(err)
	}

	existing := GroupHiscoreSnapshot{}.FromData(data)

	found := false
	for i := range existing.Skills {
		if existing.Skills[i].ActivityType != activityType {
			continue
		}
		found = true
		if level != nil {
			existing.Skills[i].Level = *level
		}
		if experience != nil {
			existing.Skills[i].Experience = *experience
		}
	}

	if !found {
		return GroupHiscoreSnapshot{}, errors.Join(ErrGroupSnapshotValidation, fmt.Errorf("%q is not a skill on this snapshot", activityType))
	}

	updated, err := s.repository.UpdateSnapshot(ctx, existing.ToData())
	if err != nil {
		return GroupHiscoreSnapshot{}, errors.Join(ErrGroupSnapshotGeneric, err)
	}

	return GroupHiscoreSnapshot{}.FromData(updated), nil
}

func (s *groupSnapshotService) wrap(err error) error {
	if errors.Is(err, database.ErrNotFound) {
		return ErrGroupSnapshotNotFound
	}
	return errors.Join(ErrGroupSnapshotGeneric, err)
}
