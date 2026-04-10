#!/bin/bash
# Download Whisper and LLaMA models for offline use

set -e

MODELS_DIR="${HOME}/.voiceuniversal/models"

echo "Downloading models to ${MODELS_DIR}..."

# faster-whisper models
pip install faster-whisper
# Model downloads automatically on first use

# Ollama models
echo "Pulling Ollama models..."
ollama pull llama3-portuguese-tomcat-8b
ollama pull faster-whisper-large-v3

# Kokoro voices
mkdir -p ${MODELS_DIR}/kokoro
# Voices stored in container, no separate download

echo "Done!"
