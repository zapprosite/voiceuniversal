# Contributing to VoiceUniversal

Thank you for your interest in contributing!

## Quick Start

```bash
# Fork the repo
git clone https://github.com/YOUR_USER/voiceuniversal
cd voiceuniversal

# Dev mode
make dev

# Test
make test
```

## Ways to Contribute

- **Bug reports** — Open an issue with `bug` label
- **Features** — Open an issue with `enhancement` label
- **Docs** — PRs for README improvements welcome
- **Translations** — Help translate docs to your language

## Development

### Prerequisites

| Tool | Install |
|------|---------|
| Go 1.23+ | [go.dev/dl](https://go.dev/dl) |
| Git | [git-scm.com](https://git-scm.com) |

### Local Services (for full testing)

```bash
# Ollama (LLM)
ollama serve
ollama pull llama3-portuguese-tomcat-8b

# Kokoro (TTS) — Docker required
docker run -p 8880:8880 ghcr.io/remsky/kokoro-onnx

# Whisper API (STT)
pip install faster-whisper
python3 -m faster_whisper --model large-v3
```

### Testing

```bash
make test        # Unit tests
make test-all    # Full test suite
```

### Code Style

```bash
make fmt         # Format code
make lint        # Lint check
make vet         # Go vet
```

## Commit Messages

Format: `type(scope): description`

Types: `feat`, `fix`, `docs`, `refactor`, `test`, `chore`

Examples:
```
feat(stt): add faster-whisper CUDA support
fix(tts): correct piper fallback on Windows
docs(readme): add Windows install instructions
```

## Pull Request Process

1. Fork and create a branch: `git checkout -b feature/my-feature`
2. Make changes and commit
3. Push: `git push origin feature/my-feature`
4. Open a PR with description of what changed

## Labels

| Label | Meaning |
|-------|---------|
| `good first issue` | Easy entry point for new contributors |
| `bug` | Bug fix needed |
| `enhancement` | New feature |
| `question` | Questions or discussion |

## Code of Conduct

This project follows the [Contributor Covenant](https://www.contributor-covenant.org/).

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
