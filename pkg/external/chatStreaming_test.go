package external

import (
	"strings"
	"testing"
)

func TestStreamPreservesWhitespace(t *testing.T) {
	input := "data: {\"choices\":[{\"text\":\"A\"}]}\n\ndata: {\"choices\":[{\"text\":\" \\n\"}]}\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"B\"}}]}\n\ndata: [DONE]\n"
	var deltas strings.Builder
	result, err := parseStreamChatCompletionsResponse(strings.NewReader(input), func(delta string) { deltas.WriteString(delta) })
	if err != nil || result != "A \nB" || deltas.String() != result {
		t.Fatalf("got %q, deltas %q, error %v", result, deltas.String(), err)
	}
}

func TestStreamJSONFallback(t *testing.T) {
	input := `{"choices":[{"message":{"content":[{"text":"one "},{"text":"two"}]}}]}`
	result, err := parseStreamChatCompletionsResponse(strings.NewReader(input), nil)
	if err != nil || result != "one two" {
		t.Fatalf("got %q, error %v", result, err)
	}
	for _, prefix := range []string{"", "data: "} {
		_, err := parseStreamChatCompletionsResponse(strings.NewReader(prefix+`{"error":{"code":429,"message":"rate limited"}}`), nil)
		if err == nil || !strings.Contains(err.Error(), "rate limited") {
			t.Errorf("missing API error, got %v", err)
		}
	}
}
