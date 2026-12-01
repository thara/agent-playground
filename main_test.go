package main

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func TestClientOptions_Headers(t *testing.T) {
	tests := []struct {
		name        string
		baseURL     string
		wantSession bool
	}{
		{name: "default OpenAI endpoint", baseURL: "", wantSession: false},
		{name: "OpenCode Go", baseURL: "https://opencode.ai/inference/go/openai/v1", wantSession: true},
		{name: "OpenCode subdomain", baseURL: "https://api.opencode.ai/v1", wantSession: true},
		{name: "other compatible API", baseURL: "https://api.example.com/v1", wantSession: false},
		{name: "host merely ending with opencode.ai", baseURL: "https://notopencode.ai/v1", wantSession: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, err := clientOptions(tt.baseURL)
			if err != nil {
				t.Fatalf("clientOptions returned error: %v", err)
			}

			header := sentRequestHeader(t, opts)

			if got, want := header.Get("User-Agent"), "agent-playground/0.1"; got != want {
				t.Errorf("User-Agent = %q, want %q", got, want)
			}
			session := header.Get("x-opencode-session")
			if tt.wantSession && !strings.HasPrefix(session, "ses_") {
				t.Errorf("x-opencode-session = %q, want ses_ prefix", session)
			}
			if !tt.wantSession && session != "" {
				t.Errorf("x-opencode-session = %q, want none", session)
			}
		})
	}
}

func TestClientOptions_InvalidBaseURL(t *testing.T) {
	if _, err := clientOptions("://missing-scheme"); err == nil {
		t.Fatal("clientOptions returned nil error for invalid URL")
	}
}

var errRequestCaptured = errors.New("request captured")

// sentRequestHeader sends one request through a client built with opts and
// returns its headers. A middleware stops the request before it reaches the network.
func sentRequestHeader(t *testing.T, opts []option.RequestOption) http.Header {
	t.Helper()
	var captured http.Header
	opts = append(opts,
		option.WithAPIKey("test"),
		option.WithBaseURL("http://localhost/v1"),
		option.WithMaxRetries(0),
		option.WithMiddleware(func(req *http.Request, _ option.MiddlewareNext) (*http.Response, error) {
			captured = req.Header.Clone()
			return nil, errRequestCaptured
		}),
	)
	client := openai.NewClient(opts...)

	_, err := client.Chat.Completions.New(t.Context(), openai.ChatCompletionNewParams{
		Model:    "test-model",
		Messages: []openai.ChatCompletionMessageParamUnion{openai.UserMessage("hi")},
	})

	if !errors.Is(err, errRequestCaptured) {
		t.Fatalf("request was not captured by middleware: %v", err)
	}
	return captured
}
