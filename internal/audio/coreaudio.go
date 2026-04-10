package audio

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// CoreAudio is the macOS CoreAudio backend.
// Use sox for recording and afplay for playback.
type CoreAudio struct {
	sampleRate int
	channels   int
}

// NewCoreAudio creates a new CoreAudio backend for macOS.
func NewCoreAudio(sampleRate, channels int) *CoreAudio {
	return &CoreAudio{
		sampleRate: sampleRate,
		channels:   channels,
	}
}

// Record records audio using sox on macOS.
func (c *CoreAudio) Record(ctx context.Context, duration time.Duration, outputFile string) error {
	cmd := exec.CommandContext(ctx, "sox",
		"-d", // default audio device
		"-r", fmt.Sprintf("%d", c.sampleRate),
		"-c", fmt.Sprintf("%d", c.channels),
		outputFile,
	)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start sox: %w", err)
	}

	select {
	case <-ctx.Done():
		cmd.Process.Kill()
		return ctx.Err()
	case <-time.After(duration):
		cmd.Process.Kill()
	}

	return cmd.Wait()
}

// ListInputs lists available audio input devices using system_profiler.
func (c *CoreAudio) ListInputs() ([]Device, error) {
	cmd := exec.Command("system_profiler", "SPAudioDataType")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list CoreAudio inputs: %w", err)
	}

	return parseCoreAudioDevices(string(output), true), nil
}

// ListOutputs lists available audio output devices using system_profiler.
func (c *CoreAudio) ListOutputs() ([]Device, error) {
	cmd := exec.Command("system_profiler", "SPAudioDataType")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list CoreAudio outputs: %w", err)
	}

	return parseCoreAudioDevices(string(output), false), nil
}

// SetDefaultInput sets the default audio input device using switches.
func (c *CoreAudio) SetDefaultInput(name string) error {
	cmd := exec.Command("sudo", "switches", "audio", "input", name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set default input: %w", err)
	}
	return nil
}

// SetDefaultOutput sets the default audio output device using switches.
func (c *CoreAudio) SetDefaultOutput(name string) error {
	cmd := exec.Command("sudo", "switches", "audio", "output", name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set default output: %w", err)
	}
	return nil
}

// Close cleans up the CoreAudio backend.
func (c *CoreAudio) Close() error {
	return nil
}

// parseCoreAudioDevices parses system_profiler output into Device structs.
func parseCoreAudioDevices(output string, isInput bool) []Device {
	var devices []Device
	lines := strings.Split(output, "\n")
	inSection := false
	sectionMarker := "Input"

	if !isInput {
		sectionMarker = "Output"
	}

	for i, line := range lines {
		if strings.Contains(line, sectionMarker) && strings.Contains(line, "Devices") {
			inSection = true
			continue
		}
		if inSection && strings.Contains(line, ":") {
			name := strings.TrimSpace(strings.Split(line, ":")[0])
			devices = append(devices, Device{
				Name:     name,
				Index:    i,
				IsDefault: false,
			})
		}
		if inSection && strings.TrimSpace(line) == "" {
			break
		}
	}
	return devices
}