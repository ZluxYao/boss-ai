package analyzer

import "testing"

func TestDecodeJSON(t *testing.T) {
	var result Result
	input := "```json\n{\"score\":82,\"summary\":\"匹配\",\"strengths\":[\"Go\"],\"risks\":[],\"evidence\":[\"熟悉 Go\"]}\n```"
	if err := decodeJSON(input, &result); err != nil {
		t.Fatal(err)
	}
	if result.Score != 82 || len(result.Evidence) != 1 {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestNormalizeOpenAIBaseURL(t *testing.T) {
	if got := normalizeOpenAIBaseURL("https://ztoken.zlux.top"); got != "https://ztoken.zlux.top/v1" {
		t.Fatalf("base URL = %q", got)
	}
	if got := normalizeOpenAIBaseURL("https://example.com/openai/v1/"); got != "https://example.com/openai/v1" {
		t.Fatalf("custom base URL = %q", got)
	}
}
