package stt

import (
	"context"
)

type Interface interface {
	Transcribe(ctx context.Context, audioFile string, language string) (string, error)
	Close() error
}

type Result struct {
	Text      string
	Language  string
	Duration  float64
	Words     []Word
	Error     error
}

type Word struct {
	Word       string
	Start      float64
	End        float64
	Probability float64
}