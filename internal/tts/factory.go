package tts

import (
	"fmt"
	"os"
	"runtime"
)

// New creates a TTS engine by name.
// Engine names: kokoro, elevenlabs, glockfest, piper.
func New(engine, voice, endpoint, apiKey string) (Interface, error) {
	switch engine {
	case "kokoro":
		if endpoint == "" {
			endpoint = os.Getenv("KOKORO_ENDPOINT")
		}
		if endpoint == "" {
			endpoint = "http://localhost:8880"
		}
		if voice == "" {
			voice = "pf_dora"
		}
		return NewKokoro(endpoint, voice)

	case "elevenlabs":
		if apiKey == "" {
			apiKey = os.Getenv("ELEVENLABS_API_KEY")
		}
		if voice == "" {
			voice = "Natalia"
		}
		return NewElevenLabs(apiKey, voice)

	case "glockfest":
		if apiKey == "" {
			apiKey = os.Getenv("GLOCKFEST_API_KEY")
		}
		if voice == "" {
			voice = "pt_female"
		}
		return NewGlockFestTTS(apiKey, voice)

	case "piper":
		modelPath := os.Getenv("PIPER_MODEL_PATH")
		binPath := os.Getenv("PIPER_BIN_PATH")
		if modelPath == "" {
			modelPath = "/usr/local/share/piper/pt_BR-br-lessac-medium.onnx"
		}
		return NewPiper(modelPath, binPath)

	case "":
		// Detect best available engine
		return NewKokoro("", "")

	default:
		return nil, fmt.Errorf("unknown TTS engine: %q (known: kokoro, elevenlabs, glockfest, piper)", engine)
	}
}

// DetectOS returns the current OS.
func DetectOS() string {
	return runtime.GOOS
}