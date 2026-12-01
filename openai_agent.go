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

func (a *openAIAgent) HandlePrompt(ctx context.Context, prompt string) (string, error) {
	resp, err := a.client.Responses.New(ctx, responses.ResponseNewParams{
		Model: a.model,
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(prompt)},
	})
	if err != nil {
		return "", wrapAPIError("create response", err)
	}
	return resp.OutputText(), nil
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
