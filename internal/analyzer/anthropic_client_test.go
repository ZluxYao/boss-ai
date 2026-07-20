package analyzer

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAnthropicClientRequestAndResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/v1/messages" || request.Header.Get("x-api-key") != "secret" || request.Header.Get("anthropic-version") != "2023-06-01" {
			t.Fatalf("unexpected request: %s headers=%v", request.URL.Path, request.Header)
		}
		var body struct {
			Model     string             `json:"model"`
			MaxTokens int                `json:"max_tokens"`
			System    string             `json:"system"`
			Messages  []anthropicMessage `json:"messages"`
		}
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Model != "claude-test" || body.MaxTokens != 1800 || body.System != "system" || len(body.Messages) != 1 || body.Messages[0].Content != "hello" {
			t.Fatalf("unexpected body: %#v", body)
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"content":[{"type":"text","text":"OK"}]}`))
	}))
	defer server.Close()

	client := newAnthropicClient(Config{BaseURL: server.URL, APIKey: "secret", Model: "claude-test"})
	response, err := client.Generate(context.Background(), []chatMessage{{Role: "system", Content: "system"}, {Role: "user", Content: "hello"}})
	if err != nil || response != "OK" {
		t.Fatalf("response=%q err=%v", response, err)
	}
}

func TestAnthropicClientError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusUnauthorized)
		_, _ = writer.Write([]byte(`{"error":{"message":"invalid key"}}`))
	}))
	defer server.Close()
	client := newAnthropicClient(Config{BaseURL: server.URL, Model: "claude-test"})
	_, err := client.Generate(context.Background(), []chatMessage{{Role: "user", Content: "hello"}})
	if err == nil || !strings.Contains(err.Error(), "invalid key") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAnthropicMessagesURL(t *testing.T) {
	values := map[string]string{
		"":                          "https://api.anthropic.com/v1/messages",
		"https://example.com":       "https://example.com/v1/messages",
		"https://example.com/v1":    "https://example.com/v1/messages",
		"https://example.com/proxy": "https://example.com/proxy/v1/messages",
	}
	for input, expected := range values {
		if actual := anthropicMessagesURL(input); actual != expected {
			t.Fatalf("anthropicMessagesURL(%q)=%q expected=%q", input, actual, expected)
		}
	}
}
