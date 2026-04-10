package audio

import (
	"fmt"
	"runtime"
)

// DetectOS returns the current operating system.
func DetectOS() string {
	return runtime.GOOS
}

// New creates a new audio backend based on the current OS.
// It prefers PipeWire on Linux, falls back to PulseAudio,
// CoreAudio on macOS, and WASAPI on Windows.
// An optional inputDevice and outputDevice can be provided.
func New(inputDevice, outputDevice string) (Interface, error) {
	os := DetectOS()

	switch os {
	case "linux":
		return newPipeWireOrPulse(inputDevice, outputDevice)
	case "darwin":
		return newCoreAudioWithFallback(inputDevice, outputDevice)
	case "windows":
		return newWASAPIWithFallback(inputDevice, outputDevice)
	default:
		return nil, fmt.Errorf("unsupported OS: %s", os)
	}
}

// newPipeWireOrPulse tries PipeWire first, falls back to PulseAudio on Linux.
func newPipeWireOrPulse(inputDevice, outputDevice string) (Interface, error) {
	// Try PipeWire first
	pw := NewPipeWire(16000, 1)
	if inputs, err := pw.ListInputs(); err == nil && len(inputs) > 0 {
		return pw, nil
	}

	// Fall back to PulseAudio
	pa := NewPulseAudio(16000, 1)
	if inputs, err := pa.ListInputs(); err == nil && len(inputs) > 0 {
		return pa, nil
	}

	// Fall back to FFmpeg
	return NewFFmpeg(16000, 1, inputDevice), nil
}

// newCoreAudioWithFallback creates CoreAudio on macOS with FFmpeg fallback.
func newCoreAudioWithFallback(inputDevice, outputDevice string) (Interface, error) {
	ca := NewCoreAudio(16000, 1)
	if inputs, err := ca.ListInputs(); err == nil && len(inputs) > 0 {
		return ca, nil
	}

	// Fall back to FFmpeg
	return NewFFmpeg(16000, 1, inputDevice), nil
}

// newWASAPIWithFallback creates WASAPI on Windows with FFmpeg fallback.
func newWASAPIWithFallback(inputDevice, outputDevice string) (Interface, error) {
	wasapi := NewWASAPI(16000, 1)
	if inputs, err := wasapi.ListInputs(); err == nil && len(inputs) > 0 {
		return wasapi, nil
	}

	// Fall back to FFmpeg
	return NewFFmpeg(16000, 1, inputDevice), nil
}