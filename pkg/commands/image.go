package commands

import (
	"errors"
	"fmt"
	"main/pkg/external"
	"main/pkg/persistance"
	"main/pkg/util"
	"strings"

	"github.com/bwmarrin/discordgo"
)

type Image struct{}

func (im *Image) ApplicationCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "image",
		Description: fmt.Sprintf("Ask Bot Person to generate an image for you. Costs %d Token(s) per image", im.CommandCost()),
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "prompt",
				Description: "The actual prompt that Bot Person will generate an image from.",
				Required:    true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionBoolean,
				Name:        "gif",
				Description: "Generate an animated GIF instead of a static image.",
				Required:    false,
			},
		},
	}
}

func (im *Image) Execute(s *discordgo.Session, i *discordgo.InteractionCreate) {
	data := i.ApplicationCommandData()
	option := data.GetOption("prompt")
	if option == nil || strings.TrimSpace(option.StringValue()) == "" {
		util.RespondText(s, i, "Please provide an image prompt.")
		return
	}
	prompt := option.StringValue()
	gif := data.GetOption("gif")
	generateGif := gif != nil && gif.BoolValue()

	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Content: util.TruncateForDiscord("Prompt: " + prompt)},
	})
	if err != nil {
		return
	}
	err = persistance.WithTokenCharge(im.CommandCost(), util.InteractionUserID(i), func() error {
		file, err := ParseDalleRequest(s, prompt, generateGif)
		if err != nil {
			return err
		}
		_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Files: []*discordgo.File{&file},
		})
		if err != nil {
			return errors.New("Could not send the image. Your tokens were refunded.")
		}
		return nil
	})
	if err != nil {
		message := util.TruncateForDiscord(err.Error())
		if errors.Is(err, persistance.ErrInsufficientTokens) {
			message = fmt.Sprintf("You need %d token(s) to generate an image.", im.CommandCost())
		}
		if _, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{Content: &message}); err != nil {
			s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{Content: message})
		}
	}
}

func (im *Image) HelpString() string {
	return fmt.Sprintf("The `/image` command generates an image with GPT Image 2.6 Sunburst through OpenRouter. Each image costs %d Bot Person token. The image is based on the `prompt` option. Use the `gif` option to generate an animated GIF instead of a static image.", im.CommandCost())
}

func (im *Image) CommandCost() int {
	return 1
}

func ParseDalleRequest(s *discordgo.Session, prompt string, asGif bool) (discordgo.File, error) {
	var dalleResponse discordgo.File
	var err error

	if asGif {
		dalleResponse, err = external.GetDalleGifResponse(prompt)
	} else {
		dalleResponse, err = external.GetDalleResponse(prompt)
	}

	if err != nil {
		return discordgo.File{}, err
	}

	return dalleResponse, nil
}
