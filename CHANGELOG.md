# Changelog — VoiceUniversal

All notable changes will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [0.1.0] — 2026-04-10

### Added

- **CLI** with 7 commands: `init`, `voice`, `speak`, `pipe`, `server`, `config`, `status`
- **STT Engines**: faster-whisper, whisper.cpp, wav2vec2, Deepgram
- **LLM Engines**: Ollama, OpenAI, Groq, GlockFest
- **TTS Engines**: Kokoro, ElevenLabs, GlockFest, Piper
- **Audio I/O**: PipeWire, PulseAudio, CoreAudio, WASAPI, FFmpeg fallback
- **System Tray**: cross-platform tray icon
- **Hotkeys**: global hotkey support (F12, Ctrl+Shift+C)
- **PT-BR Humanization**: prompt that reads like a book, skips code blocks
- **Cross-platform**: Linux, macOS, Windows support
- **CPU Fallback**: automatic detection and fallback for non-GPU systems
- **API Server**: HTTP server on port 18765 for integration

### Features

- `./voiceuniversal voice` — record → transcribe → clipboard
- `./voiceuniversal speak "text"` — text to speech with humanization
- `./voiceuniversal pipe` — STDIN → STT → LLM → TTS pipeline
- `./voiceuniversal server` — HTTP API server
- `./voiceuniversal config` — interactive config editor

### Installation

```bash
# One-line install (Linux/macOS)
curl -fsSL https://voiceuniversal.app/install.sh | bash

# Windows
# Download from Releases and run install.bat
```

## [Unreleased]

### Planned

- [ ] Homebrew tap for macOS
- [ ] Winget package for Windows
- [ ] Native installer (.deb, .rpm, .msi)
- [ ] GUI window mode
- [ ] Video support (subtitle generation)
- [ ] Streaming TTS
- [ ] WebUI dashboard
