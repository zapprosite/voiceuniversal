package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// GlockFest API reference:
// POST https://api.glockfest.com/v1/chat
// Similar to OpenAI API format

type GlockFest struct {
	apiKey string
	model  string
	client *http.Client
}

func NewGlockFest(apiKey, model string) (*GlockFest, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("api key is required")
	}
	if model == "" {
		model = "llama-3.3-70b"
	}
	return &GlockFest{
		apiKey: apiKey,
		model:  model,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}, nil
}

type glockfestMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type glockfestRequest struct {
	Model    string             `json:"model"`
	Messages []glockfestMessage `json:"messages"`
}

type glockfestResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (g *GlockFest) Generate(ctx context.Context, prompt, system string) (string, error) {
	messages := []glockfestMessage{}
	if system != "" {
		messages = append(messages, glockfestMessage{Role: "system", Content: system})
	}
	messages = append(messages, glockfestMessage{Role: "user", Content: prompt})

	reqBody := glockfestRequest{
		Model:    g.model,
		Messages: messages,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.glockfest.com/v1/chat", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+g.apiKey)

	resp, err := g.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var result glockfestResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if result.Error != nil {
		return "", fmt.Errorf("glockfest error: %s", result.Error.Message)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return result.Choices[0].Message.Content, nil
}

func (g *GlockFest) Close() error {
	return nil
}