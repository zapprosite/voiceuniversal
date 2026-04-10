package stt

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Uses faster-whisper Python binding or calls whisper CLI
// Model: Systran/faster-whisper-large-v3 or distil-whisper-large-v3-ptbr
// Command: python3 -m faster_whisper --model large-v3 --language pt-BR audio.wav

type Whisper struct {
	model  string
	gpu    string
}

func NewWhisper(model, gpu string) (*Whisper, error) {
	w := &Whisper{
		model: model,
		gpu:   gpu,
	}
	fmt.Printf("[STT/Whisper] Initialized with model=%q gpu=%q\n", model, gpu)
	return w, nil
}

func (w *Whisper) Transcribe(ctx context.Context, audioFile, language string) (string, error) {
	fmt.Printf("[STT/Whisper] Transcribing audio=%q language=%q model=%q\n", audioFile, language, w.model)

	// Build the command: python3 -m faster_whisper --model {model} --language {lang} --output_format txt {audio}
	args := []string{
		"-m", "faster_whisper",
		"--model", w.model,
		"--language", language,
		"--output_format", "txt",
		audioFile,
	}

	fmt.Printf("[STT/Whisper] Running: python3 %s\n", strings.Join(args, " "))

	cmd := exec.CommandContext(ctx, "python3", args...)
	output, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("faster-whisper failed: %w", err)
	}

	text := strings.TrimSpace(string(output))
	fmt.Printf("[STT/Whisper] Transcription complete: %d chars\n", len(text))
	return text, nil
}

func (w *Whisper) Close() error {
	fmt.Println("[STT/Whisper] Close called (no-op for Python process)")
	return nil
}