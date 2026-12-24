package api

import (
	"strings"
	"time"
)

const UnrankedGroupRank = -1

type GroupHiscoreSnapshot struct {
	Id        string    `json:"id"`
	GroupId   string    `json:"groupId"`
	Timestamp time.Time `json:"timestamp"`

	Rank int `json:"rank"`

	TotalLevel      int                   `json:"totalLevel"`
	TotalExperience int64                 `json:"totalExperience"`
	Prestiged       bool                  `json:"prestiged"`
	Members         []GroupMemberSnapshot `json:"members"`
	Skills          []GroupSkillSnapshot  `json:"skills"`

	Neighbours []GroupNeighbour `json:"neighbours,omitempty"`

	Status SnapshotStatus `json:"status,omitempty"`
}

type GroupNeighbour struct {
	Rank            int    `json:"rank"`
	Name            string `json:"name"`
	TotalLevel      int    `json:"totalLevel"`
	TotalExperience int64  `json:"totalExperience"`
}

type GroupMemberSnapshot struct {
	RunescapeName string `json:"runescapeName"`
	Level         int    `json:"level"`
	Experience    int64  `json:"experience"`
}

type GroupSkillSnapshot struct {
	ActivityType ActivityType `json:"activityType"`
	Name         string       `json:"name"`
	Level        int          `json:"level"`
	Experience   int64        `json:"experience"`
}

func (s *GroupHiscoreSnapshot) IsRanked() bool {
	return s.Rank > 0
}

func (s *GroupHiscoreSnapshot) GetMember(runescapeName string) (GroupMemberSnapshot, bool) {
	for _, member := range s.Members {
		if equalFoldTrimmed(member.RunescapeName, runescapeName) {
			return member, true
		}
	}
	return GroupMemberSnapshot{}, false
}

type CreateGroupSnapshotRequest struct {
	Snapshot GroupHiscoreSnapshot `json:"snapshot"`
}

type CreateGroupSnapshotResponse struct {
	Snapshot GroupHiscoreSnapshot `json:"snapshot"`
}

type GetLatestGroupSnapshotResponse struct {
	Snapshot GroupHiscoreSnapshot `json:"snapshot"`
}

type GetGroupSnapshotsResponse struct {
	Snapshots []GroupHiscoreSnapshot `json:"snapshots"`
}

type GroupRankPoint struct {
	Timestamp       time.Time `json:"timestamp"`
	Rank            int       `json:"rank"`
	TotalLevel      int       `json:"totalLevel"`
	TotalExperience int64     `json:"totalExperience"`
}

type GetGroupRankHistoryResponse struct {
	GroupId string           `json:"groupId"`
	Points  []GroupRankPoint `json:"points"`
}

type DeleteGroupSnapshotResponse struct {
	Snapshot GroupHiscoreSnapshot `json:"snapshot"`
}

type UpdateGroupSnapshotSkillRequest struct {
	Level      *int   `json:"level,omitempty"`
	Experience *int64 `json:"experience,omitempty"`
}

type UpdateGroupSnapshotSkillResponse struct {
	Snapshot GroupHiscoreSnapshot `json:"snapshot"`
}

func equalFoldTrimmed(left string, right string) bool {
	return strings.EqualFold(strings.TrimSpace(left), strings.TrimSpace(right))
}
