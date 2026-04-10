package stt

import (
	"fmt"
	"os"
)

// New creates an STT engine by name
func New(engine, model, gpu string) (Interface, error) {
	fmt.Printf("[STT/Factory] Creating engine=%q model=%q gpu=%q\n", engine, model, gpu)

	switch engine {
	case "faster-whisper", "whisper":
		return NewWhisper(model, gpu)
	case "whisper.cpp", "whisper-cpp":
		return NewWhisperCpp(model)
	case "wav2vec2":
		return NewWav2Vec2("http://localhost:8201", model)
	case "deepgram":
		return NewDeepgram(getEnv("DEEPGRAM_API_KEY", ""), model)
	default:
		// Default to faster-whisper with GPU support
		fmt.Printf("[STT/Factory] Unknown engine %q, defaulting to faster-whisper\n", engine)
		return NewWhisper(model, gpu)
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}