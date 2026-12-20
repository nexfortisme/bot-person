package commands

import (
	"errors"
	"fmt"
	"main/pkg/persistance"
	"main/pkg/util"

	"github.com/bwmarrin/discordgo"
)

type Burn struct{}

func (b *Burn) ApplicationCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "burn",
		Description: "Permanently remove tokens from your balance.",
		Options: []*discordgo.ApplicationCommandOption{
			amountOption("The amount of tokens you want to burn."),
		},
	}
}

func (b *Burn) Execute(s *discordgo.Session, i *discordgo.InteractionCreate) {
	amount := tokenAmount(i.ApplicationCommandData())
	if amount == 0 {
		util.RespondText(s, i, "Enter a positive whole number of tokens.")
		return
	}
	balance, err := persistance.SpendTokens(amount, util.InteractionUserID(i))
	switch {
	case errors.Is(err, persistance.ErrInsufficientTokens):
		util.RespondText(s, i, "You do not have enough tokens.")
	case err != nil:
		util.RespondText(s, i, "Something went wrong. Tokens were not burned.")
	default:
		util.RespondText(s, i, fmt.Sprintf("%d tokens removed. New Balance: %d", amount, balance))
	}
}

func (b *Burn) HelpString() string {
	return "The `/burn` command allows you to burn Bot Person tokens. This is irreversible and you will not be able to get those tokens back."
}

func (b *Burn) CommandCost() int {
	return 0
}
