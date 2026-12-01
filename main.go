package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	agent, err := newAgentFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if err := runLoop(ctx, os.Stdin, os.Stdout, agent); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if cause := context.Cause(ctx); cause != nil {
		fmt.Fprintf(os.Stderr, "\nexiting: %v\n", cause)
	}
}

func newAgentFromEnv() (Agent, error) {
	if os.Getenv("OPENAI_API_KEY") == "" {
		return nil, errors.New("OPENAI_API_KEY is not set")
	}

	model := os.Getenv("OPENAI_MODEL")
	if model == "" {
		if os.Getenv("OPENAI_BASE_URL") != "" {
			return nil, errors.New("OPENAI_MODEL must be set when OPENAI_BASE_URL is set")
		}
		model = openai.ChatModelGPT5_4Mini
	}

	opts, err := clientOptions(os.Getenv("OPENAI_BASE_URL"))
	if err != nil {
		return nil, err
	}

	client := openai.NewClient(opts...)
	switch api := os.Getenv("OPENAI_API"); api {
	case "", "responses":
		return &openAIAgent{client: client, model: model}, nil
	case "chat":
		return &chatCompletionsAgent{client: client, model: model}, nil
	default:
		return nil, fmt.Errorf("unknown OPENAI_API %q: want \"responses\" or \"chat\"", api)
	}
}

func clientOptions(baseURL string) ([]option.RequestOption, error) {
	opts := []option.RequestOption{option.WithHeader("User-Agent", "agent-playground/0.1")}
	if baseURL == "" {
		return opts, nil
	}

	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse OPENAI_BASE_URL: %w", err)
	}
	if host := u.Hostname(); host == "opencode.ai" || strings.HasSuffix(host, ".opencode.ai") {
		opts = append(opts, option.WithHeader("x-opencode-session", "ses_"+rand.Text()))
	}
	return opts, nil
}
