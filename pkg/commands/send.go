package commands

import (
	"errors"
	"fmt"
	"main/pkg/persistance"
	"main/pkg/util"

	"github.com/bwmarrin/discordgo"
)

type Send struct{}

func amountOption(description string) *discordgo.ApplicationCommandOption {
	minimum := 1.0
	return &discordgo.ApplicationCommandOption{
		Type:        discordgo.ApplicationCommandOptionInteger,
		Name:        "amount",
		Description: description,
		MinValue:    &minimum,
		Required:    true,
	}
}

func tokenAmount(data discordgo.ApplicationCommandInteractionData) int {
	option := data.GetOption("amount")
	if option == nil || option.Type != discordgo.ApplicationCommandOptionInteger {
		return 0
	}
	amount, ok := option.Value.(float64)
	if !ok || amount < 1 || float64(int(amount)) != amount {
		return 0
	}
	return int(amount)
}

func (sn *Send) ApplicationCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "send",
		Description: "Send tokens to another user",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionUser,
				Name:        "recipient",
				Description: "The person you want to send tokens to.",
				Required:    true,
			},
			amountOption("The amount of tokens you want to send."),
		},
	}
}

func (sn *Send) Execute(s *discordgo.Session, i *discordgo.InteractionCreate) {
	data := i.ApplicationCommandData()
	amount := tokenAmount(data)
	recipient := data.GetOption("recipient")
	if amount == 0 || recipient == nil {
		util.RespondText(s, i, "Choose a recipient and a positive whole number of tokens.")
		return
	}
	to, _ := recipient.Value.(string)
	from := util.InteractionUserID(i)
	if from == to {
		util.RespondText(s, i, "You cannot send tokens to yourself.")
		return
	}
	balance, err := persistance.TransferBotPersonTokens(amount, from, to)
	switch {
	case errors.Is(err, persistance.ErrInsufficientTokens):
		util.RespondText(s, i, "You do not have enough tokens.")
	case err != nil:
		util.RespondText(s, i, "Something went wrong. Tokens were not sent.")
	default:
		util.RespondText(s, i, fmt.Sprintf("Tokens were successfully sent. Your new balance is: %d", balance))
	}
}

func (sn *Send) HelpString() string {
	return "Use `/send` with a `recipient` and a positive whole number of tokens for the `amount`."
}

func (sn *Send) CommandCost() int {
	return 0
}
