package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
)

type openAIAgent struct {
	client openai.Client
	model  string
}

func (a *openAIAgent) Respond(ctx context.Context, history []Message) (string, error) {
	input, err := toResponseInput(history)
	if err != nil {
		return "", err
	}
	resp, err := a.client.Responses.New(ctx, responses.ResponseNewParams{
		Model: a.model,
		Input: responses.ResponseNewParamsInputUnion{OfInputItemList: input},
	})
	if err != nil {
		return "", wrapAPIError("create response", err)
	}
	return resp.OutputText(), nil
}

func toResponseInput(history []Message) (responses.ResponseInputParam, error) {
	input := make(responses.ResponseInputParam, 0, len(history))
	for _, m := range history {
		var role responses.EasyInputMessageRole
		switch m.Role {
		case RoleUser:
			role = responses.EasyInputMessageRoleUser
		case RoleAssistant:
			role = responses.EasyInputMessageRoleAssistant
		default:
			return nil, fmt.Errorf("unknown message role %q", m.Role)
		}
		input = append(input, responses.ResponseInputItemParamOfMessage(m.Content, role))
	}
	return input, nil
}

func wrapAPIError(op string, err error) error {
	prefix := op
	var apiErr *openai.Error
	if errors.As(err, &apiErr) {
		for _, detail := range []string{apiErr.Code, apiErr.Message} {
			if detail != "" {
				prefix += ": " + detail
			}
		}
	}
	return fmt.Errorf("%s: %w", prefix, err)
}
