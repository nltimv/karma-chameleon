package migrate

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"

	"nltimv.com/karma-chameleon/internal/log"
)

func Migrate(db *gorm.DB) {
	m := gormigrate.New(db, gormigrate.DefaultOptions, []*gormigrate.Migration{
		{
			ID: "0001",
			Migrate: func(d *gorm.DB) error {
				type User struct {
					ID     uint `gorm:"primaryKey"`
					UserId string
					TeamId string
					Karma  int
				}
				if !d.Migrator().HasTable(&User{}) {
					return d.Migrator().CreateTable(&User{})
				}
				return nil
			},
			Rollback: func(d *gorm.DB) error {
				if d.Migrator().HasTable("users") {
					return d.Migrator().DropTable("users")
				}
				return nil
			},
		},
		{
			ID: "0002",
			Migrate: func(d *gorm.DB) error {
				type Group struct {
					ID      uint `gorm:"primaryKey"`
					GroupId string
					TeamId  string
					Karma   int
				}
				if !d.Migrator().HasTable(&Group{}) {
					return d.Migrator().CreateTable(&Group{})
				}
				return nil
			},
			Rollback: func(d *gorm.DB) error {
				if d.Migrator().HasTable("groups") {
					return d.Migrator().DropTable("groups")
				}
				return nil
			},
		},
		{
			ID: "0003",
			Migrate: func(d *gorm.DB) error {
				type KarmaMessage struct {
					ID         uint   `gorm:"primaryKey"`
					TeamId     string `gorm:"not null"`
					ChannelId  string `gorm:"not null;uniqueIndex:idx_karma_messages_channel_ts"`
					MessageTs  string `gorm:"not null;uniqueIndex:idx_karma_messages_channel_ts"`
					TargetType string `gorm:"not null"`
					TargetId   string `gorm:"not null"`
					GiverId    string `gorm:"not null"`
					Text       string `gorm:"not null"`
				}
				type PlusOne struct {
					ID             uint         `gorm:"primaryKey"`
					KarmaMessageId uint         `gorm:"not null;uniqueIndex:idx_plus_ones_message_user"`
					UserId         string       `gorm:"not null;uniqueIndex:idx_plus_ones_message_user"`
					KarmaMessage   KarmaMessage `gorm:"constraint:OnDelete:CASCADE"`
				}
				if !d.Migrator().HasTable(&KarmaMessage{}) {
					if err := d.Migrator().CreateTable(&KarmaMessage{}); err != nil {
						return err
					}
				}
				if !d.Migrator().HasTable(&PlusOne{}) {
					return d.Migrator().CreateTable(&PlusOne{})
				}
				return nil
			},
			Rollback: func(d *gorm.DB) error {
				for _, table := range []string{"plus_ones", "karma_messages"} {
					if d.Migrator().HasTable(table) {
						if err := d.Migrator().DropTable(table); err != nil {
							return err
						}
					}
				}
				return nil
			},
		},
	})

	if err := m.Migrate(); err != nil {
		log.Error.Fatalf("Failed to migrate database: %v", err)
	} else {
		log.Default.Println("Database migration successful!")
	}
}
