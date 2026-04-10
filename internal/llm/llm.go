package llm

import "context"

type Interface interface {
	Generate(ctx context.Context, prompt string, system string) (string, error)
	Close() error
}

type Message struct {
	Role    string
	Content string
}