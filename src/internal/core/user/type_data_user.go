package user

type UserData struct {
	Id               string `bson:"_id"`
	RunescapeName    string `bson:"runescapeName"`
	TrackingStatus   string `bson:"trackingStatus"`
	AccountType      string `bson:"accountType"`
	DiscordChannelId string `bson:"discordChannelId"`
	MessageStatus    string `bson:"messageStatus"`
}
