package tts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
)

// Piper TTS runs locally via CLI.
// pip install piper && piper --model pt_BR-br-lessac-medium.onnx --output_file out.wav --json_input
// Converts text to WAV, then converts to MP3.

type Piper struct {
	modelPath string
	binPath   string
}

// NewPiper creates a new Piper TTS engine.
func NewPiper(modelPath, binPath string) (*Piper, error) {
	if modelPath == "" {
		return nil, fmt.Errorf("piper: model path required")
	}
	return &Piper{
		modelPath: modelPath,
		binPath:   binPath,
	}, nil
}

// Speak synthesizes text to MP3 audio using Piper.
func (p *Piper) Speak(ctx context.Context, text string, voice string) ([]byte, error) {
	if voice != "" && voice != "default" {
		// voice selects the model path; for now we use the configured model
	}

	// Build JSON input for piper (--json_input mode)
	input := map[string]string{"text": text}
	inputBytes, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("piper: marshal input: %w", err)
	}

	bin := p.binPath
	if bin == "" {
		bin = "piper"
	}

	cmd := exec.CommandContext(ctx, bin,
		"--model", p.modelPath,
		"--output_file", "-",
		"--json_input",
	)
	cmd.Stdin = bytes.NewReader(inputBytes)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("piper: stdout pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("piper: start: %w", err)
	}

	wavBytes, err := io.ReadAll(stdout)
	if err != nil {
		cmd.Wait()
		return nil, fmt.Errorf("piper: read stdout: %w", err)
	}

	if err := cmd.Wait(); err != nil {
		return nil, fmt.Errorf("piper: wait: %w", err)
	}

	// Convert WAV to MP3 using ffmpeg
	mp3Cmd := exec.CommandContext(ctx, "ffmpeg",
		"-y",
		"-hideflag", "1",
		"-loglevel", "error",
		"-f", "wav",
		"-i", "pipe:0",
		"-codec:a", "libmp3lame",
		"-q:a", "4",
		"pipe:1",
	)
	mp3Cmd.Stdin = bytes.NewReader(wavBytes)

	mp3Out, err := mp3Cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("piper: ffmpeg stdout: %w", err)
	}

	if err := mp3Cmd.Start(); err != nil {
		return nil, fmt.Errorf("piper: ffmpeg start: %w", err)
	}

	mp3Bytes, err := io.ReadAll(mp3Out)
	if err != nil {
		mp3Cmd.Wait()
		return nil, fmt.Errorf("piper: read mp3: %w", err)
	}

	if err := mp3Cmd.Wait(); err != nil {
		return nil, fmt.Errorf("piper: ffmpeg wait: %w", err)
	}

	return mp3Bytes, nil
}

// ListVoices returns available Piper voices (model-specific).
func (p *Piper) ListVoices(ctx context.Context) ([]Voice, error) {
	return []Voice{
		{ID: "default", Name: "Default", Language: "pt-BR", Gender: "female"},
	}, nil
}

// Close releases resources (no-op).
func (p *Piper) Close() error {
	return nil
}