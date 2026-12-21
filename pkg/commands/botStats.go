package commands

import (
	"fmt"
	"main/pkg/persistance"
	"main/pkg/util"

	"github.com/bwmarrin/discordgo"
)

type BotStats struct{}

func (b *BotStats) ApplicationCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "bot-stats",
		Description: "Get global usage stats.",
	}
}

func (b *BotStats) Execute(s *discordgo.Session, i *discordgo.InteractionCreate) {
	stats, err := persistance.GetBotStats()
	if err != nil {
		util.RespondText(s, i, "Could not load bot statistics.")
		return
	}
	s.State.RLock()
	servers := len(s.State.Guilds)
	s.State.RUnlock()
	util.RespondText(s, i, fmt.Sprintf(
		"**Bot Person**\nServers: %d\nToken accounts: %d\nSaved chat replies: %d\nSaved image edits: %d\n\n**Historical event log**\nEvents: %d\nImage requests: %d",
		servers, stats.Accounts, stats.ChatReplies, stats.ImageEdits, stats.LoggedEvents, stats.LoggedImageRequests))
}

func (b *BotStats) HelpString() string {
	return "Use `/bot-stats` to see server and account counts, saved replies and edits, and historical event totals."
}

func (b *BotStats) CommandCost() int {
	return 0
}
