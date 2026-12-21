package commands

import (
	"fmt"
	"main/pkg/persistance"
	"main/pkg/util"

	"github.com/bwmarrin/discordgo"
)

type MyStats struct{}

func (m *MyStats) ApplicationCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "my-stats",
		Description: "Get usage stats.",
	}
}

func (m *MyStats) Execute(s *discordgo.Session, i *discordgo.InteractionCreate) {

	id := util.InteractionUserID(i)
	userStats, err := persistance.GetUserStats(id)
	if err != nil {
		util.RespondText(s, i, "Could not load your stats.")
		return
	}
	lastBonus := "Never"
	if !userStats.LastBonus.IsZero() {
		lastBonus = fmt.Sprintf("<t:%d:R>", userStats.LastBonus.Unix())
	}

	myStatsEmbed := &discordgo.MessageEmbed{
		Title:       "Your Stats",
		Description: fmt.Sprintf("User ID: %s\nUsage counts come from the historical event log. Balance and bonus details are current.", id),
		Color:       0x00ff00,
		Fields: []*discordgo.MessageEmbedField{
			{
				Name:   "Logged Events",
				Value:  fmt.Sprintf("%d Event(s)", userStats.InteractionCount),
				Inline: true,
			},
			{
				Name:   "Chats with Bot Person",
				Value:  fmt.Sprintf("%d Chat(s)", userStats.ChatCount),
				Inline: true,
			},
			{
				Name:   "Times Praised Bot Person",
				Value:  fmt.Sprintf("%d Time(s)", userStats.GoodBotCount),
				Inline: true,
			},
			{
				Name:   "Times Scolded Bot Person",
				Value:  fmt.Sprintf("%d Time(s)", userStats.BadBotCount),
				Inline: true,
			},
			{
				Name:   "Image(s) Requested",
				Value:  fmt.Sprintf("%d Image(s)", userStats.ImageCount),
				Inline: true,
			},
			{
				Name:   "Loot Box(s) Opened",
				Value:  fmt.Sprintf("%d Loot Box(s)", userStats.LootBoxCount),
				Inline: true,
			},
			{
				Name:   "Bonus Streak",
				Value:  fmt.Sprintf("%d Day(s)", userStats.BonusStreak),
				Inline: true,
			},
			{
				Name:   "Token Balance",
				Value:  fmt.Sprintf("%d Token(s)", userStats.ImageTokens),
				Inline: true,
			},
			{
				Name:  "Last Bonus",
				Value: lastBonus,
			},
		},
	}

	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds: []*discordgo.MessageEmbed{myStatsEmbed},
		},
	})
}

func (m *MyStats) HelpString() string {
	return "Use `/my-stats` to see your recorded interactions, token balance, bonus streak and last bonus."
}

func (m *MyStats) CommandCost() int {
	return 0
}
