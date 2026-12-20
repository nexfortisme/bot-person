package commands

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestTokenOptions(t *testing.T) {
	for _, cmd := range []*discordgo.ApplicationCommand{(&Burn{}).ApplicationCommand(), (&Send{}).ApplicationCommand()} {
		data := discordgo.ApplicationCommandInteractionData{}
		for _, opt := range cmd.Options {
			if opt.Name == "amount" {
				if opt.Type != discordgo.ApplicationCommandOptionInteger || opt.MinValue == nil || *opt.MinValue != 1 || !opt.Required {
					t.Fatalf("%s invalid option: %+v", cmd.Name, opt)
				}
				data.Options = append(data.Options, &discordgo.ApplicationCommandInteractionDataOption{
					Type: opt.Type, Name: opt.Name, Value: 3.0,
				})
			}
		}
		if tokenAmount(data) != 3 {
			t.Errorf("%s did not parse amount", cmd.Name)
		}
	}
	for _, value := range []any{nil, "3", -1.0, 0.0, 1.5} {
		data := discordgo.ApplicationCommandInteractionData{Options: []*discordgo.ApplicationCommandInteractionDataOption{
			{Name: "amount", Type: discordgo.ApplicationCommandOptionInteger, Value: value},
		}}
		if tokenAmount(data) != 0 {
			t.Errorf("accepted invalid amount %v", value)
		}
	}
}

func TestLinkCitations(t *testing.T) {
	got := linkCitations("A[1] B[2] A[1] C[3]", []string{"https://a", "https://b"})
	if want := "A[[1]](https://a) B[[2]](https://b) A[[1]](https://a) C[3]"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

type inviteTransport struct {
	t        *testing.T
	requests int
}

func (tr *inviteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	tr.requests++
	defer req.Body.Close()
	var payload struct{ Data struct{ Content string } }
	if req.Method != http.MethodPost {
		tr.t.Fatalf("unexpected %s request", req.Method)
	}
	if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
		tr.t.Fatal(err)
	}
	if !strings.Contains(payload.Data.Content, "https://discord.com/oauth2/authorize?client_id=123&") {
		tr.t.Errorf("bad invite %q", payload.Data.Content)
	}
	return &http.Response{StatusCode: http.StatusNoContent, Body: io.NopCloser(strings.NewReader(""))}, nil
}

func TestInviteUsesCurrentApplication(t *testing.T) {
	session, err := discordgo.New("Bot test")
	if err != nil {
		t.Fatal(err)
	}
	transport := &inviteTransport{t: t}
	session.Client = &http.Client{Transport: transport}
	(&Invite{}).Execute(session, &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{AppID: "123", ID: "456", Token: "test"}})
	if transport.requests != 1 {
		t.Fatalf("got %d requests", transport.requests)
	}
}
