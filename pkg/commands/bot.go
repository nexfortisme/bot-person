package commands

import (
	"fmt"
	"main/pkg/external"
	"main/pkg/persistance"
	"main/pkg/util"
	"strings"

	"github.com/bwmarrin/discordgo"
)

type Bot struct{}

func (b *Bot) ApplicationCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Name:        "bot",
		Description: "A command to ask the bot for a response from their infinite wisdom.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "prompt",
				Required:    true,
				Description: "The actual prompt that the bot will ponder on.",
			},
		},
	}
}

func (b *Bot) Execute(s *discordgo.Session, i *discordgo.InteractionCreate) {

	option := i.ApplicationCommandData().GetOption("prompt")
	if option == nil || strings.TrimSpace(option.StringValue()) == "" {
		util.RespondText(s, i, "Please provide a prompt.")
		return
	}
	prompt := option.StringValue()
	userID := util.InteractionUserID(i)

	initialResponse := formatPromptResponseInProgress(prompt, "")
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: initialResponse,
		},
	})
	if err != nil {
		fmt.Println("Error creating interaction response:", err)
		return
	}

	responseMessage := getInteractionResponseMessageWithRetry(s, i)
	threadID := i.Interaction.ID
	responseMessageID := ""
	if responseMessage != nil && responseMessage.ID != "" {
		threadID = responseMessage.ID
		responseMessageID = responseMessage.ID
	}

	if !util.TryStartThreadResponse(threadID) {
		busyResponse := "Please wait for the current response in this thread to finish before sending another reply."
		_, _ = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Content: &busyResponse,
		})
		return
	}
	defer util.FinishThreadResponse(threadID)

	assistantResponse, streamErr := streamInteractionResponse(
		s,
		i,
		initialResponse,
		func(assistant string) string {
			return formatPromptResponseInProgress(prompt, assistant)
		},
		func(onDelta func(string)) (string, error) {
			return external.StreamLocalLLMResponse(prompt, userID, onDelta)
		},
	)

	if streamErr != nil || strings.TrimSpace(assistantResponse) == "" {
		if streamErr != nil {
			fmt.Println("Error streaming /bot response:", streamErr)
		}

		assistantResponse = external.GetLocalLLMResponse(prompt, userID)
		if strings.TrimSpace(assistantResponse) == "" {
			assistantResponse = "I'm sorry, I don't understand?"
		}

		fallbackContent := util.TruncateForDiscord(formatPromptResponse(prompt, assistantResponse))
		_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Content: &fallbackContent,
		})
		if err != nil {
			fmt.Println("Error editing interaction response:", err)
			s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
				Content: "Something went wrong.",
			})
			return
		}
	}

	displayResponse := formatPromptResponse(prompt, assistantResponse)

	if util.TooLongForDiscord(displayResponse) {
		fileObj := util.HandleTooLongResponseWithFileName(displayResponse, "too-long.txt")
		fileMessage := formatLongResponsePreview(displayResponse)

		_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Content: &fileMessage,
			Files:   []*discordgo.File{fileObj},
		})
		if err != nil {
			fmt.Println("Error editing interaction response:", err)
			s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
				Content: "Something went wrong.",
			})
		}
	} else {
		_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
			Content: &displayResponse,
		})
		if err != nil {
			fmt.Println("Error editing interaction response:", err)
			s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
				Content: "Something went wrong.",
			})
		}
	}

	if responseMessageID == "" {
		responseMessage = getInteractionResponseMessageWithRetry(s, i)
		if responseMessage != nil && responseMessage.ID != "" {
			threadID = responseMessage.ID
			responseMessageID = responseMessage.ID
		}
	}

	err = persistance.SaveConversationMessage(persistance.ConversationMessage{
		ThreadId:    threadID,
		ChannelId:   i.Interaction.ChannelID,
		GuildId:     i.Interaction.GuildID,
		CommandName: "bot",
		Role:        "user",
		Content:     prompt,
	})
	if err != nil {
		fmt.Println("Error saving conversation user message:", err)
	}

	err = persistance.SaveConversationMessage(persistance.ConversationMessage{
		ThreadId:    threadID,
		MessageId:   responseMessageID,
		ChannelId:   i.Interaction.ChannelID,
		GuildId:     i.Interaction.GuildID,
		CommandName: "bot",
		Role:        "assistant",
		Content:     assistantResponse,
	})
	if err != nil {
		fmt.Println("Error saving conversation assistant message:", err)
	}
}

func (b *Bot) HelpString() string {
	return "The `/bot` command streams the response as it is generated. Reply to a `/bot` message to continue the same conversation thread. While one response is in progress, additional thread replies are temporarily blocked."
}
