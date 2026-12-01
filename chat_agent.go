package main

import (
	"context"
	"errors"

	"github.com/openai/openai-go/v3"
)

type chatCompletionsAgent struct {
	client openai.Client
	model  string
}

func (a *chatCompletionsAgent) HandlePrompt(ctx context.Context, prompt string) (string, error) {
	resp, err := a.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model:    a.model,
		Messages: []openai.ChatCompletionMessageParamUnion{openai.UserMessage(prompt)},
	})
	if err != nil {
		return "", wrapAPIError("create chat completion", err)
	}
	if len(resp.Choices) == 0 {
		return "", errors.New("create chat completion: no choices in response")
	}
	return resp.Choices[0].Message.Content, nil
}
