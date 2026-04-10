package tts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Kokoro is a local TTS engine using the Kokoro API.
// Endpoint: http://localhost:8880/v1/audio/speech
// Voices: pf_dora (female PT-BR), pm_santa (male PT-BR)

type Kokoro struct {
	endpoint string
	voice    string
	client   *http.Client
}

// NewKokoro creates a new Kokoro TTS engine.
func NewKokoro(endpoint, voice string) (*Kokoro, error) {
	if endpoint == "" {
		endpoint = "http://localhost:8880"
	}
	if voice == "" {
		voice = "pf_dora"
	}
	return &Kokoro{
		endpoint: endpoint,
		voice:    voice,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}, nil
}

// Speak synthesizes text to MP3 audio using Kokoro.
func (k *Kokoro) Speak(ctx context.Context, text string, voice string) ([]byte, error) {
	if voice == "" {
		voice = k.voice
	}

	reqBody := map[string]string{
		"model":  "kokoro",
		"input":  text,
		"voice":  voice,
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("kokoro: marshal request: %w", err)
	}

	url := k.endpoint + "/v1/audio/speech"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("kokoro: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := k.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("kokoro: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("kokoro: status %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

// ListVoices returns available Kokoro voices.
func (k *Kokoro) ListVoices(ctx context.Context) ([]Voice, error) {
	// Kokoro has two PT-BR voices hardcoded in the spec
	return []Voice{
		{ID: "pf_dora", Name: "Dora", Language: "pt-BR", Gender: "female"},
		{ID: "pm_santa", Name: "Santa", Language: "pt-BR", Gender: "male"},
	}, nil
}

// Close releases resources (no-op for Kokoro).
func (k *Kokoro) Close() error {
	return nil
}