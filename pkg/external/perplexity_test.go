package external

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestPerplexityRequest(t *testing.T) {
	const query = "line 1\n\"quoted\" path C:\\file"
	old := perplexityClient
	t.Cleanup(func() { perplexityClient = old })
	status := http.StatusOK
	perplexityClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		defer req.Body.Close()
		var payload PerplexityRequest
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if len(payload.Messages) != 2 || payload.Messages[1].Role != "user" || payload.Messages[1].Content != query {
			t.Fatalf("incorrect messages: %+v", payload.Messages)
		}
		return &http.Response{
			StatusCode: status,
			Body:       io.NopCloser(strings.NewReader(`{"choices":[{"message":{"content":"hello"}}]}`)),
		}, nil
	})}
	result, err := GetPerplexityResponse(query)
	if err != nil || len(result.Choices) != 1 || result.Choices[0].Message.Content != "hello" {
		t.Fatalf("unexpected search response: %+v, %v", result, err)
	}
	status = http.StatusTooManyRequests
	if _, err := GetPerplexityResponse(query); err == nil {
		t.Fatal("accepted error status")
	}
}
