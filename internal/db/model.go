package db

type User struct {
	ID     uint `gorm:"primaryKey"`
	UserId string
	TeamId string
	Karma  int
}

type Group struct {
	ID      uint `gorm:"primaryKey"`
	GroupId string
	TeamId  string
	Karma   int
}

type TargetType string

const (
	TargetTypeUser  TargetType = "user"
	TargetTypeGroup TargetType = "group"
)

// KarmaMessage is a message the bot posted to announce that a user or group
// received karma, which others can then +1.
type KarmaMessage struct {
	ID         uint `gorm:"primaryKey"`
	TeamId     string
	ChannelId  string
	MessageTs  string
	TargetType TargetType
	TargetId   string
	GiverId    string
	Text       string
}

// PlusOne is a +1 that a user gave on a karma message.
type PlusOne struct {
	ID             uint `gorm:"primaryKey"`
	KarmaMessageId uint
	UserId         string
}
