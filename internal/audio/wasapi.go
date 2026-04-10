package audio

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// WASAPI is the Windows WASAPI audio backend.
// Use ffmpeg with dshow for recording.
type WASAPI struct {
	sampleRate int
	channels   int
}

// NewWASAPI creates a new WASAPI audio backend for Windows.
func NewWASAPI(sampleRate, channels int) *WASAPI {
	return &WASAPI{
		sampleRate: sampleRate,
		channels:   channels,
	}
}

// Record records audio using ffmpeg with dshow on Windows.
func (w *WASAPI) Record(ctx context.Context, duration time.Duration, outputFile string) error {
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-f", "dshow",
		"-i", fmt.Sprintf("audio=%s", "default"), // device name would be configured
		"-ar", fmt.Sprintf("%d", w.sampleRate),
		"-ac", fmt.Sprintf("%d", w.channels),
		"-y", outputFile,
	)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start ffmpeg: %w", err)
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

// ListInputs lists available audio input devices using wmic or ffmpeg.
func (w *WASAPI) ListInputs() ([]Device, error) {
	cmd := exec.Command("ffmpeg", "-list_devices", "true", "-f", "dshow", "-i", "dummy")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list WASAPI inputs: %w", err)
	}

	return parseWASAPIDevices(string(output), true), nil
}

// ListOutputs lists available audio output devices.
func (w *WASAPI) ListOutputs() ([]Device, error) {
	cmd := exec.Command("ffmpeg", "-list_devices", "true", "-f", "dshow", "-i", "dummy")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list WASAPI outputs: %w", err)
	}

	return parseWASAPIDevices(string(output), false), nil
}

// SetDefaultInput sets the default audio input device via PowerShell.
func (w *WASAPI) SetDefaultInput(name string) error {
	cmd := exec.Command("powershell", "-Command",
		fmt.Sprintf(`Set-AudioDevice -InputName "%s"`, name))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set default input: %w", err)
	}
	return nil
}

// SetDefaultOutput sets the default audio output device via PowerShell.
func (w *WASAPI) SetDefaultOutput(name string) error {
	cmd := exec.Command("powershell", "-Command",
		fmt.Sprintf(`Set-AudioDevice -OutputName "%s"`, name))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set default output: %w", err)
	}
	return nil
}

// Close cleans up the WASAPI backend.
func (w *WASAPI) Close() error {
	return nil
}

// parseWASAPIDevices parses ffmpeg dshow device list output into Device structs.
func parseWASAPIDevices(output string, isInput bool) []Device {
	var devices []Device
	lines := strings.Split(output, "\n")
	isInputSection := false

	for i, line := range lines {
		if strings.Contains(line, "DirectShow audio inputs") {
			isInputSection = true
			continue
		}
		if strings.Contains(line, "DirectShow audio outputs") {
			isInputSection = false
			continue
		}
		if isInputSection && strings.Contains(line, "[") && strings.Contains(line, "]") {
			name := strings.TrimSpace(line)
			name = strings.Replace(name, "[", "", 1)
			name = strings.Replace(name, "]", "", 1)
			name = strings.TrimSpace(name)
			if name != "" {
				devices = append(devices, Device{
					Name:     name,
					Index:    i,
					IsDefault: false,
				})
			}
		}
	}
	return devices
}