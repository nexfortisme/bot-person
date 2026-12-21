package commands

import (
	"fmt"
	"main/pkg/external"
	"main/pkg/util"
	"strings"

	"github.com/bwmarrin/discordgo"
)

type Search struct{}

func (se *Search) ApplicationCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "search",
		Description: "Search the web for information",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "prompt",
				Description: "The search query",
				Required:    true,
			},
		},
	}
}

func (se *Search) Execute(s *discordgo.Session, i *discordgo.InteractionCreate) {

	option := i.ApplicationCommandData().GetOption("prompt")
	if option == nil || strings.TrimSpace(option.StringValue()) == "" {
		util.RespondText(s, i, "Please provide a search query.")
		return
	}
	query := option.StringValue()
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Content: util.TruncateForDiscord("Searching for: " + query)},
	})
	if err != nil {
		return
	}
	result, err := external.GetPerplexityResponse(query)
	response := "Error getting response from Perplexity."
	if err != nil {
		fmt.Println("Search failed:", err)
	} else if len(result.Choices) > 0 && strings.TrimSpace(result.Choices[0].Message.Content) != "" {
		response = linkCitations(result.Choices[0].Message.Content, result.Citations)
	}
	edit := &discordgo.WebhookEdit{Content: &response}
	if util.TooLongForDiscord(response) {
		preview := formatLongResponsePreview(response)
		edit.Content = &preview
		edit.Files = []*discordgo.File{util.HandleTooLongResponseWithFileName(response, "too-long.txt")}
	}
	if _, err := s.InteractionResponseEdit(i.Interaction, edit); err != nil {
		fmt.Println("Error editing search response:", err)
	}
}

func linkCitations(response string, citations []string) string {
	if len(citations) == 0 {
		return response
	}
	pairs := make([]string, 0, 2*len(citations))
	for index, citation := range citations {
		marker := fmt.Sprintf("[%d]", index+1)
		pairs = append(pairs, marker, fmt.Sprintf("[%s](%s)", marker, citation))
	}
	return strings.NewReplacer(pairs...).Replace(response)
}

func (se *Search) HelpString() string {
	return "The `/search` command allows you to search the web for information. You can specify the search query with the `prompt` option."
}

func (se *Search) CommandCost() int {
	return 0
}
