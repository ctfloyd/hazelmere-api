package group_goal

import "time"

type GroupGoalData struct {
	Id                        string    `bson:"_id"`
	GroupId                   string    `bson:"groupId"`
	Type                      string    `bson:"type"`
	TargetRank                int       `bson:"targetRank"`
	TargetGroupName           string    `bson:"targetGroupName"`
	TargetGroupRank           int       `bson:"targetGroupRank"`
	TargetGroupRankObservedAt time.Time `bson:"targetGroupRankObservedAt"`
	TargetHolderName          string    `bson:"targetHolderName"`
	TargetHolderTotalLevel    int       `bson:"targetHolderTotalLevel"`
	Status                    string    `bson:"status"`
	Sequence                  int       `bson:"sequence"`
	CreatedAt                 time.Time `bson:"createdAt"`
	StartRank                 int       `bson:"startRank"`
	StartSnapshotId           string    `bson:"startSnapshotId"`
	StartedAt                 time.Time `bson:"startedAt"`
	AchievedRank              int       `bson:"achievedRank"`
	AchievedSnapshotId        string    `bson:"achievedSnapshotId"`
	AchievedAt                time.Time `bson:"achievedAt"`
	AnnouncedAt               time.Time `bson:"announcedAt"`
}
