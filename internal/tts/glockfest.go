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

// GlockFestTTS is an API-based TTS service.
// POST https://api.glockfest.com/v1/tts
// {"text": "...", "voice": "pt_female"}

type GlockFestTTS struct {
	apiKey   string
	voice    string
	endpoint string
	client   *http.Client
}

// NewGlockFestTTS creates a new GlockFest TTS engine.
func NewGlockFestTTS(apiKey, voice string) (*GlockFestTTS, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("glockfest: api key required")
	}
	if voice == "" {
		voice = "pt_female"
	}
	return &GlockFestTTS{
		apiKey:   apiKey,
		voice:    voice,
		endpoint: "https://api.glockfest.com/v1/tts",
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}, nil
}

// Speak synthesizes text to MP3 audio using GlockFest.
func (g *GlockFestTTS) Speak(ctx context.Context, text string, voice string) ([]byte, error) {
	if voice == "" {
		voice = g.voice
	}

	reqBody := map[string]string{
		"text":  text,
		"voice": voice,
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("glockfest: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("glockfest: create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+g.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "audio/mpeg")

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("glockfest: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("glockfest: status %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

// ListVoices returns available GlockFest voices.
func (g *GlockFestTTS) ListVoices(ctx context.Context) ([]Voice, error) {
	return []Voice{
		{ID: "pt_female", Name: "PT Female", Language: "pt-BR", Gender: "female"},
		{ID: "pt_male", Name: "PT Male", Language: "pt-BR", Gender: "male"},
		{ID: "en_female", Name: "EN Female", Language: "en", Gender: "female"},
		{ID: "en_male", Name: "EN Male", Language: "en", Gender: "male"},
	}, nil
}

// Close releases resources.
func (g *GlockFestTTS) Close() error {
	return nil
}