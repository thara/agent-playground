package main

import "context"

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

type Message struct {
	Role    Role
	Content string
}

type Agent interface {
	// Respond returns the assistant's reply to the conversation so far.
	// The last element of history is the user's latest message.
	Respond(ctx context.Context, history []Message) (string, error)
}
