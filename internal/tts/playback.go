package tts

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// PlayMP3 plays MP3 audio bytes using the best available player on the current OS.
// outputDevice selects the target device (empty = default).
func PlayMP3(ctx context.Context, audio []byte, outputDevice string) error {
	// Write to a temp file to avoid stdin issues with some players
	tmpDir := os.TempDir()
	tmpFile := filepath.Join(tmpDir, "voiceuniversal-playback.mp3")

	if err := os.WriteFile(tmpFile, audio, 0600); err != nil {
		return fmt.Errorf("playback: write temp file: %w", err)
	}
	defer os.Remove(tmpFile)

	return playFile(ctx, tmpFile, outputDevice)
}

// playFile plays a audio file using the best available player.
func playFile(ctx context.Context, path string, outputDevice string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		cmd = linuxPlayer(ctx, path, outputDevice)
	case "darwin":
		cmd = darwinPlayer(ctx, path)
	case "windows":
		cmd = windowsPlayer(ctx, path)
	default:
		return fmt.Errorf("playback: unsupported OS %q", runtime.GOOS)
	}

	if cmd == nil {
		return fmt.Errorf("playback: no player available")
	}

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("playback: %s: %w", cmd.String(), err)
	}
	return nil
}

// linuxPlayer returns the best available Linux audio player.
func linuxPlayer(ctx context.Context, path string, outputDevice string) *exec.Cmd {
	// Try PipeWire first, then PulseAudio, then ALSA
	players := []string{"pw-play", "paplay", "aplay"}

	for _, player := range players {
		if _, err := exec.LookPath(player); err == nil {
			args := []string{player}
			switch player {
			case "pw-play", "paplay":
				if outputDevice != "" {
					args = append(args, "--device", outputDevice)
				}
			case "aplay":
				if outputDevice != "" {
					args = append(args, "-D", outputDevice)
				}
			}
			args = append(args, path)
			return exec.CommandContext(ctx, player, args...)
		}
	}

	// Fallback: try ffmpeg to convert and play via ALSA
	if path, err := exec.LookPath("ffplay"); err == nil {
		return exec.CommandContext(ctx, "ffplay", "-nodisp", "-autoexit", path)
	}

	// Last resort: mpg123
	if path, err := exec.LookPath("mpg123"); err == nil {
		return exec.CommandContext(ctx, "mpg123", "-q", path)
	}

	return nil
}

// darwinPlayer returns the macOS audio player (afplay).
func darwinPlayer(ctx context.Context, path string) *exec.Cmd {
	return exec.CommandContext(ctx, "afplay", path)
}

// windowsPlayer returns the Windows audio player via PowerShell.
func windowsPlayer(ctx context.Context, path string) *exec.Cmd {
	// Use PowerShell to play audio via SoundPlayer
	script := fmt.Sprintf(`[System.Media.SoundPlayer]::new(%q).PlaySync()`, path)
	return exec.CommandContext(ctx, "powershell", "-NoProfile", "-Command", script)
}

// Players returns the list of available audio players for the current OS.
func Players() []string {
	var list []string

	switch runtime.GOOS {
	case "linux":
		for _, p := range []string{"pw-play", "paplay", "aplay", "ffplay", "mpg123"} {
			if _, err := exec.LookPath(p); err == nil {
				list = append(list, p)
			}
		}
	case "darwin":
		if _, err := exec.LookPath("afplay"); err == nil {
			list = append(list, "afplay")
		}
	case "windows":
		if _, err := exec.LookPath("powershell"); err == nil {
			list = append(list, "powershell")
		}
	}

	return list
}

// GetDurationEstimate returns an approximate audio duration in seconds.
// This is a rough estimate: assumes ~128kbps average bitrate for MP3.
func GetDurationEstimate(audioLen int) float64 {
	// 128kbps = 16000 bytes per second
	const bytesPerSecond = 16000.0
	if audioLen <= 0 {
		return 0
	}
	return float64(audioLen) / bytesPerSecond
}

// SaveMP3 saves MP3 bytes to a file and returns the path.
func SaveMP3(audio []byte, destPath string) error {
	return os.WriteFile(destPath, audio, 0600)
}

// ReadMP3 reads MP3 bytes from a file.
func ReadMP3(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// Buffer returns a new bytes.Buffer containing the audio.
func Buffer(audio []byte) *bytes.Buffer {
	return bytes.NewBuffer(audio)
}