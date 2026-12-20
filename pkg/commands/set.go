package commands

import (
	"fmt"
	persistance "main/pkg/persistance"
	attribute "main/pkg/persistance/eums"
	"main/pkg/util"

	"github.com/bwmarrin/discordgo"
)

type Set struct{}

func (st *Set) ApplicationCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "set",
		Description: "Set a user attribute",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Name:        "attribute",
				Description: "The attribute to set",
				Type:        discordgo.ApplicationCommandOptionString,
				Choices: []*discordgo.ApplicationCommandOptionChoice{
					{
						Name:  "/Bot Pre-Prompt",
						Value: attribute.BOT_PREPROMPT.String(),
					},
				},
				Required: true,
			},
			{
				Name:        "value",
				Description: "The value to set the attribute to",
				Type:        discordgo.ApplicationCommandOptionString,
				Required:    false,
			},
		},
	}
}

func (st *Set) Execute(s *discordgo.Session, i *discordgo.InteractionCreate) {

	data := i.ApplicationCommandData()
	id := util.InteractionUserID(i)
	option := data.GetOption("attribute")
	if option == nil || id == "" {
		util.RespondText(s, i, "Could not identify the user or attribute.")
		return
	}
	key := attribute.Attribute(option.StringValue())
	value := data.GetOption("value")
	if value == nil {
		current, err := persistance.GetUserAttribute(id, key)
		if err != nil {
			util.RespondText(s, i, "Error getting attribute")
			return
		}
		util.RespondText(s, i, fmt.Sprintf(`The attribute "%s" is "%s".`, key, current))
		return
	}

	if err := persistance.SetUserAttribute(id, key, value.StringValue()); err != nil {
		util.RespondText(s, i, "Error setting attribute")
		return
	}
	util.RespondText(s, i, fmt.Sprintf(`The attribute "%s" is now set to "%s".`, key, value.StringValue()))
}

func (st *Set) HelpString() string {
	return "Use `/set` to customize the system prompt for your local `/bot` requests. Omit `value` to see your current setting."
}

func (st *Set) CommandCost() int {
	return 0
}
