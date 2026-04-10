# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 0.1.x   | :white_check_mark: |

## Reporting a Vulnerability

If you discover a security vulnerability, please **do not** open a public issue.

Instead, email: `security@voiceuniversal.app`

Expected response time: **48 hours**

What to include:
- Description of the vulnerability
- Steps to reproduce
- Potential impact
- Suggested fix (if any)

## Security Best Practices

### API Keys

- Never commit API keys to the repository
- Use environment variables or `~/.voiceuniversal/config.yaml` (excluded from git)
- Rotate API keys regularly

### Local Services

- Ollama, Kokoro, and Whisper run locally on `localhost`
- Do not expose these ports to the public internet without authentication
- Use firewall rules to restrict access

### Audio Recording

- Audio is processed locally — never sent to third parties without consent
- Recordings are temporary and deleted after processing
