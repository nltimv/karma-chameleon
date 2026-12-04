package karma

import (
	"errors"

	slackapi "github.com/slack-go/slack"
	"nltimv.com/karma-chameleon/internal/db"
	"nltimv.com/karma-chameleon/internal/log"
	"nltimv.com/karma-chameleon/internal/slack"
)

const (
	responseOwnKarmaMessage = "You already gave this karma yourself, so you can't +1 it. 😉"
	responseAlreadyPlusOned = "You already gave a +1 on this one. 😉"
)

// ProcessPlusOne handles a click on the +1 button of a karma message: it gives
// one more karma to the user or group that received the karma, and updates
// the message to show who gave a +1. It posts no new message, except for an
// ephemeral one when the +1 is not allowed.
func ProcessPlusOne(interaction *slackapi.InteractionCallback) {
	userID := interaction.User.ID

	message, err := db.GetKarmaMessage(interaction.Container.ChannelID, interaction.Container.MessageTs)
	if err != nil {
		log.Error.Printf("Error while querying karma message: %v\n", err)
		return
	}
	if message == nil {
		log.Error.Printf("No karma message found in channel '%s' at '%s'\n", interaction.Container.ChannelID, interaction.Container.MessageTs)
		return
	}

	ctx := &slack.MessageContext{
		ChannelId: message.ChannelId,
		TeamId:    message.TeamId,
		AppId:     interaction.APIAppID,
	}

	if userID == message.GiverId {
		slack.SayEphemeral(responseOwnKarmaMessage, ctx, userID)
		return
	}

	var boostUserIDs []string
	var boostGroupID string

	switch message.TargetType {
	case db.TargetTypeUser:
		if userID == message.TargetId {
			slack.SayEphemeral(responseSelfBoost, ctx, userID)
			return
		}
		if !slack.IsValidUser(message.TargetId) {
			log.Error.Printf("Unknown user ID '%v'!\n", message.TargetId)
			return
		}
		boostUserIDs = []string{message.TargetId}
	case db.TargetTypeGroup:
		usergroupMembers := slack.GetUsergroupMembers(message.TargetId)
		if len(usergroupMembers) == 0 {
			return
		} else if len(usergroupMembers) == 1 && usergroupMembers[0] == userID {
			slack.SayEphemeral(responseSelfGroup, ctx, userID)
			return
		}
		for _, memberID := range usergroupMembers {
			if memberID != userID {
				boostUserIDs = append(boostUserIDs, memberID)
			}
		}
		boostGroupID = message.TargetId
	default:
		log.Error.Printf("Unknown karma message target type '%v'!\n", message.TargetType)
		return
	}

	plusOneUserIDs, err := db.AddPlusOne(message, userID, boostUserIDs, boostGroupID)
	if errors.Is(err, db.ErrAlreadyPlusOned) {
		slack.SayEphemeral(responseAlreadyPlusOned, ctx, userID)
		return
	}
	if err != nil {
		log.Error.Printf("Error while adding +1: %v\n", err)
		return
	}

	if err = slack.UpdateKarma(message.Text, ctx, message.MessageTs, plusOneUserIDs); err != nil {
		log.Error.Printf("Error while updating karma message: %v\n", err)
	}
}
