package util

import (
	"os"
	"strings"
	"testing"
)

func TestValidateConfig(t *testing.T) {
	t.Cleanup(func() { ReadEnv(false) })
	for _, key := range []string{"OPENROUTER_API_KEY", "OPEN_AI_MODEL", "PERPLEXITY_API_KEY", "DEV_DISCORD_API_KEY"} {
		t.Setenv(key, "configured")
	}
	t.Setenv("DISCORD_API_KEY", "")
	t.Setenv("IMAGE_GENERATION_MODEL", "")
	t.Setenv("OPEN_AI_API_KEY", "")
	t.Setenv("BOT_OPEN_AI_MODEL", "")
	t.Setenv("RETORT_MACHINE_MODEL", "")
	t.Setenv("ADMINS", "123, 456")
	ReadEnv(false)
	if err := ValidateConfig(true); err != nil {
		t.Fatal(err)
	}
	if err := ValidateConfig(false); err == nil || !strings.Contains(err.Error(), "DISCORD_API_KEY") {
		t.Fatalf("missing production token: %v", err)
	}
	if GetRetortMachineModel() != "google/gemma-4-31b-it" {
		t.Error("missing OpenRouter retort default")
	}
	if !UserIsAdmin("456") || UserIsAdmin("") {
		t.Error("invalid administrator list handling")
	}
	t.Setenv("DISCORD_API_KEY", "configured")
	t.Setenv("DEV_DISCORD_API_KEY", "")
	ReadEnv(false)
	if err := ValidateConfig(false); err != nil {
		t.Fatal(err)
	}
	if err := ValidateConfig(true); err == nil || !strings.Contains(err.Error(), "DEV_DISCORD_API_KEY") {
		t.Fatalf("missing dev token: %v", err)
	}
}

func TestReloadModelConfig(t *testing.T) {
	t.Cleanup(func() { ReadEnv(false) })
	t.Chdir(t.TempDir())
	t.Setenv("LOCAL_LLM_CHAT_COMPLETIONS_ENDPOINT", "http://container")
	t.Setenv("OPEN_AI_MODEL", "")
	t.Setenv("LOCAL_LLM_MODEL", "")
	t.Setenv("DISCORD_API_KEY", "original")
	write := func(contents string) {
		t.Helper()
		if err := os.WriteFile(".env", []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("OPEN_AI_MODEL=old\nLOCAL_LLM_MODEL=custom\nLOCAL_LLM_CHAT_COMPLETIONS_ENDPOINT=http://localhost")
	ReadEnv(true)
	write("OPEN_AI_MODEL=next\nDISCORD_API_KEY=replaced\nLOCAL_LLM_CHAT_COMPLETIONS_ENDPOINT=http://other")
	ReloadModelConfig(true)
	if GetOpenAIModel() != "next" || GetLocalLLMModel() != defaultLocalLLMModel || GetLocalLLMChatCompletionsEndpoint() != "http://container" {
		t.Fatal("reload did not apply changes, restore defaults or preserve the container endpoint")
	}
	if os.Getenv("DISCORD_API_KEY") != "original" {
		t.Fatal("model reload changed the Discord token")
	}
	write("OPEN_AI_MODEL=\nLOCAL_LLM_MODEL=unwanted")
	ReloadModelConfig(true)
	if GetOpenAIModel() != "next" || GetLocalLLMModel() != defaultLocalLLMModel {
		t.Fatal("partial configuration replaced the last working settings")
	}
}
