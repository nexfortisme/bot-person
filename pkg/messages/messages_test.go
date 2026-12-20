package messages

import (
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestParseAddTokens(t *testing.T) {
	for _, content := range []string{"!addTokens <@123> 4", "!addTokens   <@!123>  4"} {
		if id, amount, ok := parseAddTokens(content); !ok || id != "123" || amount != 4 {
			t.Errorf("%q parsed as %q, %d, %v", content, id, amount, ok)
		}
	}
	for _, content := range []string{"!addTokens  1", "!addTokens x 1", "!addTokens <@1> -1", "!addTokens <@1> 0", "!addTokens <@1> 9999999999999999999999999"} {
		if _, _, ok := parseAddTokens(content); ok {
			t.Errorf("accepted %q", content)
		}
	}
}

func TestModelMentionPreservesFormatting(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"@Claude explain:\n    print(1)\n    print(2)", "explain:\n    print(1)\n    print(2)"},
		{"Hello,@claude how are you?", "Hello, how are you?"},
		{"hello @claude world", "hello world"},
	} {
		command, prompt, ok := detectModelMention(tc.input)
		if !ok || command != "bot-claude" || prompt != tc.want {
			t.Errorf("%q yielded %q and %q", tc.input, command, prompt)
		}
	}
	if got := stripModelMentions("x\n    y  z"); got != "x\n    y  z" {
		t.Errorf("threaded reply lost whitespace: %q", got)
	}
	if _, _, ok := detectModelMention("mail@example.org or test@claude.com"); ok {
		t.Error("email address treated as a mention")
	}
}

func TestIgnoreIncompleteMessagesAndForeignImageReplies(t *testing.T) {
	session := &discordgo.Session{State: discordgo.NewState()}
	ParseMessage(session, nil)
	session.State.User = &discordgo.User{ID: "this-bot"}
	ParseMessage(session, &discordgo.MessageCreate{Message: &discordgo.Message{}})
	// A reply intended for another app must never reach the paid image path.
	msg := &discordgo.MessageCreate{Message: &discordgo.Message{
		Author:  &discordgo.User{ID: "user"},
		Content: "Please edit this",
		ReferencedMessage: &discordgo.Message{
			Author:      &discordgo.User{ID: "other-bot"},
			Interaction: &discordgo.MessageInteraction{Name: "image"},
		},
	}}
	ParseMessage(session, msg)
}
