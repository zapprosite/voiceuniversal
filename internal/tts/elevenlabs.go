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

// ElevenLabs TTS engine.
// POST https://api.elevenlabs.io/v1/text-to-speech/{voice_id}
// Headers: xi-api-key: {api_key}
// Body: {"text": "...", "model_id": "eleven_v2", "voice_settings": {...}}
// Response: MP3

type ElevenLabs struct {
	apiKey   string
	voiceID  string
	modelID  string
	endpoint string
	client   *http.Client
}

// NewElevenLabs creates a new ElevenLabs TTS engine.
func NewElevenLabs(apiKey, voiceID string) (*ElevenLabs, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("elevenlabs: api key required")
	}
	if voiceID == "" {
		voiceID = "Natalia" // default PT-BR female
	}
	return &ElevenLabs{
		apiKey:   apiKey,
		voiceID:  voiceID,
		modelID:  "eleven_v2",
		endpoint: "https://api.elevenlabs.io/v1/text-to-speech/" + voiceID,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}, nil
}

// Speak synthesizes text to MP3 audio using ElevenLabs.
func (e *ElevenLabs) Speak(ctx context.Context, text string, voice string) ([]byte, error) {
	if voice != "" && voice != e.voiceID {
		e.voiceID = voice
		e.endpoint = "https://api.elevenlabs.io/v1/text-to-speech/" + voice
	}

	reqBody := map[string]interface{}{
		"text":          text,
		"model_id":      e.modelID,
		"voice_settings": map[string]interface{}{
			"stability":         0.5,
			"similarity_boost":  0.75,
			"style":             0.0,
			"use_speaker_boost": true,
		},
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("elevenlabs: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("elevenlabs: create request: %w", err)
	}
	req.Header.Set("xi-api-key", e.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "audio/mpeg")

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("elevenlabs: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("elevenlabs: status %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

// ListVoices returns available ElevenLabs voices (requires API call to /voices).
func (e *ElevenLabs) ListVoices(ctx context.Context) ([]Voice, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.elevenlabs.io/v1/voices", nil)
	if err != nil {
		return nil, fmt.Errorf("elevenlabs: create request: %w", err)
	}
	req.Header.Set("xi-api-key", e.apiKey)

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("elevenlabs: list voices failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("elevenlabs: status %d", resp.StatusCode)
	}

	var result struct {
		Voices []struct {
			VoiceID string `json:"voice_id"`
			Name    string `json:"name"`
			Language string `json:"language"`
			Gender  string `json:"gender"`
		} `json:"voices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("elevenlabs: decode response: %w", err)
	}

	voices := make([]Voice, 0, len(result.Voices))
	for _, v := range result.Voices {
		voices = append(voices, Voice{
			ID:       v.VoiceID,
			Name:     v.Name,
			Language: v.Language,
			Gender:   v.Gender,
		})
	}
	return voices, nil
}

// Close releases resources.
func (e *ElevenLabs) Close() error {
	return nil
}