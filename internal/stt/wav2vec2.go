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

// Calls local wav2vec2 API at :8201
// POST http://localhost:8201/v1/audio/transcriptions
// form-data: file=audio.wav, model=wav2vec2

type Wav2Vec2 struct {
	endpoint string
	model    string
}

func NewWav2Vec2(endpoint, model string) (*Wav2Vec2, error) {
	if model == "" {
		model = "wav2vec2"
	}
	w := &Wav2Vec2{
		endpoint: endpoint,
		model:    model,
	}
	fmt.Printf("[STT/Wav2Vec2] Initialized with endpoint=%q model=%q\n", endpoint, model)
	return w, nil
}

type wav2vec2Response struct {
	Text string `json:"text"`
}

func (w *Wav2Vec2) Transcribe(ctx context.Context, audioFile, language string) (string, error) {
	fmt.Printf("[STT/Wav2Vec2] Transcribing audio=%q language=%q endpoint=%s\n", audioFile, language, w.endpoint)

	audioData, err := os.ReadFile(audioFile)
	if err != nil {
		return "", fmt.Errorf("failed to read audio file: %w", err)
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Add audio file
	file, err := writer.CreateFormFile("file", audioFile)
	if err != nil {
		return "", fmt.Errorf("failed to create form file: %w", err)
	}
	file.Write(audioData)

	// Add model field
	writer.WriteField("model", w.model)

	writer.Close()

	req, err := http.NewRequestWithContext(ctx, "POST", w.endpoint+"/v1/audio/transcriptions", body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("wav2vec2 request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("wav2vec2 returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var result wav2vec2Response
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	fmt.Printf("[STT/Wav2Vec2] Transcription complete: %d chars\n", len(result.Text))
	return result.Text, nil
}

func (w *Wav2Vec2) Close() error {
	fmt.Println("[STT/Wav2Vec2] Close called (no-op for HTTP client)")
	return nil
}