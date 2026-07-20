package analyzer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type anthropicClient struct {
	apiKey   string
	model    string
	endpoint string
	client   *http.Client
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func newAnthropicClient(config Config) *anthropicClient {
	return &anthropicClient{
		apiKey: config.APIKey, model: config.Model, endpoint: anthropicMessagesURL(config.BaseURL),
		client: &http.Client{Timeout: 90 * time.Second},
	}
}

func (client *anthropicClient) Generate(ctx context.Context, messages []chatMessage) (string, error) {
	var system string
	converted := make([]anthropicMessage, 0, len(messages))
	for _, message := range messages {
		if message.Role == "system" {
			system = message.Content
			continue
		}
		role := message.Role
		if role != "assistant" {
			role = "user"
		}
		converted = append(converted, anthropicMessage{Role: role, Content: message.Content})
	}
	body, err := json.Marshal(map[string]any{"model": client.model, "max_tokens": 1800, "system": system, "messages": converted})
	if err != nil {
		return "", err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("x-api-key", client.apiKey)
	request.Header.Set("anthropic-version", "2023-06-01")
	response, err := client.client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		return "", err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", anthropicHTTPError(response.StatusCode, responseBody)
	}
	var decoded struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(responseBody, &decoded); err != nil {
		return "", err
	}
	var parts []string
	for _, content := range decoded.Content {
		if content.Type == "text" && content.Text != "" {
			parts = append(parts, content.Text)
		}
	}
	return strings.Join(parts, "\n"), nil
}

func anthropicMessagesURL(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return "https://api.anthropic.com/v1/messages"
	}
	parsed, err := url.Parse(strings.TrimRight(strings.TrimSpace(raw), "/"))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return strings.TrimRight(raw, "/") + "/v1/messages"
	}
	switch {
	case strings.HasSuffix(parsed.Path, "/v1/messages"):
	case strings.HasSuffix(parsed.Path, "/v1"):
		parsed.Path += "/messages"
	default:
		parsed.Path = strings.TrimRight(parsed.Path, "/") + "/v1/messages"
	}
	return parsed.String()
}

func anthropicHTTPError(status int, body []byte) error {
	var decoded struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &decoded) == nil && decoded.Error.Message != "" {
		return fmt.Errorf("Anthropic HTTP %d: %s", status, decoded.Error.Message)
	}
	message := strings.TrimSpace(string(body))
	if len(message) > 300 {
		message = message[:300]
	}
	return fmt.Errorf("Anthropic HTTP %d: %s", status, message)
}
