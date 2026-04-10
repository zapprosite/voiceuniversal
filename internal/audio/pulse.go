package audio

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// PulseAudio is the Linux PulseAudio fallback backend.
// Use pacat for recording and paplay for playback.
type PulseAudio struct {
	sampleRate int
	channels   int
}

// NewPulseAudio creates a new PulseAudio audio backend.
func NewPulseAudio(sampleRate, channels int) *PulseAudio {
	return &PulseAudio{
		sampleRate: sampleRate,
		channels:   channels,
	}
}

// Record records audio using pacat.
func (p *PulseAudio) Record(ctx context.Context, duration time.Duration, outputFile string) error {
	cmd := exec.CommandContext(ctx, "pacat",
		"--record",
		"-r", fmt.Sprintf("%d", p.sampleRate),
		"-c", fmt.Sprintf("%d", p.channels),
		"-o", outputFile,
	)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start pacat: %w", err)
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

// ListInputs lists available audio input sources using pactl.
func (p *PulseAudio) ListInputs() ([]Device, error) {
	cmd := exec.Command("pactl", "list", "short", "sources")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list PulseAudio sources: %w", err)
	}

	return parsePulseDevices(string(output)), nil
}

// ListOutputs lists available audio output sinks using pactl.
func (p *PulseAudio) ListOutputs() ([]Device, error) {
	cmd := exec.Command("pactl", "list", "short", "sinks")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list PulseAudio sinks: %w", err)
	}

	return parsePulseDevices(string(output)), nil
}

// SetDefaultInput sets the default audio input device.
func (p *PulseAudio) SetDefaultInput(name string) error {
	cmd := exec.Command("pactl", "set-default-source", name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set default source: %w", err)
	}
	return nil
}

// SetDefaultOutput sets the default audio output device.
func (p *PulseAudio) SetDefaultOutput(name string) error {
	cmd := exec.Command("pactl", "set-default-sink", name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set default sink: %w", err)
	}
	return nil
}

// Close cleans up the PulseAudio backend.
func (p *PulseAudio) Close() error {
	return nil
}

// parsePulseDevices parses pactl output into Device structs.
func parsePulseDevices(output string) []Device {
	var devices []Device
	lines := strings.Split(output, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			devices = append(devices, Device{
				Name:     parts[1],
				Index:    i,
				IsDefault: strings.Contains(line, "RUNNING"),
			})
		}
	}
	return devices
}