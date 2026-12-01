package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"
)

type recordingAgent struct {
	prompts []string
}

func (a *recordingAgent) HandlePrompt(ctx context.Context, prompt string) (string, error) {
	a.prompts = append(a.prompts, prompt)
	return "", nil
}

type agentFunc func(ctx context.Context, prompt string) (string, error)

func (f agentFunc) HandlePrompt(ctx context.Context, prompt string) (string, error) {
	return f(ctx, prompt)
}

func TestRunLoop_ContinuesAfterAgentError(t *testing.T) {
	var prompts []string
	agent := agentFunc(func(ctx context.Context, prompt string) (string, error) {
		prompts = append(prompts, prompt)
		if prompt == "bad" {
			return "", errors.New("boom")
		}
		return "reply to " + prompt, nil
	})
	var out bytes.Buffer

	err := runLoop(t.Context(), strings.NewReader("bad\ngood\n"), &out, agent)

	if err != nil {
		t.Fatalf("runLoop returned error: %v", err)
	}
	if want := []string{"bad", "good"}; !slices.Equal(prompts, want) {
		t.Errorf("prompts = %q, want %q", prompts, want)
	}
	for _, want := range []string{"error: boom\n", "reply to good\n"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output %q does not contain %q", out.String(), want)
		}
	}
}

func TestRunLoop_ReturnsNilWhenCanceledWhileWaitingForAgent(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	agentStarted := make(chan struct{})
	agent := agentFunc(func(ctx context.Context, prompt string) (string, error) {
		close(agentStarted)
		<-ctx.Done()
		return "", ctx.Err()
	})
	var out bytes.Buffer

	done := make(chan error, 1)
	go func() {
		done <- runLoop(ctx, strings.NewReader("hi\n"), &out, agent)
	}()
	<-agentStarted
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runLoop returned error: %v", err)
		}
		if strings.Contains(out.String(), "error:") {
			t.Errorf("output %q contains an error message for cancellation", out.String())
		}
	case <-time.After(time.Second):
		t.Fatal("runLoop did not return after cancel")
	}
}

func TestRunLoop_PassesNonEmptyPromptsInOrderUntilEOF(t *testing.T) {
	agent := &recordingAgent{}
	in := strings.NewReader("a\n\n   \n b \n")

	err := runLoop(t.Context(), in, io.Discard, agent)

	if err != nil {
		t.Fatalf("runLoop returned error: %v", err)
	}
	want := []string{"a", "b"}
	if !slices.Equal(agent.prompts, want) {
		t.Errorf("prompts = %q, want %q", agent.prompts, want)
	}
}

func TestRunLoop_ReturnsNilWhenCanceledWhileWaitingForInput(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	pr, pw := io.Pipe()
	t.Cleanup(func() { pw.Close() })

	done := make(chan error, 1)
	go func() {
		done <- runLoop(ctx, pr, io.Discard, &recordingAgent{})
	}()

	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runLoop returned error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("runLoop did not return after cancel")
	}
}
