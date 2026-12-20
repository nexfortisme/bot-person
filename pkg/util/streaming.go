package util

import (
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

const (
	discordMessageCharLimit = 2000
	streamEditInterval      = 750 * time.Millisecond
	streamMinCharDelta      = 24
)

var threadResponseState = struct {
	lock     sync.Mutex
	inFlight map[string]struct{}
}{
	inFlight: make(map[string]struct{}),
}

func TryStartThreadResponse(threadID string) bool {
	normalizedThreadID := strings.TrimSpace(threadID)
	if normalizedThreadID == "" {
		return false
	}

	threadResponseState.lock.Lock()
	defer threadResponseState.lock.Unlock()

	if _, exists := threadResponseState.inFlight[normalizedThreadID]; exists {
		return false
	}

	threadResponseState.inFlight[normalizedThreadID] = struct{}{}
	return true
}

func FinishThreadResponse(threadID string) {
	normalizedThreadID := strings.TrimSpace(threadID)
	if normalizedThreadID == "" {
		return
	}

	threadResponseState.lock.Lock()
	delete(threadResponseState.inFlight, normalizedThreadID)
	threadResponseState.lock.Unlock()
}

// Count UTF-16 units while slicing only at UTF-8 character boundaries.
func discordPrefix(content string, limit int) string {
	if len(content) <= limit {
		return content
	}
	for index, r := range content {
		limit -= utf16.RuneLen(r)
		if limit < 0 {
			return content[:index]
		}
	}
	return content
}

func TooLongForDiscord(content string) bool {
	return len(discordPrefix(content, discordMessageCharLimit)) < len(content)
}

func TruncateForDiscord(content string) string {
	return AppendSuffixWithinDiscordLimit(content, "")
}

func AppendSuffixWithinDiscordLimit(content, suffix string) string {
	budget := discordMessageCharLimit
	for _, r := range suffix {
		budget -= utf16.RuneLen(r)
		if budget <= 0 {
			return TruncateForDiscord(suffix)
		}
	}
	prefix := discordPrefix(content, budget)
	if len(prefix) < len(content) && budget > 3 {
		prefix = discordPrefix(prefix, budget-3) + "..."
	}
	return prefix + suffix
}

func StreamResponseWithThrottledEdits(
	initialDisplay string,
	formatDisplay func(assistantResponse string) string,
	streamFn func(onDelta func(string)) (string, error),
	editFn func(content string) error,
) (string, error) {
	lastPublished := TruncateForDiscord(initialDisplay)
	lastPublishTime := time.Now()
	partialResponse := strings.Builder{}

	assistantResponse, streamErr := streamFn(func(delta string) {
		if delta == "" {
			return
		}

		partialResponse.WriteString(delta)
		candidate := TruncateForDiscord(formatDisplay(partialResponse.String()))
		if candidate == lastPublished {
			return
		}

		now := time.Now()
		charDelta := len(candidate) - len(lastPublished)
		if charDelta < 0 {
			charDelta = -charDelta
		}
		if now.Sub(lastPublishTime) < streamEditInterval && charDelta < streamMinCharDelta {
			return
		}

		if err := editFn(candidate); err == nil {
			lastPublished = candidate
			lastPublishTime = now
		}
	})

	if strings.TrimSpace(assistantResponse) == "" {
		assistantResponse = partialResponse.String()
	}

	finalDisplay := TruncateForDiscord(formatDisplay(assistantResponse))
	if finalDisplay != lastPublished {
		_ = editFn(finalDisplay)
	}

	return assistantResponse, streamErr
}
