package group

import (
	"strings"

	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

type TrackingStatus string

const (
	TrackingStatusEnabled  TrackingStatus = "ENABLED"
	TrackingStatusDisabled TrackingStatus = "DISABLED"
)

func TrackingStatusFromValue(value string) TrackingStatus {
	if value == string(TrackingStatusDisabled) {
		return TrackingStatusDisabled
	}

	return TrackingStatusEnabled
}

type GameMode string

const (
	GameModeGroupIronman         GameMode = "GROUP_IRONMAN"
	GameModeHardcoreGroupIronman GameMode = "HARDCORE_GROUP_IRONMAN"
)

func GameModeFromValue(value string) GameMode {
	if value == string(GameModeHardcoreGroupIronman) {
		return GameModeHardcoreGroupIronman
	}

	return GameModeGroupIronman
}

type Group struct {
	Id               string
	Name             string
	Size             int
	GameMode         GameMode
	Theme            string
	DiscordChannelId string
	TrackingStatus   TrackingStatus
}

func (g Group) IsTrackingEnabled() bool {
	return g.TrackingStatus == TrackingStatusEnabled
}

func (g Group) IsHardcore() bool {
	return g.GameMode == GameModeHardcoreGroupIronman
}

func (g Group) NameMatches(name string) bool {
	return strings.EqualFold(strings.TrimSpace(g.Name), strings.TrimSpace(name))
}

func (g Group) ToAPI() api.Group {
	return api.Group{
		Id:               g.Id,
		Name:             g.Name,
		Size:             g.Size,
		GameMode:         api.GroupGameModeFromValue(string(g.GameMode)),
		Theme:            g.Theme,
		DiscordChannelId: g.DiscordChannelId,
		TrackingStatus:   api.TrackingStatusFromValue(string(g.TrackingStatus)),
	}
}

func (Group) FromAPI(group api.Group) Group {
	return Group{
		Id:               group.Id,
		Name:             group.Name,
		Size:             group.Size,
		GameMode:         GameModeFromValue(string(group.GameMode)),
		Theme:            group.Theme,
		DiscordChannelId: group.DiscordChannelId,
		TrackingStatus:   TrackingStatusFromValue(string(group.TrackingStatus)),
	}
}

func (Group) FromCreateRequest(request api.CreateGroupRequest) Group {
	return Group{
		Name:             request.Name,
		Size:             request.Size,
		GameMode:         GameModeFromValue(string(request.GameMode)),
		Theme:            request.Theme,
		DiscordChannelId: request.DiscordChannelId,
		TrackingStatus:   TrackingStatusFromValue(string(request.TrackingStatus)),
	}
}

func (Group) FromUpdateRequest(request api.UpdateGroupRequest) Group {
	return Group{
		Id:               request.Id,
		Name:             request.Name,
		Size:             request.Size,
		GameMode:         GameMode(request.GameMode),
		Theme:            request.Theme,
		DiscordChannelId: request.DiscordChannelId,
		TrackingStatus:   TrackingStatus(request.TrackingStatus),
	}
}

func (g Group) ToData() GroupData {
	return GroupData{
		Id:               g.Id,
		Name:             g.Name,
		Size:             g.Size,
		GameMode:         string(g.GameMode),
		Theme:            g.Theme,
		DiscordChannelId: g.DiscordChannelId,
		TrackingStatus:   string(g.TrackingStatus),
	}
}

func (Group) FromData(groupData GroupData) Group {
	return Group{
		Id:               groupData.Id,
		Name:             groupData.Name,
		Size:             groupData.Size,
		GameMode:         GameModeFromValue(groupData.GameMode),
		Theme:            groupData.Theme,
		DiscordChannelId: groupData.DiscordChannelId,
		TrackingStatus:   TrackingStatusFromValue(groupData.TrackingStatus),
	}
}

func (Group) ManyToAPI(groups []Group) []api.Group {
	apiGroups := make([]api.Group, len(groups))
	for i := range groups {
		apiGroups[i] = groups[i].ToAPI()
	}
	return apiGroups
}

func (Group) ManyFromData(groupData []GroupData) []Group {
	groups := make([]Group, len(groupData))
	for i := range groupData {
		groups[i] = Group{}.FromData(groupData[i])
	}
	return groups
}
