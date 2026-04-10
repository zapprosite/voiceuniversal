package config

// Config holds all VoiceUniversal configuration
type Config struct {
	STT     STTConfig     `yaml:"stt"`
	LLM     LLMConfig     `yaml:"llm"`
	TTS     TTSConfig     `yaml:"tts"`
	Audio   AudioConfig   `yaml:"audio"`
	Hotkeys HotkeysConfig `yaml:"hotkeys"`
}

// STTConfig holds Speech-to-Text settings
type STTConfig struct {
	Engine   string `yaml:"engine"`    // faster-whisper, whisper.cpp, deepgram, wav2vec2
	Model    string `yaml:"model"`     // model name or path
	Language string `yaml:"language"`  // e.g., pt-BR, en, es
	GPU      string `yaml:"gpu"`      // auto, cuda, metal, cpu
}

// LLMConfig holds Language Model settings
type LLMConfig struct {
	Engine     string  `yaml:"engine"`      // ollama, openai, groq, glockfest, llamacpp
	Model      string  `yaml:"model"`       // model name
	Endpoint   string  `yaml:"endpoint"`    // API endpoint URL
	APIKey     string  `yaml:"api_key"`    // API key (if needed)
	Temperature float64 `yaml:"temperature"` // sampling temperature
}

// TTSConfig holds Text-to-Speech settings
type TTSConfig struct {
	Engine   string `yaml:"engine"`    // kokoro, elevenlabs, glockfest, piper
	Voice    string `yaml:"voice"`    // voice name
	Endpoint string `yaml:"endpoint"` // API endpoint URL
	APIKey   string `yaml:"api_key"`  // API key (if needed)
}

// AudioConfig holds audio I/O settings
type AudioConfig struct {
	Input     string `yaml:"input"`      // audio input device
	Output    string `yaml:"output"`     // audio output device
	SampleRate int   `yaml:"sample_rate"` // sample rate in Hz
}

// HotkeysConfig holds keyboard shortcuts
type HotkeysConfig struct {
	Voice     string `yaml:"voice"`     // voice hotkey
	Speak     string `yaml:"speak"`     // speak hotkey
	Interrupt string `yaml:"interrupt"` // interrupt hotkey
}
