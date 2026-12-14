package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/openai/openai-go/v3"
)

type chatCompletionsAgent struct {
	client openai.Client
	model  string
}

func (a *chatCompletionsAgent) Respond(ctx context.Context, history []Message) (string, error) {
	messages, err := toChatMessages(history)
	if err != nil {
		return "", err
	}
	resp, err := a.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model:    a.model,
		Messages: messages,
	})
	if err != nil {
		return "", wrapAPIError("create chat completion", err)
	}
	if len(resp.Choices) == 0 {
		return "", errors.New("create chat completion: no choices in response")
	}
	return resp.Choices[0].Message.Content, nil
}

func toChatMessages(history []Message) ([]openai.ChatCompletionMessageParamUnion, error) {
	messages := make([]openai.ChatCompletionMessageParamUnion, 0, len(history))
	for _, m := range history {
		switch m.Role {
		case RoleUser:
			messages = append(messages, openai.UserMessage(m.Content))
		case RoleAssistant:
			messages = append(messages, openai.AssistantMessage(m.Content))
		default:
			return nil, fmt.Errorf("unknown message role %q", m.Role)
		}
	}
	return messages, nil
}
