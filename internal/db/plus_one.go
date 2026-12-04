package db

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ErrAlreadyPlusOned is returned by AddPlusOne when the user has already given
// a +1 on the karma message.
var ErrAlreadyPlusOned = errors.New("user has already given a +1 on this karma message")

func CreateKarmaMessage(message *KarmaMessage) error {
	return db.Create(message).Error
}

// GetKarmaMessage returns the karma message posted at messageTs in the
// channel, or nil if the bot did not record one there.
func GetKarmaMessage(channelID string, messageTs string) (*KarmaMessage, error) {
	var message KarmaMessage
	err := db.Where("channel_id = ? AND message_ts = ?", channelID, messageTs).First(&message).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &message, nil
}

// AddPlusOne records a +1 by userID on the karma message and gives one karma
// to each of boostUserIDs and, if it is not empty, to boostGroupID, all in one
// transaction. It returns the IDs of all users who gave a +1 on the message,
// in the order in which they gave it.
func AddPlusOne(message *KarmaMessage, userID string, boostUserIDs []string, boostGroupID string) ([]string, error) {
	return handleTransaction(func(tx *gorm.DB) ([]string, error) {
		// Lock the karma message, so that +1s on it are handled one at a time.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&KarmaMessage{}, message.ID).Error; err != nil {
			return nil, err
		}

		var count int64
		if err := tx.Model(&PlusOne{}).Where("karma_message_id = ? AND user_id = ?", message.ID, userID).Count(&count).Error; err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, ErrAlreadyPlusOned
		}

		if err := tx.Create(&PlusOne{KarmaMessageId: message.ID, UserId: userID}).Error; err != nil {
			return nil, err
		}

		for _, boostUserID := range boostUserIDs {
			if _, err := updateUserKarma(tx, boostUserID, message.TeamId, 1); err != nil {
				return nil, err
			}
		}

		if boostGroupID != "" {
			if _, err := updateGroupKarma(tx, boostGroupID, message.TeamId, 1); err != nil {
				return nil, err
			}
		}

		var plusOneUserIDs []string
		err := tx.Model(&PlusOne{}).Where("karma_message_id = ?", message.ID).Order("id").Pluck("user_id", &plusOneUserIDs).Error
		return plusOneUserIDs, err
	})
}
