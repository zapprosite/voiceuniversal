package audio

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// PipeWire is the Linux PipeWire audio backend.
// Use pw-record for recording and pw-play for playback.
type PipeWire struct {
	sampleRate int
	channels   int
}

// NewPipeWire creates a new PipeWire audio backend.
func NewPipeWire(sampleRate, channels int) *PipeWire {
	return &PipeWire{
		sampleRate: sampleRate,
		channels:   channels,
	}
}

// Record records audio using pw-record.
func (p *PipeWire) Record(ctx context.Context, duration time.Duration, outputFile string) error {
	cmd := exec.CommandContext(ctx, "pw-record",
		"--target=alsa_output",
		fmt.Sprintf("--rate=%d", p.sampleRate),
		fmt.Sprintf("--channels=%d", p.channels),
		"-o", outputFile,
	)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start pw-record: %w", err)
	}

	// Wait for the duration
	select {
	case <-ctx.Done():
		cmd.Process.Kill()
		return ctx.Err()
	case <-time.After(duration):
		cmd.Process.Kill()
	}

	return cmd.Wait()
}

// ListInputs lists available audio input devices using pw-record --list-targets.
func (p *PipeWire) ListInputs() ([]Device, error) {
	cmd := exec.Command("pw-record", "--list-targets")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list PipeWire inputs: %w", err)
	}

	return parsePipeWireDevices(string(output)), nil
}

// ListOutputs lists available audio output devices using pw-play --list-targets.
func (p *PipeWire) ListOutputs() ([]Device, error) {
	cmd := exec.Command("pw-play", "--list-targets")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list PipeWire outputs: %w", err)
	}

	return parsePipeWireDevices(string(output)), nil
}

// SetDefaultInput sets the default audio input device.
func (p *PipeWire) SetDefaultInput(name string) error {
	cmd := exec.Command("pw-ctl", "set-default-source", name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set default input: %w", err)
	}
	return nil
}

// SetDefaultOutput sets the default audio output device.
func (p *PipeWire) SetDefaultOutput(name string) error {
	cmd := exec.Command("pw-ctl", "set-default-sink", name)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set default output: %w", err)
	}
	return nil
}

// Close cleans up the PipeWire backend.
func (p *PipeWire) Close() error {
	return nil
}

// parsePipeWireDevices parses pw-record/pw-play output into Device structs.
func parsePipeWireDevices(output string) []Device {
	var devices []Device
	lines := strings.Split(output, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.Contains(line, "Targets:") {
			continue
		}
		devices = append(devices, Device{
			Name:     line,
			Index:    i,
			IsDefault: strings.Contains(line, "(default)"),
		})
	}
	return devices
}