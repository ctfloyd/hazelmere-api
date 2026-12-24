package group_snapshot

import (
	"strings"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

const UnrankedRank = api.UnrankedGroupRank

type GroupSnapshotStatus string

const (
	GroupSnapshotStatusActive  GroupSnapshotStatus = "ACTIVE"
	GroupSnapshotStatusDeleted GroupSnapshotStatus = "DELETED"
)

func GroupSnapshotStatusFromValue(value string) GroupSnapshotStatus {
	if value == string(GroupSnapshotStatusDeleted) {
		return GroupSnapshotStatusDeleted
	}

	return GroupSnapshotStatusActive
}

type GroupHiscoreSnapshot struct {
	Id              string
	GroupId         string
	Timestamp       time.Time
	Rank            int
	TotalLevel      int
	TotalExperience int64
	Prestiged       bool
	Members         []GroupMemberSnapshot
	Skills          []GroupSkillSnapshot
	Neighbours      []GroupNeighbour
	Status          GroupSnapshotStatus
}

func (s GroupHiscoreSnapshot) IsDeleted() bool {
	return s.Status == GroupSnapshotStatusDeleted
}

type GroupNeighbour struct {
	Rank            int
	Name            string
	TotalLevel      int
	TotalExperience int64
}

type GroupMemberSnapshot struct {
	RunescapeName string
	Level         int
	Experience    int64
}

type GroupSkillSnapshot struct {
	ActivityType string
	Name         string
	Level        int
	Experience   int64
}

func (s GroupHiscoreSnapshot) IsRanked() bool {
	return s.Rank > 0
}

func (s GroupHiscoreSnapshot) GetMember(runescapeName string) (GroupMemberSnapshot, bool) {
	for _, member := range s.Members {
		if strings.EqualFold(strings.TrimSpace(member.RunescapeName), strings.TrimSpace(runescapeName)) {
			return member, true
		}
	}
	return GroupMemberSnapshot{}, false
}

func (s GroupHiscoreSnapshot) ToAPI() api.GroupHiscoreSnapshot {
	members := make([]api.GroupMemberSnapshot, len(s.Members))
	for i := range s.Members {
		members[i] = api.GroupMemberSnapshot{
			RunescapeName: s.Members[i].RunescapeName,
			Level:         s.Members[i].Level,
			Experience:    s.Members[i].Experience,
		}
	}

	skills := make([]api.GroupSkillSnapshot, len(s.Skills))
	for i := range s.Skills {
		skills[i] = api.GroupSkillSnapshot{
			ActivityType: api.ActivityTypeFromValue(s.Skills[i].ActivityType),
			Name:         s.Skills[i].Name,
			Level:        s.Skills[i].Level,
			Experience:   s.Skills[i].Experience,
		}
	}

	neighbours := make([]api.GroupNeighbour, len(s.Neighbours))
	for i := range s.Neighbours {
		neighbours[i] = api.GroupNeighbour{
			Rank:            s.Neighbours[i].Rank,
			Name:            s.Neighbours[i].Name,
			TotalLevel:      s.Neighbours[i].TotalLevel,
			TotalExperience: s.Neighbours[i].TotalExperience,
		}
	}

	return api.GroupHiscoreSnapshot{
		Id:              s.Id,
		GroupId:         s.GroupId,
		Timestamp:       s.Timestamp,
		Rank:            s.Rank,
		TotalLevel:      s.TotalLevel,
		TotalExperience: s.TotalExperience,
		Prestiged:       s.Prestiged,
		Members:         members,
		Skills:          skills,
		Neighbours:      neighbours,
		Status:          api.SnapshotStatusFromValue(string(s.Status)),
	}
}

func (GroupHiscoreSnapshot) FromAPI(snapshot api.GroupHiscoreSnapshot) GroupHiscoreSnapshot {
	members := make([]GroupMemberSnapshot, len(snapshot.Members))
	for i := range snapshot.Members {
		members[i] = GroupMemberSnapshot{
			RunescapeName: snapshot.Members[i].RunescapeName,
			Level:         snapshot.Members[i].Level,
			Experience:    snapshot.Members[i].Experience,
		}
	}

	skills := make([]GroupSkillSnapshot, len(snapshot.Skills))
	for i := range snapshot.Skills {
		skills[i] = GroupSkillSnapshot{
			ActivityType: string(snapshot.Skills[i].ActivityType),
			Name:         snapshot.Skills[i].Name,
			Level:        snapshot.Skills[i].Level,
			Experience:   snapshot.Skills[i].Experience,
		}
	}

	neighbours := make([]GroupNeighbour, len(snapshot.Neighbours))
	for i := range snapshot.Neighbours {
		neighbours[i] = GroupNeighbour{
			Rank:            snapshot.Neighbours[i].Rank,
			Name:            snapshot.Neighbours[i].Name,
			TotalLevel:      snapshot.Neighbours[i].TotalLevel,
			TotalExperience: snapshot.Neighbours[i].TotalExperience,
		}
	}

	return GroupHiscoreSnapshot{
		Id:              snapshot.Id,
		GroupId:         snapshot.GroupId,
		Timestamp:       snapshot.Timestamp,
		Rank:            snapshot.Rank,
		TotalLevel:      snapshot.TotalLevel,
		TotalExperience: snapshot.TotalExperience,
		Prestiged:       snapshot.Prestiged,
		Members:         members,
		Skills:          skills,
		Neighbours:      neighbours,
		Status:          GroupSnapshotStatusFromValue(string(snapshot.Status)),
	}
}

func (s GroupHiscoreSnapshot) ToData() GroupHiscoreSnapshotData {
	members := make([]GroupMemberSnapshotData, len(s.Members))
	for i := range s.Members {
		members[i] = GroupMemberSnapshotData{
			RunescapeName: s.Members[i].RunescapeName,
			Level:         s.Members[i].Level,
			Experience:    s.Members[i].Experience,
		}
	}

	skills := make([]GroupSkillSnapshotData, len(s.Skills))
	for i := range s.Skills {
		skills[i] = GroupSkillSnapshotData{
			ActivityType: s.Skills[i].ActivityType,
			Name:         s.Skills[i].Name,
			Level:        s.Skills[i].Level,
			Experience:   s.Skills[i].Experience,
		}
	}

	neighbours := make([]GroupNeighbourData, len(s.Neighbours))
	for i := range s.Neighbours {
		neighbours[i] = GroupNeighbourData{
			Rank:            s.Neighbours[i].Rank,
			Name:            s.Neighbours[i].Name,
			TotalLevel:      s.Neighbours[i].TotalLevel,
			TotalExperience: s.Neighbours[i].TotalExperience,
		}
	}

	return GroupHiscoreSnapshotData{
		Id:              s.Id,
		GroupId:         s.GroupId,
		Timestamp:       s.Timestamp,
		Rank:            s.Rank,
		TotalLevel:      s.TotalLevel,
		TotalExperience: s.TotalExperience,
		Prestiged:       s.Prestiged,
		Members:         members,
		Skills:          skills,
		Neighbours:      neighbours,
		Status:          string(s.Status),
	}
}

func (GroupHiscoreSnapshot) FromData(data GroupHiscoreSnapshotData) GroupHiscoreSnapshot {
	members := make([]GroupMemberSnapshot, len(data.Members))
	for i := range data.Members {
		members[i] = GroupMemberSnapshot{
			RunescapeName: data.Members[i].RunescapeName,
			Level:         data.Members[i].Level,
			Experience:    data.Members[i].Experience,
		}
	}

	skills := make([]GroupSkillSnapshot, len(data.Skills))
	for i := range data.Skills {
		skills[i] = GroupSkillSnapshot{
			ActivityType: data.Skills[i].ActivityType,
			Name:         data.Skills[i].Name,
			Level:        data.Skills[i].Level,
			Experience:   data.Skills[i].Experience,
		}
	}

	neighbours := make([]GroupNeighbour, len(data.Neighbours))
	for i := range data.Neighbours {
		neighbours[i] = GroupNeighbour{
			Rank:            data.Neighbours[i].Rank,
			Name:            data.Neighbours[i].Name,
			TotalLevel:      data.Neighbours[i].TotalLevel,
			TotalExperience: data.Neighbours[i].TotalExperience,
		}
	}

	return GroupHiscoreSnapshot{
		Id:              data.Id,
		GroupId:         data.GroupId,
		Timestamp:       data.Timestamp,
		Rank:            data.Rank,
		TotalLevel:      data.TotalLevel,
		TotalExperience: data.TotalExperience,
		Prestiged:       data.Prestiged,
		Members:         members,
		Skills:          skills,
		Neighbours:      neighbours,
		Status:          GroupSnapshotStatusFromValue(data.Status),
	}
}

func (GroupHiscoreSnapshot) ManyFromData(data []GroupHiscoreSnapshotData) []GroupHiscoreSnapshot {
	snapshots := make([]GroupHiscoreSnapshot, len(data))
	for i := range data {
		snapshots[i] = GroupHiscoreSnapshot{}.FromData(data[i])
	}
	return snapshots
}

func (GroupHiscoreSnapshot) ManyToAPI(snapshots []GroupHiscoreSnapshot) []api.GroupHiscoreSnapshot {
	apiSnapshots := make([]api.GroupHiscoreSnapshot, len(snapshots))
	for i := range snapshots {
		apiSnapshots[i] = snapshots[i].ToAPI()
	}
	return apiSnapshots
}
