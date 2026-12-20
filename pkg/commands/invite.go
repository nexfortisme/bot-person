package commands

import (
	"main/pkg/util"

	"github.com/bwmarrin/discordgo"
)

type Invite struct{}

func (in *Invite) ApplicationCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "invite",
		Description: "Get an invite link to invite Bot Person to your server.",
	}
}

func (in *Invite) Execute(s *discordgo.Session, i *discordgo.InteractionCreate) {
	// The interaction already identifies this application, even in DMs.
	if i.AppID == "" {
		util.RespondText(s, i, "Error getting application info")
		return
	}
	url := "https://discord.com/oauth2/authorize?client_id=" + i.AppID + "&permissions=517547084864&scope=bot"
	util.RespondText(s, i, "Invite me to your server: "+url)
}

func (in *Invite) HelpString() string {
	return "The `/invite` command generates an invite link with the proper permissions to invite Bot Person to your server."
}

func (in *Invite) CommandCost() int {
	return 0
}
