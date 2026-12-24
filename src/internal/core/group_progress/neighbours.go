package group_progress

import (
	"sort"
	"strings"

	"github.com/ctfloyd/hazelmere-api/src/internal/core/group_snapshot"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

func attachNeighbourMovement(progress *api.GroupProgress, baseline group_snapshot.GroupHiscoreSnapshot, current group_snapshot.GroupHiscoreSnapshot, hasBaseline bool) {
	progress.RivalAhead = rivalAhead(current)

	if hasBaseline && len(baseline.Neighbours) > 0 && len(current.Neighbours) > 0 {
		progress.PassedGroups = passedGroupsFromDiff(baseline, current)
		progress.HeadlinePassed = headlinePassed(baseline, progress.PassedGroups)
	} else {
		progress.PassedGroups = passedGroupsFromFallback(current, progress.PositionsGained)
	}
}

func rivalAhead(current group_snapshot.GroupHiscoreSnapshot) *api.GroupNeighbour {
	if !current.IsRanked() {
		return nil
	}

	for _, neighbour := range current.Neighbours {
		if neighbour.Rank == current.Rank-1 {
			return &api.GroupNeighbour{
				Rank:            neighbour.Rank,
				Name:            neighbour.Name,
				TotalLevel:      neighbour.TotalLevel,
				TotalExperience: neighbour.TotalExperience,
			}
		}
	}

	return nil
}

func passedGroupsFromDiff(baseline group_snapshot.GroupHiscoreSnapshot, current group_snapshot.GroupHiscoreSnapshot) []api.PassedGroup {
	var passed []api.PassedGroup

	for _, currentNeighbour := range current.Neighbours {
		if currentNeighbour.Rank <= current.Rank {
			continue
		}

		baselineNeighbour, ok := findNeighbourByName(baseline.Neighbours, currentNeighbour.Name)
		if !ok || baselineNeighbour.Rank >= baseline.Rank {
			continue
		}

		passed = append(passed, api.PassedGroup{
			Name:         currentNeighbour.Name,
			PreviousRank: baselineNeighbour.Rank,
			CurrentRank:  currentNeighbour.Rank,
		})
	}

	sortPassedGroups(passed)

	return passed
}

func passedGroupsFromFallback(current group_snapshot.GroupHiscoreSnapshot, positionsGained int) []api.PassedGroup {
	if !current.IsRanked() || positionsGained <= 0 || len(current.Neighbours) == 0 {
		return nil
	}

	var passed []api.PassedGroup
	for _, neighbour := range current.Neighbours {
		if neighbour.Rank > current.Rank && neighbour.Rank <= current.Rank+positionsGained {
			passed = append(passed, api.PassedGroup{
				Name:        neighbour.Name,
				CurrentRank: neighbour.Rank,
			})
		}
	}

	sortPassedGroups(passed)

	return passed
}

func headlinePassed(baseline group_snapshot.GroupHiscoreSnapshot, passed []api.PassedGroup) string {
	previousRival, ok := findNeighbourByRank(baseline.Neighbours, baseline.Rank-1)
	if !ok {
		return ""
	}

	for _, group := range passed {
		if normaliseGroupName(group.Name) == normaliseGroupName(previousRival.Name) {
			return group.Name
		}
	}

	return ""
}

func findNeighbourByName(neighbours []group_snapshot.GroupNeighbour, name string) (group_snapshot.GroupNeighbour, bool) {
	for _, neighbour := range neighbours {
		if normaliseGroupName(neighbour.Name) == normaliseGroupName(name) {
			return neighbour, true
		}
	}
	return group_snapshot.GroupNeighbour{}, false
}

func findNeighbourByRank(neighbours []group_snapshot.GroupNeighbour, rank int) (group_snapshot.GroupNeighbour, bool) {
	for _, neighbour := range neighbours {
		if neighbour.Rank == rank {
			return neighbour, true
		}
	}
	return group_snapshot.GroupNeighbour{}, false
}

func sortPassedGroups(passed []api.PassedGroup) {
	sort.SliceStable(passed, func(i, j int) bool {
		return passed[i].CurrentRank < passed[j].CurrentRank
	})
}

func normaliseGroupName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
