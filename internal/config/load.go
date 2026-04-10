package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const (
	configDir = ".voiceuniversal"
	configFile = "config.yaml"
)

// Load reads configuration from ~/.voiceuniversal/config.yaml
func Load() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	return &cfg, nil
}

// Save writes configuration to ~/.voiceuniversal/config.yaml
func Save(c *Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}

	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	return nil
}

// Default returns a configuration with sensible defaults
func Default() *Config {
	return &Config{
		STT: STTConfig{
			Engine:   "faster-whisper",
			Model:    "distil-whisper-large-v3-ptbr",
			Language: "pt-BR",
			GPU:      "auto",
		},
		LLM: LLMConfig{
			Engine:     "ollama",
			Model:      "llama3-portuguese-tomcat-8b",
			Endpoint:   "http://localhost:11434",
			Temperature: 0.3,
		},
		TTS: TTSConfig{
			Engine:   "kokoro",
			Voice:    "pm_santa",
			Endpoint: "http://localhost:8880",
		},
		Audio: AudioConfig{
			Input:     "default",
			Output:    "default",
			SampleRate: 16000,
		},
		Hotkeys: HotkeysConfig{
			Voice:     "F12",
			Speak:     "Ctrl+Shift+C",
			Interrupt: "Ctrl+Shift+X",
		},
	}
}

// configPath returns the path to the configuration file
func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("getting home dir: %w", err)
	}
	return filepath.Join(home, configDir, configFile), nil
}
