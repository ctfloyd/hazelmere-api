package group

type GroupData struct {
	Id               string `bson:"_id"`
	Name             string `bson:"name"`
	Size             int    `bson:"size"`
	GameMode         string `bson:"gameMode"`
	Theme            string `bson:"theme"`
	DiscordChannelId string `bson:"discordChannelId"`
	TrackingStatus   string `bson:"trackingStatus"`
}
