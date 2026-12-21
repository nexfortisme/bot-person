package util

import (
	"time"

	"github.com/bwmarrin/discordgo"
)

const StreakOfferDuration = 10 * time.Minute

// Discord supplies Member for guild interactions and User for direct messages.
func InteractionUserID(i *discordgo.InteractionCreate) string {
	if i.Member != nil && i.Member.User != nil {
		return i.Member.User.ID
	}
	if i.User != nil {
		return i.User.ID
	}
	return ""
}

func RespondText(s *discordgo.Session, i *discordgo.InteractionCreate, content string) {
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Content: TruncateForDiscord(content)},
	})
}
