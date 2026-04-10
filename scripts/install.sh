#!/usr/bin/env bash
#
# VoiceUniversal — One-line install script
# Usage: curl -fsSL https://voiceuniversal.app/install.sh | bash
#
# Supports: Linux (x86_64, arm64), macOS (Intel, Apple Silicon), Windows (WSL, Git Bash)
#

set -euo pipefail

# ─── Version ────────────────────────────────────────────────────────────────────
VERSION="${VERSION:-0.1.0}"
REPO="voiceuniversal/voiceuniversal"
INSTALL_URL="https://github.com/${REPO}/releases/latest"
CONFIG_URL="https://raw.githubusercontent.com/${REPO}/main/scripts/config.yaml"

# ─── Colors ────────────────────────────────────────────────────────────────────
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
BOLD='\033[1m'
NC='\033[0m'

info()    { echo -e "${BLUE}[info]${NC} $1"; }
success() { echo -e "${GREEN}[ OK ]${NC} $1"; }
warn()    { echo -e "${YELLOW}[warn]${NC} $1"; }
error()   { echo -e "${RED}[ERROR]${NC} $1"; }

# ─── Helpers ───────────────────────────────────────────────────────────────────
is_macos()    { [[ "$OSTYPE" == "darwin"* ]]; }
is_linux()    { [[ "$OSTYPE" == "linux-gnu"* ]] || [[ "$OSTYPE" == "linux-musl"* ]]; }
is_wsl()      { grep -qi microsoft /proc/version 2>/dev/null; }
has_gpu()     { command -v nvidia-smi &>/dev/null && nvidia-smi &>/dev/null; }
has_brew()    { command -v brew &>/dev/null; }
has_sudo()    { command -v sudo &>/dev/null; }

# ─── Detect ─────────────────────────────────────────────────────────────────────
detect_os() {
    if is_macos; then
        echo "macos"
    elif is_linux; then
        echo "linux"
    else
        echo "unsupported"
    fi
}

detect_arch() {
    local arch
    arch=$(uname -m)
    case "$arch" in
        x86_64)  echo "amd64" ;;
        aarch64|arm64) echo "arm64" ;;
        *)        echo "amd64" ;;
    esac
}

detect_gpu() {
    if has_gpu; then
        echo "nvidia"
    elif is_macos; then
        echo "apple_silicon"
    else
        echo "cpu"
    fi
}

# ─── Prereqs ───────────────────────────────────────────────────────────────────
check_prereqs() {
    info "Checking prerequisites..."

    # curl is required
    if ! command -v curl &>/dev/null; then
        error "curl is required but not installed."
        info "Install with:"
        is_macos && info "  brew install curl" || info "  sudo apt install curl"
        exit 1
    fi

    # Git is recommended
    if ! command -v git &>/dev/null; then
        warn "git not found — some features may not work"
    fi

    success "Prerequisites OK"
}

# ─── Download ──────────────────────────────────────────────────────────────────
download_binary() {
    local os=$1
    local arch=$2
    local version=$3

    info "Downloading VoiceUniversal v${version} for ${os}/${arch}..."

    local filename="voiceuniversal-${version}-${os}-${arch}.tar.gz"
    local url="${INSTALL_URL}/download/${version}/${filename}"

    local tmp_dir
    tmp_dir=$(mktemp -d)
    local tmp_file="${tmp_dir}/${filename}"

    # Download with resume
    curl -fSL --progress-bar -o "$tmp_file" "$url"

    # Verify it's a valid archive
    if [[ ! -s "$tmp_file" ]]; then
        error "Download failed — file is empty"
        exit 1
    fi

    info "Extracting..."
    tar xzf "$tmp_file" -C "$tmp_dir"

    # Find the binary
    local binary
    binary=$(find "$tmp_dir" -type f -executable -name "voiceuniversal*" 2>/dev/null | head -1)

    if [[ -z "$binary" ]]; then
        error "Binary not found in archive"
        ls -la "$tmp_dir"
        exit 1
    fi

    # Install to ~/.local/bin
    local install_dir="${HOME}/.local/bin"
    mkdir -p "$install_dir"

    local install_path="${install_dir}/$(basename "$binary")"
    cp "$binary" "$install_path"
    chmod +x "$install_path"

    # Cleanup
    rm -rf "$tmp_dir"

    success "Installed to ${install_path}"
    echo "$install_path"
}

