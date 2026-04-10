package stt

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"time"
)

// POST https://api.deepgram.com/v1/listen
// Headers: Authorization: Token {api_key}
// form-data: audio, model=nova-2

type Deepgram struct {
	apiKey string
	model  string
}

func NewDeepgram(apiKey, model string) (*Deepgram, error) {
	if model == "" {
		model = "nova-2"
	}
	d := &Deepgram{
		apiKey: apiKey,
		model:  model,
	}
	fmt.Printf("[STT/Deepgram] Initialized with model=%q\n", model)
	return d, nil
}

type deepgramResponse struct {
	Results struct {
		Channels []struct {
			Alternatives []struct {
				Transcript string `json:"transcript"`
			} `json:"alternatives"`
		} `json:"channels"`
	} `json:"results"`
}

func (d *Deepgram) Transcribe(ctx context.Context, audioFile, language string) (string, error) {
	fmt.Printf("[STT/Deepgram] Transcribing audio=%q language=%q model=%s\n", audioFile, language, d.model)

	audioData, err := os.ReadFile(audioFile)
	if err != nil {
		return "", fmt.Errorf("failed to read audio file: %w", err)
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Add audio file
	file, err := writer.CreateFormFile("audio", audioFile)
	if err != nil {
		return "", fmt.Errorf("failed to create form file: %w", err)
	}
	file.Write(audioData)

	// Add model field
	writer.WriteField("model", d.model)

	// Add language if provided
	if language != "" {
		writer.WriteField("language", language)
	}

	writer.Close()

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.deepgram.com/v1/listen", body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Token "+d.apiKey)

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("deepgram request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("deepgram returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var result deepgramResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Results.Channels) == 0 || len(result.Results.Channels[0].Alternatives) == 0 {
		return "", fmt.Errorf("no transcription results returned")
	}

	text := result.Results.Channels[0].Alternatives[0].Transcript
	fmt.Printf("[STT/Deepgram] Transcription complete: %d chars\n", len(text))
	return text, nil
}

func (d *Deepgram) Close() error {
	fmt.Println("[STT/Deepgram] Close called (no-op for HTTP client)")
	return nil
}