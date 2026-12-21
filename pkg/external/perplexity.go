package external

import (
	"bytes"
	"encoding/json"
	"fmt"
	"main/pkg/util"
	"net/http"
	"time"
)

var perplexityClient = &http.Client{Timeout: 90 * time.Second}

func GetPerplexityResponse(query string) (PerplexityResponse, error) {
	body, err := json.Marshal(PerplexityRequest{
		Model: "sonar",
		Messages: []PerplexityMessage{
			{Role: "system", Content: "Please keep responses concise and to the point. Do not include any additional information or commentary."},
			{Role: "user", Content: query},
		},
	})
	if err != nil {
		return PerplexityResponse{}, err
	}

	req, err := http.NewRequest(http.MethodPost, "https://api.perplexity.ai/chat/completions", bytes.NewReader(body))
	if err != nil {
		return PerplexityResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+util.GetPerplexityAPIKey())

	resp, err := perplexityClient.Do(req)
	if err != nil {
		return PerplexityResponse{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return PerplexityResponse{}, fmt.Errorf("perplexity returned status %d", resp.StatusCode)
	}
	var result PerplexityResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return PerplexityResponse{}, err
	}
	return result, nil
}
