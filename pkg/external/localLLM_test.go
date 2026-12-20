package external

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"main/pkg/persistance"
	attribute "main/pkg/persistance/eums"
	"main/pkg/util"
)

// The bot's SQLite pool is process-wide. Keep it off the developer's database.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "bot-person-external-")
	if err != nil {
		panic(err)
	}
	if err := os.Setenv("DB_PATH", filepath.Join(dir, "test.sqlite")); err != nil {
		panic(err)
	}
	code := m.Run()
	if err := persistance.GetDB().Close(); err != nil {
		panic(err)
	}
	if err := os.RemoveAll(dir); err != nil {
		panic(err)
	}
	os.Exit(code)
}

func TestLocalPrompt(t *testing.T) {
	t.Setenv("LOCAL_LLM_CHAT_COMPLETIONS_ENDPOINT", "http://local.test/chat")
	util.ReadEnv(false)
	if err := persistance.SetUserAttribute("user1", attribute.BOT_PREPROMPT, "Custom prompt"); err != nil {
		t.Fatal(err)
	}
	previous := llmHTTPClient
	t.Cleanup(func() { llmHTTPClient = previous })
	want := "Custom prompt"
	llmHTTPClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		defer req.Body.Close()
		var body struct{ Messages []OpenAIGPTMessage }
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if len(body.Messages) != 2 || body.Messages[0].Role != "system" || body.Messages[0].Content != want || body.Messages[1].Content != "hello" {
			t.Fatalf("unexpected request: %+v", body)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"hi"}}]}`))}, nil
	})}
	if got, err := StreamLocalLLMResponse("hello", "user1", nil); err != nil || got != "hi" {
		t.Fatalf("stream: %q %v", got, err)
	}
	if got := GetLocalLLMResponse("hello", "user1"); got != "hi" {
		t.Fatalf("completion: %q", got)
	}
	want = defaultLocalPrompt
	if got := GetLocalLLMResponse("hello", "user2"); got != "hi" {
		t.Fatalf("default prompt: %q", got)
	}
}
