package commands

import (
	"fmt"
	"main/pkg/persistance"
	"main/pkg/util"

	"github.com/bwmarrin/discordgo"
)

type Balance struct{}

func (b *Balance) ApplicationCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "balance",
		Description: "Check your balance or the balance of another user.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionUser,
				Name:        "user",
				Description: "The user to check the balance of.",
				Required:    false,
			},
		},
	}
}

func (b *Balance) Execute(s *discordgo.Session, i *discordgo.InteractionCreate) {

	id := util.InteractionUserID(i)
	subject := "You have"
	data := i.ApplicationCommandData()
	if option := data.GetOption("user"); option != nil {
		id = option.UserValue(nil).ID
		subject = "That user has"
		if data.Resolved != nil && data.Resolved.Users[id] != nil {
			subject = data.Resolved.Users[id].Username + " has"
		}
	}
	user, err := persistance.GetUser(id)
	if err != nil {
		util.RespondText(s, i, "Could not load the token balance.")
		return
	}
	util.RespondText(s, i, fmt.Sprintf("%s %d tokens.", subject, user.ImageTokens))
}

func (b *Balance) HelpString() string {
	return "The `/balance` command allows you to see how many Bot Person tokens you currently have. You can also see the balance of others in the server with the `user` option. If you don't specify a user, it will default to you."
}

func (b *Balance) CommandCost() int {
	return 0
}
