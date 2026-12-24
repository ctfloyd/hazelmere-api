package api

import "time"

type AggregationWindow string

const (
	AggregationWindowDaily   AggregationWindow = "daily"
	AggregationWindowWeekly  AggregationWindow = "weekly"
	AggregationWindowMonthly AggregationWindow = "monthly"
)

type SnapshotStatus string

const (
	SnapshotStatusActive  SnapshotStatus = "ACTIVE"
	SnapshotStatusDeleted SnapshotStatus = "DELETED"
)

func SnapshotStatusFromValue(value string) SnapshotStatus {
	if value == string(SnapshotStatusDeleted) {
		return SnapshotStatusDeleted
	}

	return SnapshotStatusActive
}

type HiscoreSnapshot struct {
	Id         string             `json:"id"`
	UserId     string             `json:"userId"`
	Timestamp  time.Time          `json:"timestamp"`
	Skills     []SkillSnapshot    `json:"skills"`
	Bosses     []BossSnapshot     `json:"bosses"`
	Activities []ActivitySnapshot `json:"activities"`
	Source     string             `json:"source,omitempty"`
	Status     SnapshotStatus     `json:"status,omitempty"`
}

type SkillSnapshot struct {
	ActivityType ActivityType `json:"activityType"`
	Name         string       `json:"name"`
	Level        int          `json:"level"`
	Experience   int          `json:"experience"`
	Rank         int          `json:"rank"`
}

type BossSnapshot struct {
	ActivityType ActivityType `json:"activityType"`
	Name         string       `json:"name"`
	KillCount    int          `json:"killCount"`
	Rank         int          `json:"rank"`
}

type ActivitySnapshot struct {
	ActivityType ActivityType `json:"activityType"`
	Name         string       `json:"name"`
	Score        int          `json:"score"`
	Rank         int          `json:"rank"`
}

type CreateSnapshotRequest struct {
	Snapshot HiscoreSnapshot `json:"snapshot"`
}

type CreateSnapshotResponse struct {
	Snapshot HiscoreSnapshot `json:"snapshot"`
}

type GetSnapshotNearestTimestampResponse struct {
	Snapshot HiscoreSnapshot `json:"snapshot"`
}
type GetAllSnapshotsForUser struct {
	Snapshots []HiscoreSnapshot `json:"snapshots"`
}

type GetSnapshotIntervalRequest struct {
	UserId            string            `json:"userId"`
	StartTime         time.Time         `json:"startTime"`
	EndTime           time.Time         `json:"endTime"`
	AggregationWindow AggregationWindow `json:"aggregationWindow"`
}

type GetSnapshotIntervalResponse struct {
	Snapshots          []HiscoreSnapshot `json:"snapshots"`
	TotalSnapshots     int               `json:"totalSnapshots"`
	SnapshotsWithGains int               `json:"snapshotsWithGains"`
}

type DeleteSnapshotResponse struct {
	Snapshot HiscoreSnapshot `json:"snapshot"`
}

type UpdateSnapshotSkillRequest struct {
	Level      *int `json:"level,omitempty"`
	Experience *int `json:"experience,omitempty"`
	Rank       *int `json:"rank,omitempty"`
}

type UpdateSnapshotSkillResponse struct {
	Snapshot HiscoreSnapshot `json:"snapshot"`
}
