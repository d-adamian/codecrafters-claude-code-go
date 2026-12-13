package main

import (
	"context"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

type LlmCaller struct {
	client *openai.Client
	model  string
}

func NewLlmCaller(apiKey, baseUrl, model string) *LlmCaller {
	client := openai.NewClient(option.WithAPIKey(apiKey), option.WithBaseURL(baseUrl))
	return &LlmCaller{model: model, client: &client}
}

func (l *LlmCaller) Call(
	messages []openai.ChatCompletionMessageParamUnion, tools []openai.ChatCompletionToolUnionParam,
) (*openai.ChatCompletion, error) {
	params := openai.ChatCompletionNewParams{
		Model:    l.model,
		Messages: messages,
		Tools:    tools,
	}

	ctx := context.Background()
	return l.client.Chat.Completions.New(ctx, params)
}
