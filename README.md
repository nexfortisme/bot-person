[![Discord](https://img.shields.io/badge/Discord-7289DA?style=for-the-badge&logo=discord&logoColor=white)](https://discord.gg/MtEG5zMtUR)

## What is Bot Person

Bot Person is a feature-rich Discord bot originally developed by [AltarCrystal](https://github.com/AltarCrystal) and continued by [nexfortisme](https://github.com/nexfortisme). The bot integrates AI models for chat, image generation, and video generation alongside an economy system built around tokens.

## Features

- **AI Chat**: Chat with a local Gemma model, or through OpenRouter for GPT, Gemini, Muse, Claude, Grok, and IBM Granite
- **Image Generation**: Create images with GPT Image 2.6 Sunburst through OpenRouter
- **Video Generation**: Sora support is currently disabled
- **Token Economy**: Earn and spend tokens through daily bonuses and commands
- **Statistics Tracking**: Monitor your usage and daily bonus streaks
- **Search**: Search the web via Perplexity directly from Discord

## Commands

### AI & Generation
- `/bot` - Sarcastic chat with the local Gemma model
- `/bot-gpt` - Chat with the configured OpenRouter model, with optional web search
- `/bot-gemini` - Chat with Gemini, with optional web search. Also responds to `@gemini`
- `/bot-muse` - Chat with Muse. Also responds to `@muse`
- `/bot-claude` - Chat with Claude, with optional web search. Also responds to `@claude`
- `/bot-grok` - Chat with Grok, with optional web search. Also responds to `@grok`
- `/bot-bob` - Chat with IBM Granite. Also responds to `@bob`
- `/image` - Generate images with GPT Image 2.6 Sunburst
- `/slop` - Sora video generation is currently disabled in the command registry.

### Economy & Rewards
- `/balance` - Check your current token balance
- `/send` - Send tokens to another user
- `/bonus` - Claim your daily token bonus; includes a streak system with Save/Reset streak buttons
- `/burn` - Burn tokens

### Statistics & Information
- `/my-stats` - View your personal statistics
- `/bot-stats` - View bot-wide statistics
- `/about` - Learn about the bot
- `/help` - Get help with commands
- `/search` - Search for information via Perplexity

### Utility
- `/invite` - Get the bot's invite link
- `/donations` - See who has contributed to keeping the bot running
- `/broken` - Get information on how to report a bug or issue
- `/set` - Configure bot settings

## Setup

Copy `example.env` to `.env` and fill in the required values:

```
OPEN_AI_API_KEY=        # Optional, used only by the disabled /slop command
OPENROUTER_API_KEY=     # OpenRouter API key for chat and image generation
DISCORD_API_KEY=        # Discord bot token
DEV_DISCORD_API_KEY=    # Discord bot token for dev mode
MESSAGE_CONTENT_INTENT=false
PERPLEXITY_API_KEY=     # Perplexity API key (for /search)

BOT_OPEN_AI_MODEL=      # Optional legacy override, defaults to OPEN_AI_MODEL
OPEN_AI_MODEL=          # OpenRouter model slug used by /bot-gpt
IMAGE_GENERATION_MODEL= # Defaults to openai/gpt-image-2.6-sunburst

ADMINS=                 # Comma-separated list of admin user IDs
```

`/bot` and bot mentions use the local LLM (`LOCAL_LLM_MODEL` at `LOCAL_LLM_CHAT_COMPLETIONS_ENDPOINT`). The other chat commands and image generation go through OpenRouter.

To handle plain-text model mentions such as `@claude` and commands such as `!addTokens` in server messages, enable **Message Content Intent** for the bot in the Discord Developer Portal, set `MESSAGE_CONTENT_INTENT=true` in `.env`, and restart the bot. Leave it off for installations that only use slash commands.

## Running

```bash
# Normal mode
go run main.go

# Dev mode (uses DEV_DISCORD_API_KEY)
go run main.go -dev

# Remove registered slash commands on startup
go run main.go -removeCommands
```

Or use the provided `Dockerfile` to run the bot in a container:

```bash
# macOS / Windows (Docker Desktop) — /bot reaches Ollama via host.docker.internal
docker compose up -d --build

# Native Linux — uses host networking so /bot reaches Ollama on localhost
docker compose -f docker-compose.yml -f docker-compose.linux.yml up -d --build
```

## Support & Development

This bot is actively maintained and improved. For support, join our [Discord server](https://discord.gg/MtEG5zMtUR) or open an issue on [GitHub](https://github.com/nexfortisme/bot-person/issues).

## Contributing

Contributions are welcome! Feel free to submit issues and pull requests to help improve the bot.

## License

This project is licensed under the MIT License - see the LICENSE file for details.
