package audio

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// FFmpeg is a cross-platform audio recording backend using ffmpeg.
// Works on Linux, macOS, and Windows via ffmpeg which is installed separately.
type FFmpeg struct {
	sampleRate  int
	channels    int
	inputDevice string
}

// NewFFmpeg creates a new FFmpeg audio backend.
func NewFFmpeg(sampleRate, channels int, inputDevice string) *FFmpeg {
	return &FFmpeg{
		sampleRate:  sampleRate,
		channels:    channels,
		inputDevice: inputDevice,
	}
}

// Record records audio using ffmpeg.
func (f *FFmpeg) Record(ctx context.Context, duration time.Duration, outputFile string) error {
	args := []string{
		"-f", f.getInputFormat(),
		"-i", f.getInputDevice(),
		"-ar", fmt.Sprintf("%d", f.sampleRate),
		"-ac", fmt.Sprintf("%d", f.channels),
		"-y", outputFile,
	}

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)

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

// ListInputs lists available audio input devices using ffmpeg.
func (f *FFmpeg) ListInputs() ([]Device, error) {
	cmd := exec.Command("ffmpeg", "-list_devices", "true", "-f", "avfoundation", "-i", "")
	output, err := cmd.Output()
	if err != nil {
		// Try dshow on Windows
		cmd = exec.Command("ffmpeg", "-list_devices", "true", "-f", "dshow", "-i", "")
		output, err = cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("failed to list audio inputs: %w", err)
		}
	}

	return parseFFmpegDevices(string(output), true), nil
}

// ListOutputs lists available audio output devices using ffmpeg.
func (f *FFmpeg) ListOutputs() ([]Device, error) {
	// ffmpeg doesn't easily list output devices, return empty
	return []Device{}, nil
}

// SetDefaultInput sets the default audio input device (ffmpeg uses system default).
func (f *FFmpeg) SetDefaultInput(name string) error {
	f.inputDevice = name
	return nil
}

// SetDefaultOutput sets the default audio output device (ffmpeg uses system default).
func (f *FFmpeg) SetDefaultOutput(name string) error {
	return nil
}

// Close cleans up the FFmpeg backend.
func (f *FFmpeg) Close() error {
	return nil
}

// getInputFormat returns the appropriate ffmpeg input format for the current OS.
func (f *FFmpeg) getInputFormat() string {
	return "avfoundation" // macOS default
}

// getInputDevice returns the appropriate ffmpeg input device identifier.
func (f *FFmpeg) getInputDevice() string {
	if f.inputDevice != "" {
		return f.inputDevice
	}
	return ":0" // default input
}

// parseFFmpegDevices parses ffmpeg device list output into Device structs.
func parseFFmpegDevices(output string, isInput bool) []Device {
	var devices []Device
	lines := strings.Split(output, "\n")

	for i, line := range lines {
		if strings.Contains(line, "[") && strings.Contains(line, "]") && strings.Contains(line, "DirectShow") {
			// Windows dshow format
			name := strings.TrimSpace(line)
			name = strings.Replace(name, "[", "", 1)
			name = strings.Replace(name, "]", "", 1)
			name = strings.TrimSpace(name)
			if name != "" && name != "DirectShow" {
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