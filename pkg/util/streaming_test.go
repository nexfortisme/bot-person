package util

import (
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/bwmarrin/discordgo"
)

func TestDiscordLimits(t *testing.T) {
	for _, content := range []string{strings.Repeat("界", 2000), strings.Repeat("😀", 1000)} {
		if TooLongForDiscord(content) || TruncateForDiscord(content) != content {
			t.Error("truncated a message within the limit")
		}
		if !TooLongForDiscord(content + "a") {
			t.Error("missed a message over the limit")
		}
		for _, suffix := range []string{"", " [generating]", "🌏"} {
			got := AppendSuffixWithinDiscordLimit(content+"more", suffix)
			if !utf8.ValidString(got) || len(utf16.Encode([]rune(got))) > 2000 || !strings.HasSuffix(got, "..."+suffix) {
				t.Errorf("incorrect preview for suffix %q", suffix)
			}
		}
	}
}

func TestInteractionUserID(t *testing.T) {
	i := &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{User: &discordgo.User{ID: "dm"}}}
	if InteractionUserID(i) != "dm" {
		t.Error("did not resolve DM user")
	}
	i.Member = &discordgo.Member{User: &discordgo.User{ID: "guild"}}
	if InteractionUserID(i) != "guild" {
		t.Error("did not resolve guild user")
	}
}
