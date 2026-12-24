package api

import (
	"strconv"
	"time"
)

type GroupMemberProgress struct {
	RunescapeName    string `json:"runescapeName"`
	LevelsGained     int    `json:"levelsGained"`
	ExperienceGained int64  `json:"experienceGained"`

	Level      int   `json:"level"`
	Experience int64 `json:"experience"`
}

type GroupProgress struct {
	Group Group `json:"group"`

	Rank       int       `json:"rank"`
	TotalLevel int       `json:"totalLevel"`
	TotalXp    int64     `json:"totalExperience"`
	Prestiged  bool      `json:"prestiged"`
	AsOf       time.Time `json:"asOf"`

	HasBaseline  bool      `json:"hasBaseline"`
	PreviousRank int       `json:"previousRank,omitempty"`
	BaselineAsOf time.Time `json:"baselineAsOf,omitempty"`

	PositionsGained  int                   `json:"positionsGained"`
	LevelsGained     int                   `json:"levelsGained"`
	ExperienceGained int64                 `json:"experienceGained"`
	Members          []GroupMemberProgress `json:"members"`

	ActiveGoal *GroupGoal `json:"activeGoal,omitempty"`

	PositionsToGoal int `json:"positionsToGoal,omitempty"`

	LevelsToGoal int `json:"levelsToGoal,omitempty"`

	Achievements []GroupGoalAchievement `json:"achievements,omitempty"`

	PassedGroups   []PassedGroup   `json:"passedGroups,omitempty"`
	RivalAhead     *GroupNeighbour `json:"rivalAhead,omitempty"`
	HeadlinePassed string          `json:"headlinePassed,omitempty"`
}

type PassedGroup struct {
	Name         string `json:"name"`
	PreviousRank int    `json:"previousRank,omitempty"`
	CurrentRank  int    `json:"currentRank"`
}

type GroupGoalAchievement struct {
	Goal GroupGoal `json:"goal"`

	PositionsGained int `json:"positionsGained"`

	Contributions []GroupMemberProgress `json:"contributions"`

	ChaseStartedAt time.Time `json:"chaseStartedAt,omitempty"`

	FollowsGoalAchievedAt time.Time `json:"followsGoalAchievedAt,omitempty"`

	NextGoal *GroupGoal `json:"nextGoal,omitempty"`
}

type GetGroupProgressResponse struct {
	Progress GroupProgress `json:"progress"`
}

func formatInt(value int) string {
	return strconv.Itoa(value)
}