# ─── Config ─────────────────────────────────────────────────────────────────────
setup_config() {
    local config_dir="${HOME}/.voiceuniversal"
    local config_file="${config_dir}/config.yaml"

    mkdir -p "$config_dir"

    if [[ -f "$config_file" ]]; then
        warn "Config already exists at ${config_file}"
        info "Skipping config creation (backup existing to avoid losing settings)"
        return
    fi

    info "Creating default config at ${config_file}..."

    cat > "$config_file" << 'EOF'
# VoiceUniversal — Configuration
# Docs: https://github.com/voiceuniversal/voiceuniversal#configuration

stt:
  engine: faster-whisper  # faster-whisper | whisper.cpp | wav2vec2 | deepgram
  model: distil-whisper-large-v3-ptbr
  language: pt-BR
  gpu: auto  # auto | cuda | metal | cpu

llm:
  engine: ollama  # ollama | openai | groq | glockfest
  model: llama3-portuguese-tomcat-8b
  endpoint: http://localhost:11434
  temperature: 0.3
  # api_key: ""  # For cloud APIs (groq, openai, glockfest)

tts:
  engine: kokoro  # kokoro | elevenlabs | glockfest | piper
  voice: pf_dora  # pf_dora (female PT-BR), pm_santa (male PT-BR)
  endpoint: http://localhost:8880
  # api_key: ""  # For cloud TTS (elevenlabs, glockfest)

audio:
  input: default
  output: default
  sample_rate: 16000

hotkeys:
  voice: F12
  speak: Ctrl+Shift+C
  interrupt: Ctrl+Shift+X
EOF

    success "Config created"
}

# ─── Shell integration ─────────────────────────────────────────────────────────
setup_shell() {
    local shell_name
    shell_name=$(basename "$SHELL")

    # Add to PATH if not already there
    local bin_path='${HOME}/.local/bin'
    local rc_file=""

    case "$shell_name" in
        zsh) rc_file="${HOME}/.zshrc" ;;
        bash) rc_file="${HOME}/.bashrc" ;;
        fish) rc_file="${HOME}/.config/fish/config.fish" ;;
        *) return ;;
    esac

    if [[ -n "$rc_file" ]] && [[ -f "$rc_file" ]]; then
        if ! grep -q ".local/bin" "$rc_file" 2>/dev/null; then
            info "Adding ~/.local/bin to PATH in ${rc_file}..."
            echo "" >> "$rc_file"
            echo "# VoiceUniversal" >> "$rc_file"
            echo "export PATH=\"\${HOME}/.local/bin:\$PATH\"" >> "$rc_file"
            success "Shell PATH updated"
        fi
    fi
}

# ─── Local services check ──────────────────────────────────────────────────────
check_services() {
    info "Checking local services..."

    # Ollama
    if curl -s --max-time 2 http://localhost:11434/api/tags >/dev/null 2>&1; then
        success "Ollama is running at localhost:11434"
    else
        warn "Ollama is not running. Install with:"
        is_macos && info "  brew install ollama" || info "  curl -fsSL https://ollama.ai/install.sh | bash"
    fi

    # Kokoro
    if curl -s --max-time 2 http://localhost:8880/health >/dev/null 2>&1; then
        success "Kokoro TTS is running at localhost:8880"
    else
        warn "Kokoro TTS is not running. Start with:"
        info "  docker run -p 8880:8880 ghcr.io/remsky/kokoro-onnx"
    fi
}

# ─── Usage ──────────────────────────────────────────────────────────────────────
usage() {
    cat << 'EOF'
VoiceUniversal — One-line install

Usage:
  curl -fsSL https://voiceuniversal.app/install.sh | bash

Options:
  VERSION=0.2.0  curl ...   # Install specific version
  DEST=~/.local/bin          # Install location (default: ~/.local/bin)

Requirements:
  - curl
  - Git (recommended)
  - For full features: Ollama + Kokoro (see docs)

Supported:
  - Linux (x86_64, arm64)
  - macOS (Intel, Apple Silicon)
  - Windows (WSL2 or Git Bash)

Docs: https://github.com/voiceuniversal/voiceuniversal
EOF
}

# ─── Main ─────────────────────────────────────────────────────────────────────
main() {
    echo ""
    echo -e "${BOLD}VoiceUniversal v${VERSION}${NC}"
    echo -e "${BOLD}==================${NC}"
    echo ""

    # Parse flags
    while [[ $# -gt 0 ]]; do
        case $1 in
            -h|--help) usage; exit 0 ;;
            -v|--version) echo "v${VERSION}"; exit 0 ;;
            *) shift ;;
        esac
    done

    local os
    local arch
    local gpu

    os=$(detect_os)
    arch=$(detect_arch)
    gpu=$(detect_gpu)

    if [[ "$os" == "unsupported" ]]; then
        error "Unsupported OS: $OSTYPE"
        info "Supported: Linux, macOS, Windows (WSL2 or Git Bash)"
        exit 1
    fi

    info "Detected: ${BOLD}${os}/${arch}${NC} | GPU: ${BOLD}${gpu}${NC}"
    echo ""

    check_prereqs

    local install_path
    install_path=$(download_binary "$os" "$arch" "$VERSION")

    setup_config
    setup_shell
    check_services

    echo ""
    echo -e "${GREEN}${BOLD}VoiceUniversal installed!${NC}${NC}"
    echo ""
    echo "Next steps:"
    echo "  1. Start Ollama:   ${BOLD}ollama serve${NC}"
    echo "  2. Pull model:     ${BOLD}ollama pull llama3-portuguese-tomcat-8b${NC}"
    echo "  3. Start server:   ${BOLD}${install_path} server${NC}"
    echo "  4. Try it:         ${BOLD}${install_path} speak 'Olá mundo'${NC}"
    echo ""
    echo "Docs: https://github.com/voiceuniversal/voiceuniversal"
    echo ""
}

main "$@"
