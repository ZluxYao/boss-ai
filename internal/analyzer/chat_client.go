package analyzer

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

type chatMessage struct {
	Role    string
	Content string
}

type chatClient interface {
	Generate(context.Context, []chatMessage) (string, error)
}

type einoChatClient struct{ model model.BaseChatModel }

func (client *einoChatClient) Generate(ctx context.Context, messages []chatMessage) (string, error) {
	converted := make([]*schema.Message, 0, len(messages))
	for _, message := range messages {
		switch message.Role {
		case "system":
			converted = append(converted, schema.SystemMessage(message.Content))
		case "assistant":
			converted = append(converted, schema.AssistantMessage(message.Content, nil))
		default:
			converted = append(converted, schema.UserMessage(message.Content))
		}
	}
	response, err := client.model.Generate(ctx, converted)
	if err != nil {
		return "", err
	}
	return response.Content, nil
}

func newChatClient(ctx context.Context, config Config) (chatClient, error) {
	if config.Model == "" {
		return nil, errors.New("未配置模型名称")
	}
	switch config.Provider {
	case "openai":
		apiKey := config.APIKey
		if apiKey == "" {
			apiKey = "local"
		}
		chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
			APIKey: apiKey, Model: config.Model, BaseURL: normalizeOpenAIBaseURL(config.BaseURL), Timeout: 90 * time.Second,
		})
		if err != nil {
			return nil, err
		}
		return &einoChatClient{model: chatModel}, nil
	case "anthropic":
		return newAnthropicClient(config), nil
	default:
		return nil, fmt.Errorf("不支持的模型供应商: %s", config.Provider)
	}
}

func normalizeOpenAIBaseURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return raw
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return raw
	}
	if parsed.Path == "" || parsed.Path == "/" {
		parsed.Path = "/v1"
	}
	return strings.TrimRight(parsed.String(), "/")
}
