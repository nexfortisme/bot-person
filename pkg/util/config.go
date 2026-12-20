package util

import (
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/joho/godotenv"
)

var (
	open_ai_api_key                     string
	openrouter_api_key                  string
	discord_api_key                     string
	dev_discord_api_key                 string
	elevenlabs_api_key                  string
	perplexity_api_key                  string
	bot_open_ai_model                   string
	open_ai_model                       string
	image_generation_model              string
	local_llm_model                     string
	retort_machine_model                string
	local_llm_chat_completions_endpoint string
	admins                              []string

	modelMu sync.RWMutex

	// Used when a key is removed from the mounted file during a reload.
	startupModels map[string]string
)

const (
	defaultLocalLLMModel                   = "gemma4:12b"
	defaultRetortMachineModel              = "google/gemma-4-31b-it"
	defaultLocalLLMChatCompletionsEndpoint = "http://localhost:11434/v1/chat/completions"
)

func ReadEnv(useEnvFile bool) {

	if useEnvFile {
		startupModels = make(map[string]string)
		for _, key := range []string{"BOT_OPEN_AI_MODEL", "OPEN_AI_MODEL", "IMAGE_GENERATION_MODEL",
			"LOCAL_LLM_MODEL", "RETORT_MACHINE_MODEL", "LOCAL_LLM_CHAT_COMPLETIONS_ENDPOINT"} {
			startupModels[key] = os.Getenv(key)
		}
		if err := godotenv.Overload(".env"); err != nil {
			log.Fatalf("Error loading .env file: %v", err)
		}
		if endpoint := startupModels["LOCAL_LLM_CHAT_COMPLETIONS_ENDPOINT"]; endpoint != "" {
			os.Setenv("LOCAL_LLM_CHAT_COMPLETIONS_ENDPOINT", endpoint)
		}
	}

	open_ai_api_key = os.Getenv("OPEN_AI_API_KEY")
	openrouter_api_key = os.Getenv("OPENROUTER_API_KEY")
	discord_api_key = os.Getenv("DISCORD_API_KEY")
	dev_discord_api_key = os.Getenv("DEV_DISCORD_API_KEY")
	elevenlabs_api_key = os.Getenv("ELEVEN_LABS_API_KEY")
	perplexity_api_key = os.Getenv("PERPLEXITY_API_KEY")
	bot_open_ai_model = envOrDefault("BOT_OPEN_AI_MODEL", os.Getenv("OPEN_AI_MODEL"))
	open_ai_model = os.Getenv("OPEN_AI_MODEL")
	image_generation_model = os.Getenv("IMAGE_GENERATION_MODEL")
	local_llm_model = envOrDefault("LOCAL_LLM_MODEL", defaultLocalLLMModel)
	retort_machine_model = envOrDefault("RETORT_MACHINE_MODEL", defaultRetortMachineModel)
	local_llm_chat_completions_endpoint = envOrDefault("LOCAL_LLM_CHAT_COMPLETIONS_ENDPOINT", defaultLocalLLMChatCompletionsEndpoint)
	admins = strings.Split(os.Getenv("ADMINS"), ",")
}

// ValidateConfig checks credentials and models used by registered commands.
func ValidateConfig(devMode bool) error {
	requiredVars := map[string]string{
		"OPENROUTER_API_KEY": openrouter_api_key,
		"OPEN_AI_MODEL":      open_ai_model,
		"PERPLEXITY_API_KEY": perplexity_api_key,
	}
	if devMode {
		requiredVars["DEV_DISCORD_API_KEY"] = dev_discord_api_key
	} else {
		requiredVars["DISCORD_API_KEY"] = discord_api_key
	}
	for name, value := range requiredVars {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("required environment variable %s is not set", name)
		}
	}
	return nil
}

func GetOpenAIKey() string {
	return open_ai_api_key
}

func GetOpenRouterAPIKey() string {
	return openrouter_api_key
}

func GetOpenAIModel() string {
	modelMu.RLock()
	defer modelMu.RUnlock()
	return open_ai_model
}

