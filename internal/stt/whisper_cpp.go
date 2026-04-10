package stt

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// whisper.cpp bindings via mainlace or pre-built binary
// Binary: ./whisper.cpp/main -m models/ggml-base.bin -f audio.wav -otxt
// Model: ggml-medium.bin for CPU

type WhisperCpp struct {
	modelPath string
	binPath   string
}

func NewWhisperCpp(model string) (*WhisperCpp, error) {
	// Default paths - can be configured via model parameter
	binPath := "./whisper.cpp/main"
	modelPath := model

	w := &WhisperCpp{
		modelPath: modelPath,
		binPath:   binPath,
	}
	fmt.Printf("[STT/WhisperCpp] Initialized with model=%q bin=%q\n", modelPath, binPath)
	return w, nil
}

func (w *WhisperCpp) Transcribe(ctx context.Context, audioFile, language string) (string, error) {
	fmt.Printf("[STT/WhisperCpp] Transcribing audio=%q language=%q model=%q\n", audioFile, language, w.modelPath)

	// Build the command: ./whisper.cpp/main -m models/ggml-medium.bin -f audio.wav -otxt
	args := []string{
		"-m", w.modelPath,
		"-f", audioFile,
		"-otxt",
	}

	fmt.Printf("[STT/WhisperCpp] Running: %s %s\n", w.binPath, strings.Join(args, " "))

	cmd := exec.CommandContext(ctx, w.binPath, args...)
	output, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("whisper.cpp failed: %w", err)
	}

	text := strings.TrimSpace(string(output))
	fmt.Printf("[STT/WhisperCpp] Transcription complete: %d chars\n", len(text))
	return text, nil
}

func (w *WhisperCpp) Close() error {
	fmt.Println("[STT/WhisperCpp] Close called (no-op)")
	return nil
}