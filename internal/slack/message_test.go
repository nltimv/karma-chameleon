package slack

import (
	"testing"

	"github.com/slack-go/slack"
)

func TestGetPlusOnesText(t *testing.T) {
	tests := []struct {
		name    string
		userIDs []string
		want    string
	}{
		{"one", []string{"U1"}, ":+1: +1 from <@U1>"},
		{"at limit", []string{"U1", "U2", "U3", "U4", "U5"}, ":+1: +1 from <@U1>, <@U2>, <@U3>, <@U4>, <@U5>"},
		{"one over limit", []string{"U1", "U2", "U3", "U4", "U5", "U6"}, ":+1: +1 from <@U1>, <@U2>, <@U3>, <@U4>, <@U5> _+ 1 more_"},
		{"many over limit", []string{"U1", "U2", "U3", "U4", "U5", "U6", "U7", "U8"}, ":+1: +1 from <@U1>, <@U2>, <@U3>, <@U4>, <@U5> _+ 3 more_"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getPlusOnesText(tt.userIDs); got != tt.want {
				t.Errorf("got %q, wanted %q", got, tt.want)
			}
		})
	}
}

func TestGetKarmaMessageBlocks(t *testing.T) {
	ctx := &MessageContext{ChannelId: "C1", TeamId: "T1", AppId: "A1"}

	t.Run("without +1s", func(t *testing.T) {
		blocks := getKarmaMessageBlocks("text", ctx, nil)
		assertBlockTypes(t, blocks, slack.MBTSection, slack.MBTDivider, slack.MBTAction)

		accessory := blocks[0].(*slack.SectionBlock).Accessory
		if accessory == nil || accessory.ButtonElement == nil || accessory.ButtonElement.ActionID != ActionPlusOne {
			t.Errorf("expected the message to have a +1 button")
		}
	})

	t.Run("with +1s", func(t *testing.T) {
		blocks := getKarmaMessageBlocks("text", ctx, []string{"U1", "U2"})
		assertBlockTypes(t, blocks, slack.MBTSection, slack.MBTContext, slack.MBTDivider, slack.MBTAction)

		elements := blocks[1].(*slack.ContextBlock).ContextElements.Elements
		if len(elements) != 1 || elements[0].(*slack.TextBlockObject).Text != ":+1: +1 from <@U1>, <@U2>" {
			t.Errorf("unexpected +1 hint: %+v", elements)
		}
	})
}

func assertBlockTypes(t *testing.T, blocks []slack.Block, want ...slack.MessageBlockType) {
	t.Helper()

	if len(blocks) != len(want) {
		t.Fatalf("got %d blocks, wanted %d", len(blocks), len(want))
	}
	for i, block := range blocks {
		if block.BlockType() != want[i] {
			t.Errorf("block %d: got type %q, wanted %q", i, block.BlockType(), want[i])
		}
	}
}

func TestGetEphemeralMessageBlocks(t *testing.T) {
	blocks := getEphemeralMessageBlocks("text")
	assertBlockTypes(t, blocks, slack.MBTSection, slack.MBTAction)

	elements := blocks[1].(*slack.ActionBlock).Elements.ElementSet
	if len(elements) != 1 || elements[0].(*slack.ButtonBlockElement).ActionID != ActionDismiss {
		t.Errorf("expected the message to have a Dismiss button, got %+v", elements)
	}
}
