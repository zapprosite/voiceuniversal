# VoiceUniversal

> **Fala, lê, cria — em qualquer língua, na tua máquina**

<!-- BADGES -->
[![GitHub Stars](https://img.shields.io/github/stars/voiceuniversal/voiceuniversal?style=flat-square)](https://github.com/voiceuniversal/voiceuniversal/stargazers)
[![Version](https://img.shields.io/badge/version-0.1.0-blue?style=flat-square)](https://github.com/voiceuniversal/voiceuniversal/releases)
[![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)](LICENSE)
[![Platforms](https://img.shields.io/badge/Platforms-Linux%20|%20macOS%20|%20Windows-blue?style=flat-square)](https://github.com/voiceuniversal/voiceuniversal/releases)
[![Build](https://img.shields.io/github/actions/workflow/status/voiceuniversal/voiceuniversal/build.yml?style=flat-square)](https://github.com/voiceuniversal/voiceuniversal/actions)

---

## Quick Start — Install in 30 Seconds

```bash
# Linux / macOS (one line)
curl -fsSL https://voiceuniversal.app/install.sh | bash

# Windows (PowerShell admin)
irm https://voiceuniversal.app/install.ps1 | iex

# macOS Homebrew
brew install voiceuniversal/voiceuniversal

# Windows Winget
winget install voiceuniversal
```

> **That's it.** The installer detects your OS, GPU, and sets up everything.

---

## What It Does

```
┌─────────────┐    ┌─────────┐    ┌─────────┐    ┌─────────┐
│   Microfone │───▶│   STT   │───▶│   LLM   │───▶│   TTS   │
│   (voz)    │    │ Whisper │    │ llama3  │    │  Kokoro │
└─────────────┘    └─────────┘    └─────────┘    └─────────┘
                                               │
                                          Headset
```

**VoiceUniversal** combines Speech-to-Text, Language Models, and Text-to-Speech in a single universal CLI. Reads like a human, supports PT-BR natively, works offline.

| Mode | Command | Description |
|------|---------|-------------|
| **Voice** | `voiceuniversal voice` | Speak → transcribed → clipboard |
| **Speak** | `voiceuniversal speak "text"` | Text → natural voice reading |
| **Pipe** | `echo "text" \| voiceuniversal pipe` | Full pipeline: STT→LLM→TTS |
| **API Server** | `voiceuniversal server` | HTTP API on port 18765 |

---

## Features

### STT — Speech to Text

| Engine | Type | Notes |
|--------|------|-------|
| **faster-whisper** | GPU/CPU | ⚡ Fast, accurate |
| whisper.cpp | CPU | 📦 No GPU needed |
| wav2vec2 | Local | 🇧🇷 PT-BR optimized |
| Deepgram | API | ☁️ Cloud |
| OpenAI Whisper | API | ☁️ Cloud |

### LLM — Language Model

| Engine | Type | Notes |
|--------|------|-------|
| **Ollama** | Local | 🆓 Free, private |
| Groq | API | ⚡ Free tier (30 req/min) |
| OpenAI | API | 💰 GPT-4o |
| GlockFest | API | 💰 Alternative |

### TTS — Text to Speech

| Engine | Type | Notes |
|--------|------|-------|
| **Kokoro** | Local | 🇧🇷 **PT-BR voices: pf_dora, pm_santa** |
| ElevenLabs | API | 💰 High quality |
| GlockFest | API | 💰 Multi-language |
| Piper | Local | 📦 Offline CPU |

---

## Install

### Linux

```bash
# One-line (recommended)
curl -fsSL https://voiceuniversal.app/install.sh | bash

# Or download manually
wget https://github.com/voiceuniversal/releases/latest/download/voiceuniversal-linux-amd64.tar.gz
tar -xzf voiceuniversal-linux-amd64.tar.gz
./install.sh
```

### macOS

```bash
# One-line (recommended)
curl -fsSL https://voiceuniversal.app/install.sh | bash

# Homebrew
brew install voiceuniversal/voiceuniversal/voiceuniversal

# Or download
curl -L https://github.com/voiceuniversal/releases/latest/download/voiceuniversal-macos-arm64.tar.gz
```

### Windows

```powershell
# PowerShell (as Administrator)
irm https://voiceuniversal.app/install.ps1 | iex

# Winget
winget install voiceuniversal

# Or download .exe from Releases
# https://github.com/voiceuniversal/releases
```

---

## Configuration

Config file: `~/.voiceuniversal/config.yaml`

```yaml
stt:
  engine: faster-whisper
  model: distil-whisper-large-v3-ptbr
  language: pt-BR
  gpu: auto

llm:
  engine: ollama
  model: llama3-portuguese-tomcat-8b
  endpoint: http://localhost:11434
  temperature: 0.3

tts:
  engine: kokoro
  voice: pf_dora  # female PT-BR
  endpoint: http://localhost:8880

hotkeys:
  voice: F12
  speak: Ctrl+Shift+C
  interrupt: Ctrl+Shift+X
```

### Using Cloud APIs (No GPU Required)

```yaml
# Groq — Free tier, fast
llm:
  engine: groq
  model: llama-3.3-70b-versatile
  api_key: gsk_xxxx  # console.groq.com

# ElevenLabs — High quality TTS
tts:
  engine: elevenlabs
  voice: Natalia
  api_key: sk_xxxx
```

---

## Usage Examples

```bash
# Speak text aloud
voiceuniversal speak "Olá, tudo bem? Isto é um teste."

# Voice recording → transcription
voiceuniversal voice
# Press F12 to record, F12 again to stop → text copied to clipboard

# Full pipeline (text → humanize → speak)
echo "CAPÍTULO 1\n• Introdução\n• Conclusão" | voiceuniversal pipe

# Start API server
voiceuniversal server
# Then: curl -X POST http://localhost:18765/v1/speak -d '{"text":"Olá"}'

# Check status
voiceuniversal status
```

---

## No GPU? No Problem!

VoiceUniversal auto-detects your hardware and uses the best option:

| Component | With GPU | Without GPU |
|-----------|----------|-------------|
| STT | faster-whisper CUDA | whisper.cpp |
| LLM | Ollama CUDA (6GB VRAM) | Ollama CPU (q4_0, 4GB RAM) |
| TTS | Kokoro local | Piper TTS |

---

## Uninstall

```bash
# Linux/macOS
./voiceuniversal uninstall

# Or manually
rm -rf ~/.voiceuniversal
rm -f ~/.local/bin/voiceuniversal

# Windows
# Delete folder and %LOCALAPPDATA%\voiceuniversal
```

---

## FAQ

**Q: Does it work offline?**
> Yes! With Ollama + Kokoro local, everything runs without internet.

**Q: Does it support PT-BR?**
> Yes! Native PT-BR voices (pf_dora, pm_santa), PT-BR Whisper model, and Portuguese LLM.

**Q: How to update?**
```bash
# Linux/macOS
curl -fsSL https://voiceuniversal.app/install.sh | bash

# Windows
irm https://voiceuniversal.app/install.ps1 | iex
```

**Q: How to uninstall?**
```bash
rm -rf ~/.voiceuniversal ~/.local/bin/voiceuniversal
```

**Q: Works on Windows without WSL?**
> Yes! Native Windows build with WASAPI audio.

---

## Contributing

Contributions welcome! See [CONTRIBUTING.md](CONTRIBUTING.md).

```bash
# Dev setup
git clone https://github.com/voiceuniversal/voiceuniversal
cd voiceuniversal
make dev

# Test
make test
```

---

## License

MIT — see [LICENSE](LICENSE)

---

## Links

| Resource | URL |
|----------|-----|
| GitHub | https://github.com/voiceuniversal/voiceuniversal |
| Releases | https://github.com/voiceuniversal/voiceuniversal/releases |
| Docs | https://voiceuniversal.app/docs |
| Issues | https://github.com/voiceuniversal/voiceuniversal/issues |
| Discussions | https://github.com/voiceuniversal/voiceuniversal/discussions |
