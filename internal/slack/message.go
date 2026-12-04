package slack

import (
	"fmt"
	"os"
	"strings"

	"github.com/slack-go/slack"

	"nltimv.com/karma-chameleon/internal/log"
)

const (
	// ActionPlusOne is the action ID of the +1 button on karma messages.
	ActionPlusOne = "actionPlusOne"

	// ActionDismiss is the action ID of the button that dismisses an
	// ephemeral message.
	ActionDismiss = "actionDismiss"

	// maxPlusOnesShown is how many users who gave a +1 are mentioned on a
	// karma message. Any others are summed up as "+ x more".
	maxPlusOnesShown = 5
)

type ExtraFields struct {
	Label string
	Value string
}

type MessageContext struct {
	ChannelId string
	TeamId    string
	AppId     string
}

// func Say(message string, channel string) {
// 	_, _, err := webApi.PostMessage(channel, slack.MsgOptionText(message, false))
// 	if err != nil {
// 		fmt.Printf("failed posting message: %v", err)
// 	}
// }

func Say(message string, ctx *MessageContext, extraFields []*ExtraFields) {
	fields := make([]*slack.TextBlockObject, 0, len(extraFields))
	for _, extraField := range extraFields {

		fields = append(fields, slack.NewTextBlockObject("mrkdwn", fmt.Sprintf("*%s:*\n%s", extraField.Label, extraField.Value), false, false))
	}
	messageBlock := slack.NewSectionBlock(
		slack.NewTextBlockObject("mrkdwn", message, false, false), fields, nil)

	_, _, err := webApi.PostMessage(ctx.ChannelId, slack.MsgOptionBlocks(withStandardBlocks(ctx, messageBlock)...))
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed posting message: %v\n", err)
	}
}

// SayKarma posts a karma message with a +1 button, and returns the timestamp
// of the posted message.
func SayKarma(message string, ctx *MessageContext) (string, error) {
	_, ts, err := webApi.PostMessage(ctx.ChannelId, slack.MsgOptionBlocks(getKarmaMessageBlocks(message, ctx, nil)...))
	return ts, err
}

// UpdateKarma updates the karma message posted at ts to show the users who
// gave it a +1.
func UpdateKarma(message string, ctx *MessageContext, ts string, plusOneUserIDs []string) error {
	_, _, _, err := webApi.UpdateMessage(ctx.ChannelId, ts, slack.MsgOptionBlocks(getKarmaMessageBlocks(message, ctx, plusOneUserIDs)...))
	return err
}

// SayEphemeral posts a message in the channel that only userID can see, with a
// button to dismiss it.
func SayEphemeral(message string, ctx *MessageContext, userID string) {
	_, err := webApi.PostEphemeral(ctx.ChannelId, userID,
		slack.MsgOptionText(message, false),
		slack.MsgOptionBlocks(getEphemeralMessageBlocks(message)...))
	if err != nil {
		log.Error.Printf("Failed posting ephemeral message: %v\n", err)
	}
}

// DismissEphemeral deletes the ephemeral message whose Dismiss button was
// clicked. Ephemeral messages cannot be deleted with chat.delete, only through
// the response URL of an interaction with them.
func DismissEphemeral(channelID string, responseURL string) {
	_, _, err := webApi.PostMessage(channelID, slack.MsgOptionDeleteOriginal(responseURL))
	if err != nil {
		log.Error.Printf("Failed dismissing ephemeral message: %v\n", err)
	}
}

func getEphemeralMessageBlocks(message string) []slack.Block {
	messageBlock := slack.NewSectionBlock(
		slack.NewTextBlockObject("mrkdwn", message, false, false), nil, nil)
	dismissButton := slack.NewButtonBlockElement(ActionDismiss, "valueDismiss", slack.NewTextBlockObject("plain_text", "Dismiss", false, false))

	return []slack.Block{messageBlock, slack.NewActionBlock("msgEphemeralActions", dismissButton)}
}

func getKarmaMessageBlocks(message string, ctx *MessageContext, plusOneUserIDs []string) []slack.Block {
	plusOneButton := slack.NewButtonBlockElement(ActionPlusOne, "valuePlusOne", slack.NewTextBlockObject("plain_text", ":+1: +1", true, false))
	messageBlock := slack.NewSectionBlock(
		slack.NewTextBlockObject("mrkdwn", message, false, false), nil, slack.NewAccessory(plusOneButton))

	if len(plusOneUserIDs) == 0 {
		return withStandardBlocks(ctx, messageBlock)
	}

	plusOnesBlock := slack.NewContextBlock("blockPlusOnes",
		slack.NewTextBlockObject("mrkdwn", getPlusOnesText(plusOneUserIDs), false, true))

	return withStandardBlocks(ctx, messageBlock, plusOnesBlock)
}

// getPlusOnesText returns the hint that lists the users who gave a +1, for
// example ":+1: +1 from @a, @b, @c, @d, @e _+ 2 more_".
func getPlusOnesText(plusOneUserIDs []string) string {
	shown := plusOneUserIDs
	if len(shown) > maxPlusOnesShown {
		shown = shown[:maxPlusOnesShown]
	}

	mentions := make([]string, len(shown))
	for i, userID := range shown {
		mentions[i] = fmt.Sprintf("<@%s>", userID)
	}

	text := fmt.Sprintf(":+1: +1 from %s", strings.Join(mentions, ", "))
	if extra := len(plusOneUserIDs) - len(shown); extra > 0 {
		text += fmt.Sprintf(" _+ %d more_", extra)
	}

	return text
}

func withStandardBlocks(ctx *MessageContext, contentBlocks ...slack.Block) []slack.Block {
	blocks := make([]slack.Block, 0, len(contentBlocks)+2)
	blocks = append(blocks, contentBlocks...)
	return append(blocks, slack.NewDividerBlock(), getStandardButtons(ctx))
}

func getStandardButtons(ctx *MessageContext) *slack.ActionBlock {
	leaderboardButton := slack.NewButtonBlockElement("actionLeaderboardUsers", "valueLeaderboard", slack.NewTextBlockObject("plain_text", ":trophy: Leaderboard", true, false))
	helpButton := slack.NewButtonBlockElement("actionLinkHelp", "valueLinkHelp", slack.NewTextBlockObject("plain_text", ":question: Help / About", true, false)).WithURL(GetAppUrl(ctx.TeamId, ctx.AppId, "home"))
	return slack.NewActionBlock("msgShortcuts", leaderboardButton, helpButton)
}