func GetImageGenerationModel() string {
	modelMu.RLock()
	defer modelMu.RUnlock()
	return image_generation_model
}

func GetPerplexityAPIKey() string {
	return perplexity_api_key
}

func GetDiscordKey() string {
	return discord_api_key
}

func GetDevDiscordKey() string {
	return dev_discord_api_key
}

func GetBotOpenAIModel() string {
	modelMu.RLock()
	defer modelMu.RUnlock()
	return bot_open_ai_model
}

func GetLocalLLMModel() string {
	modelMu.RLock()
	defer modelMu.RUnlock()
	return local_llm_model
}

func GetRetortMachineModel() string {
	modelMu.RLock()
	defer modelMu.RUnlock()
	return retort_machine_model
}

func GetLocalLLMChatCompletionsEndpoint() string {
	modelMu.RLock()
	defer modelMu.RUnlock()
	return local_llm_chat_completions_endpoint
}

// ReloadModelConfig re-reads model variables from the .env file (or environment).
// Safe to call from any goroutine. Does not affect API keys or Discord tokens.
func ReloadModelConfig(useEnvFile bool) {
	lookup := os.Getenv
	if useEnvFile {
		// Read only model values. Reloading must not overwrite credentials,
		// database paths or other environment variables in the running bot.
		values, err := godotenv.Read(".env")
		if err != nil {
			log.Printf("ReloadModelConfig: error loading .env file: %v", err)
			return
		}
		lookup = func(key string) string {
			if key == "LOCAL_LLM_CHAT_COMPLETIONS_ENDPOINT" && startupModels[key] != "" {
				return startupModels[key]
			}
			if value, ok := values[key]; ok {
				return value
			}
			return startupModels[key]
		}
	}
	newModel := strings.TrimSpace(lookup("OPEN_AI_MODEL"))
	if newModel == "" {
		log.Print("ReloadModelConfig: missing OPEN_AI_MODEL, keeping previous settings")
		return
	}
	newBot := valueOrDefault(lookup("BOT_OPEN_AI_MODEL"), newModel)
	newImage := lookup("IMAGE_GENERATION_MODEL")
	newLocalLLM := valueOrDefault(lookup("LOCAL_LLM_MODEL"), defaultLocalLLMModel)
	newRetortMachine := valueOrDefault(lookup("RETORT_MACHINE_MODEL"), defaultRetortMachineModel)
	newLocalLLMEndpoint := valueOrDefault(lookup("LOCAL_LLM_CHAT_COMPLETIONS_ENDPOINT"), defaultLocalLLMChatCompletionsEndpoint)

	modelMu.Lock()
	changed := bot_open_ai_model != newBot ||
		open_ai_model != newModel ||
		image_generation_model != newImage ||
		local_llm_model != newLocalLLM ||
		retort_machine_model != newRetortMachine ||
		local_llm_chat_completions_endpoint != newLocalLLMEndpoint
	bot_open_ai_model = newBot
	open_ai_model = newModel
	image_generation_model = newImage
	local_llm_model = newLocalLLM
	retort_machine_model = newRetortMachine
	local_llm_chat_completions_endpoint = newLocalLLMEndpoint
	modelMu.Unlock()

	if changed {
		log.Printf(
			"ReloadModelConfig: models updated — bot=%s, chat=%s, image=%s, local_llm=%s, retort_machine=%s, local_llm_endpoint=%s",
			newBot, newModel, newImage, newLocalLLM, newRetortMachine, newLocalLLMEndpoint,
		)
	}
}

func envOrDefault(key, fallback string) string {
	return valueOrDefault(os.Getenv(key), fallback)
}

func valueOrDefault(value, fallback string) string {
	if value = strings.TrimSpace(value); value != "" {
		return value
	}
	return fallback
}

func GetElevenLabsKey() string {
	return elevenlabs_api_key
}

func UserIsAdmin(userId string) bool {
	for _, admin := range admins {
		if userId != "" && strings.TrimSpace(admin) == userId {
			return true
		}
	}
	return false
}
