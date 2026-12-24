package api

const MaxGroupNameLength = 12

const (
	MinGroupSize = 2
	MaxGroupSize = 5
)

type GroupGameMode string

const (
	GroupGameModeGroupIronman         GroupGameMode = "GROUP_IRONMAN"
	GroupGameModeHardcoreGroupIronman GroupGameMode = "HARDCORE_GROUP_IRONMAN"
)

func GroupGameModeFromValue(value string) GroupGameMode {
	if value == string(GroupGameModeHardcoreGroupIronman) {
		return GroupGameModeHardcoreGroupIronman
	}

	return GroupGameModeGroupIronman
}

type Group struct {
	Id       string        `json:"id"`
	Name     string        `json:"name"`
	Size     int           `json:"size"`
	GameMode GroupGameMode `json:"gameMode"`

	Theme            string         `json:"theme"`
	DiscordChannelId string         `json:"discordChannelId"`
	TrackingStatus   TrackingStatus `json:"trackingStatus"`
}

func (g *Group) IsTrackingEnabled() bool {
	return g.TrackingStatus == TrackingStatusEnabled
}

func (g *Group) IsTrackingDisabled() bool {
	return g.TrackingStatus == TrackingStatusDisabled
}

func (g *Group) IsHardcore() bool {
	return g.GameMode == GroupGameModeHardcoreGroupIronman
}

type GetAllGroupsResponse struct {
	Groups []Group `json:"groups"`
}

type GetGroupByIdResponse struct {
	Group Group `json:"group"`
}

type CreateGroupRequest struct {
	Name             string         `json:"name"`
	Size             int            `json:"size"`
	GameMode         GroupGameMode  `json:"gameMode"`
	Theme            string         `json:"theme"`
	DiscordChannelId string         `json:"discordChannelId"`
	TrackingStatus   TrackingStatus `json:"trackingStatus"`
}

type CreateGroupResponse struct {
	Group Group `json:"group"`
}

type UpdateGroupRequest struct {
	Id               string         `json:"id"`
	Name             string         `json:"name"`
	Size             int            `json:"size"`
	GameMode         GroupGameMode  `json:"gameMode"`
	Theme            string         `json:"theme"`
	DiscordChannelId string         `json:"discordChannelId"`
	TrackingStatus   TrackingStatus `json:"trackingStatus"`
}

type UpdateGroupResponse struct {
	Group Group `json:"group"`
}

type DeleteGroupResponse struct {
	Group Group `json:"group"`
}
