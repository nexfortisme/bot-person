package commands

import (
	"fmt"
	"main/pkg/persistance"
	status "main/pkg/persistance/eums"
	"main/pkg/util"
	"time"

	"github.com/bwmarrin/discordgo"
)

type Bonus struct{}

func (b *Bonus) ApplicationCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "bonus",
		Description: "Use this command every 24 hours for a small bundle of tokens",
	}
}

func (b *Bonus) Execute(s *discordgo.Session, i *discordgo.InteractionCreate) {
	id := util.InteractionUserID(i)
	result, err := persistance.GetUserReward(id, persistance.ClaimBonus)
	if err != nil {
		util.RespondText(s, i, "Could not claim your bonus. Please try again later.")
		return
	}

	user := result.User
	embed := &discordgo.MessageEmbed{
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Current Streak", Value: fmt.Sprintf("%d days", user.BonusStreak)},
			{Name: "Current Balance", Value: fmt.Sprintf("%d tokens", user.ImageTokens)},
		},
	}
	data := &discordgo.InteractionResponseData{Embeds: []*discordgo.MessageEmbed{embed}}
	switch result.Status {
	case status.TOO_EARLY:
		embed.Title = "Too Early"
		embed.Color = 0xFFFF00
		embed.Description = fmt.Sprintf("You already collected your bonus. Try again <t:%d:R>.", result.NextBonus.Unix())
	case status.MISSED:
		embed.Title = "Missed Bonus"
		embed.Color = 0xFF0000
		embed.Description = "Within 10 minutes, save your streak for 10% of your balance at the time you click (rounded down) or reset it for free. Either choice awards your bonus."
		data.Components = []discordgo.MessageComponent{discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{Label: "Save Streak (10%)", Style: discordgo.PrimaryButton, CustomID: "save_streak_button:" + id},
				discordgo.Button{Label: "Reset Streak", Style: discordgo.DangerButton, CustomID: "reset_streak_button:" + id},
			},
		}}
	case status.AVAILABLE:
		embed.Title = "Bonus Reward!"
		embed.Color = 0x00FF00
		embed.Description, _ = util.GetStreakStringAndModifier(user.BonusStreak)
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
			Name: "Bonus Award", Value: fmt.Sprintf("%d tokens", result.Reward),
		})
	}

	err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: data,
	})
	if err == nil && result.Status == status.MISSED {
		// Expire each prompt independently. Never overwrite a successful claim's embed.
		time.AfterFunc(util.StreakOfferDuration, func() {
			_, _ = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
				Components: &[]discordgo.MessageComponent{},
			})
		})
	}
}

func (b *Bonus) HelpString() string {
	return "Use `/bonus` every 24 hours to earn tokens. If you miss a day, choose Save Streak or Reset Streak within 10 minutes to claim your bonus."
}

func (b *Bonus) CommandCost() int {
	return 0
}
