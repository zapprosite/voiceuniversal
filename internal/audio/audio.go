package audio

import (
	"context"
	"time"
)

// Interface defines the common audio operations across all platforms.
type Interface interface {
	Record(ctx context.Context, duration time.Duration, outputFile string) error
	ListInputs() ([]Device, error)
	ListOutputs() ([]Device, error)
	SetDefaultInput(name string) error
	SetDefaultOutput(name string) error
	Close() error
}

// Device represents an audio input or output device.
type Device struct {
	Name     string
	Index    int
	IsDefault bool
}