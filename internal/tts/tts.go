package tts

import (
	"context"
)

// Interface is the common TTS engine interface.
type Interface interface {
	Speak(ctx context.Context, text string, voice string) ([]byte, error) // returns MP3 bytes
	ListVoices(ctx context.Context) ([]Voice, error)
	Close() error
}

// Voice represents a available TTS voice.
type Voice struct {
	ID       string
	Name     string
	Language string
	Gender   string // "male" or "female"
}

// Result holds the synthesized audio and metadata.
type Result struct {
	Audio    []byte
	Duration float64
	Format   string // "mp3"
}