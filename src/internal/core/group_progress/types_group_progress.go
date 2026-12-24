package group_progress

import (
	"sort"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_snapshot"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

func memberProgressBetween(from group_snapshot.GroupHiscoreSnapshot, to group_snapshot.GroupHiscoreSnapshot) []api.GroupMemberProgress {
	progress := make([]api.GroupMemberProgress, 0, len(to.Members))

	for _, member := range to.Members {
		entry := api.GroupMemberProgress{
			RunescapeName:    member.RunescapeName,
			Level:            member.Level,
			Experience:       member.Experience,
			LevelsGained:     member.Level,
			ExperienceGained: member.Experience,
		}

		if previous, ok := from.GetMember(member.RunescapeName); ok {
			entry.LevelsGained = member.Level - previous.Level
			entry.ExperienceGained = member.Experience - previous.Experience
		}

		progress = append(progress, entry)
	}

	sortMemberProgress(progress)

	return progress
}

func memberTotals(snapshot group_snapshot.GroupHiscoreSnapshot) []api.GroupMemberProgress {
	progress := make([]api.GroupMemberProgress, 0, len(snapshot.Members))

	for _, member := range snapshot.Members {
		progress = append(progress, api.GroupMemberProgress{
			RunescapeName: member.RunescapeName,
			Level:         member.Level,
			Experience:    member.Experience,
		})
	}

	sortMemberProgress(progress)

	return progress
}

func sortMemberProgress(progress []api.GroupMemberProgress) {
	sort.SliceStable(progress, func(i, j int) bool {
		left, right := progress[i], progress[j]
		if left.LevelsGained != right.LevelsGained {
			return left.LevelsGained > right.LevelsGained
		}
		if left.ExperienceGained != right.ExperienceGained {
			return left.ExperienceGained > right.ExperienceGained
		}
		return left.RunescapeName < right.RunescapeName
	})
}

func positionsGained(previousRank int, currentRank int) (int, bool) {
	if previousRank <= 0 || currentRank <= 0 {
		return 0, false
	}

	return previousRank - currentRank, true
}

func totalLevelsGained(progress []api.GroupMemberProgress) int {
	total := 0
	for _, member := range progress {
		total += member.LevelsGained
	}
	return total
}

func totalExperienceGained(progress []api.GroupMemberProgress) int64 {
	var total int64
	for _, member := range progress {
		total += member.ExperienceGained
	}
	return total
}
