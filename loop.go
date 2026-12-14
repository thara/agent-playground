package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
)

func runLoop(ctx context.Context, in io.Reader, out io.Writer, agent Agent) error {
	lines := make(chan string)
	scanErr := make(chan error, 1)

	go func() {
		scanner := bufio.NewScanner(in)
		defer func() {
			scanErr <- scanner.Err()
			close(lines)
		}()
		for scanner.Scan() {
			select {
			case lines <- scanner.Text():
			case <-ctx.Done():
				return
			}
		}
	}()

	var history []Message
	for {
		fmt.Fprint(out, ">> ")

		var line string
		select {
		case <-ctx.Done():
			return nil
		case l, ok := <-lines:
			if !ok {
				if err := <-scanErr; err != nil {
					return fmt.Errorf("read input: %w", err)
				}
				return nil
			}
			line = l
		}

		prompt := strings.TrimSpace(line)
		if prompt == "" {
			continue
		}

		req := append(history, Message{Role: RoleUser, Content: prompt})
		resp, err := agent.Respond(ctx, req)
		if err != nil {
			// The agent failed because ctx was canceled (e.g. Ctrl+C while waiting for a reply).
			// Treat it as a normal shutdown, the same as canceling while waiting for input.
			if ctx.Err() != nil {
				return nil
			}
			fmt.Fprintf(out, "error: %v\n", err)
			continue
		}
		history = append(req, Message{Role: RoleAssistant, Content: resp})
		fmt.Fprintln(out, resp)
	}
}
