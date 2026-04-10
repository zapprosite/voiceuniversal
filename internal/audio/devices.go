package audio

import (
	"fmt"
	"os/exec"
	"strings"
)

// ListInputDevices returns a list of available audio input devices.
// It uses platform-specific commands: pw-record, pactl, system_profiler, or ffmpeg.
func ListInputDevices() ([]Device, error) {
	os := DetectOS()

	switch os {
	case "linux":
		return listLinuxInputs()
	case "darwin":
		return listDarwinInputs()
	case "windows":
		return listWindowsInputs()
	default:
		return nil, fmt.Errorf("unsupported OS: %s", os)
	}
}

// ListOutputDevices returns a list of available audio output devices.
func ListOutputDevices() ([]Device, error) {
	os := DetectOS()

	switch os {
	case "linux":
		return listLinuxOutputs()
	case "darwin":
		return listDarwinOutputs()
	case "windows":
		return listWindowsOutputs()
	default:
		return nil, fmt.Errorf("unsupported OS: %s", os)
	}
}

// listLinuxInputs lists audio inputs on Linux using pw-record or pactl.
func listLinuxInputs() ([]Device, error) {
	// Try pw-record first
	cmd := exec.Command("pw-record", "--list-targets")
	output, err := cmd.Output()
	if err == nil {
		devices := parsePipeWireDevices(string(output))
		if len(devices) > 0 {
			return devices, nil
		}
	}

	// Fall back to pactl
	cmd = exec.Command("pactl", "list", "short", "sources")
	output, err = cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list Linux inputs: %w", err)
	}

	return parsePulseDevices(string(output)), nil
}

// listLinuxOutputs lists audio outputs on Linux using pw-play or pactl.
func listLinuxOutputs() ([]Device, error) {
	// Try pw-play first
	cmd := exec.Command("pw-play", "--list-targets")
	output, err := cmd.Output()
	if err == nil {
		devices := parsePipeWireDevices(string(output))
		if len(devices) > 0 {
			return devices, nil
		}
	}

	// Fall back to pactl
	cmd = exec.Command("pactl", "list", "short", "sinks")
	output, err = cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list Linux outputs: %w", err)
	}

	return parsePulseDevices(string(output)), nil
}

// listDarwinInputs lists audio inputs on macOS using system_profiler.
func listDarwinInputs() ([]Device, error) {
	cmd := exec.Command("system_profiler", "SPAudioDataType")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list macOS inputs: %w", err)
	}

	return parseCoreAudioDevices(string(output), true), nil
}

// listDarwinOutputs lists audio outputs on macOS using system_profiler.
func listDarwinOutputs() ([]Device, error) {
	cmd := exec.Command("system_profiler", "SPAudioDataType")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list macOS outputs: %w", err)
	}

	return parseCoreAudioDevices(string(output), false), nil
}

// listWindowsInputs lists audio inputs on Windows using ffmpeg.
func listWindowsInputs() ([]Device, error) {
	cmd := exec.Command("ffmpeg", "-list_devices", "true", "-f", "dshow", "-i", "dummy")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list Windows inputs: %w", err)
	}

	return parseWASAPIDevices(string(output), true), nil
}

// listWindowsOutputs lists audio outputs on Windows.
func listWindowsOutputs() ([]Device, error) {
	// ffmpeg doesn't easily enumerate output devices
	return []Device{}, nil
}

// parseDeviceString parses a simple newline-separated list of device names.
func parseDeviceString(output string) []Device {
	var devices []Device
	lines := strings.Split(output, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			devices = append(devices, Device{
				Name:     line,
				Index:    i,
				IsDefault: false,
			})
		}
	}
	return devices
}