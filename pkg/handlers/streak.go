package handlers

import (
	"errors"
	"fmt"
	"main/pkg/persistance"
	"main/pkg/util"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

func ResetStreakButton(s *discordgo.Session, i *discordgo.InteractionCreate) {
	resolveStreak(s, i, persistance.ResetStreak)
}

func SaveStreakButton(s *discordgo.Session, i *discordgo.InteractionCreate) {
	resolveStreak(s, i, persistance.SaveStreak)
}

func resolveStreak(s *discordgo.Session, i *discordgo.InteractionCreate, action persistance.BonusAction) {
	reject := func(message string) {
		_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{Content: message, Flags: discordgo.MessageFlagsEphemeral},
		})
	}
	_, id, ok := strings.Cut(i.MessageComponentData().CustomID, ":")
	if !ok || id == "" || id != util.InteractionUserID(i) {
		reject("You are not allowed to interact with this button.")
		return
	}
	if i.Message == nil || time.Since(i.Message.Timestamp) >= util.StreakOfferDuration {
		reject("This offer expired. Use `/bonus` again.")
		return
	}

	result, err := persistance.GetUserReward(id, action)
	if errors.Is(err, persistance.ErrStreakUnavailable) {
		reject("This streak has already been resolved.")
		return
	}
	if err != nil {
		reject("Could not update your streak. Please try again later.")
		return
	}
	embed := &discordgo.MessageEmbed{
		Title:       "Reset Streak",
		Description: "You have reset your streak!",
		Color:       0x00ff00,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Bonus Award", Value: fmt.Sprintf("%d tokens", result.Reward)},
			{Name: "Current Streak", Value: fmt.Sprintf("%d days", result.User.BonusStreak)},
			{Name: "Current Balance", Value: fmt.Sprintf("%d tokens", result.User.ImageTokens)},
		},
	}
	if action == persistance.SaveStreak {
		embed.Title = "Streak Saved!"
		embed.Description = fmt.Sprintf("You saved your streak for %d tokens.", result.Cost)
	}
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseUpdateMessage,
		Data: &discordgo.InteractionResponseData{
			Embeds:     []*discordgo.MessageEmbed{embed},
			Components: []discordgo.MessageComponent{},
		},
	})
}
