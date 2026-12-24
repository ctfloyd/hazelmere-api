package group_snapshot

import "time"

type GroupHiscoreSnapshotData struct {
	Id              string                    `bson:"_id"`
	GroupId         string                    `bson:"groupId"`
	Timestamp       time.Time                 `bson:"timestamp"`
	Rank            int                       `bson:"rank"`
	TotalLevel      int                       `bson:"totalLevel"`
	TotalExperience int64                     `bson:"totalExperience"`
	Prestiged       bool                      `bson:"prestiged"`
	Members         []GroupMemberSnapshotData `bson:"members"`
	Skills          []GroupSkillSnapshotData  `bson:"skills"`
}

type GroupMemberSnapshotData struct {
	RunescapeName string `bson:"runescapeName"`
	Level         int    `bson:"level"`
	Experience    int64  `bson:"experience"`
}

type GroupSkillSnapshotData struct {
	ActivityType string `bson:"activityType"`
	Name         string `bson:"name"`
	Level        int    `bson:"level"`
	Experience   int64  `bson:"experience"`
}
