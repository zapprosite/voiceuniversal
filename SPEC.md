# SPEC.md — Voice Universal

**Nome:** VoiceUniversal
** tagline:** "Fala, lê, cria — em qualquer língua, na tua máquina"
**Stack:** Go + Ollama/LLaMA + Whisper + Kokoro/TTS APIs
**Plataformas:** macOS, Windows, Linux
**GPU:** CUDA, Apple Metal, CPU fallback

---

## 1. Visão

Uma aplicação desktop local e universal que combina:
- **STT** — voz para texto (Whisper, wav2vec2, APIs)
- **LLM** — correção e humanização (LLaMA via Ollama, OpenAI API, Groq)
- **TTS** — texto para voz (Kokoro local, GlockFest, ElevenLabs, OpenAI TTS)

Tudo numa única app Go com instalador de um comando, funcionando offline.

---

## 2. Arquitetura

```
┌─────────────────────────────────────────────────────────┐
│                    VoiceUniversal CLI                     │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐              │
│  │   STT    │→ │   LLM    │→ │   TTS    │              │
│  │ whisper  │  │ llama3   │  │ kokoro   │              │
│  │ wav2vec2 │  │ gemma    │  │ glockfest│              │
│  │ deepgram │  │ openai   │  │ elevenlabs│              │
│  └──────────┘  └──────────┘  └──────────┘              │
└─────────────────────────────────────────────────────────┘
         ↑              ↑              ↑
      Microfone     Ollama/API      Headset
```

### Fluxos

| Modo | Input | STT | LLM | TTS | Output |
|------|-------|-----|-----|-----|--------|
| Voice→Text | Mic | Whisper | Llama3 PT-BR | — | Clipboard |
| Text→Speech | Selection | — | Humanizar | Kokoro | Headset |
| Voice→Speech | Mic | Whisper | Llama3 | Kokoro | Headset |
| API Mode | HTTP | External | External | External | Streaming |

---

## 3. STT — Speech to Text

### Motores Disponíveis

| Motor | GPU | CPU | Offline | Idiomas | Notas |
|-------|-----|-----|---------|---------|-------|
| **faster-whisper** | CUDA | ✅ | ✅ | 100+ | Recomendado GPU |
| **whisper.cpp** | — | ✅ | ✅ | 100+ | CPU only, Mac |
| **wav2vec2** | CUDA | ✅ | ✅ | 4 | PT-BR melhor |
| **Deepgram** | — | — | ❌ | 40+ | API key necessária |
| **OpenAI Whisper** | — | — | ❌ | 100+ | API key necessária |

### Modelos Recomendados

| Modelo | VRAM | Uso |
|--------|------|-----|
| `Systran/faster-whisper-large-v3` | 2GB | Precision alta |
| `distil-whisper-large-v3-ptbr` | 1.5GB | PT-BR otimizado |
| `whisper-small` | 500MB | CPU only |
| `wav2vec2-pt-br` | 1GB | PT-BR nativo |

---

## 4. LLM — Language Model

### Motores Disponíveis

| Motor | GPU | CPU | Offline | Notas |
|-------|-----|-----|---------|-------|
| **Ollama** | ✅ | ✅ | ✅ | Lança servidor local |
| **LLaMA.cpp** | CUDA/Metal | ✅ | ✅ | Nativo, rápido |
| **OpenAI API** | — | — | ❌ | api.openai.com |
| **Groq** | — | — | ❌ | gratuito, rápido |
| **GlockFest** | — | — | ❌ | API alternativa |

### Modelos Recomendados

| Modelo | Tamanho | VRAM | Uso |
|--------|---------|------|-----|
| `llama3-portuguese-tomcat-8b` | 8B | 6GB | PT-BR ótimo |
| `llama3.1:8b-instruct` | 8B | 6GB | Multilíngue |
| `gemma2:9b-it` | 9B | 7GB | Geral |
| `mistral-nemo:12b` | 12B | 10GB | Equilibrado |
| `qwen2.5:14b` | 14B | 12GB | Coding/PT |

---

## 5. TTS — Text to Speech

### Motores Disponíveis

| Motor | GPU | CPU | Offline | Idiomas | Notas |
|-------|-----|-----|---------|---------|-------|
| **Kokoro** | — | ✅ | ✅ | 20+ | PT-BR vozes! |
| **GlockFest TTS** | — | — | ❌ | multilíngue | API |
| **ElevenLabs** | — | — | ❌ | 30+ | API, alta qualidade |
| **OpenAI TTS** | — | — | ❌ | GPT-4o voice | API |
| **Coqui TTS** | CUDA | ✅ | ✅ | multilíngue | Offline |
| **Piper TTS** | — | ✅ | ✅ | EN/ES/PT | Offline |

### Vozes PT-BR

| Voz | Motor | Tipo |
|-----|-------|------|
| `pf_dora` | Kokoro | Feminina PT-BR |
| `pm_santa` | Kokoro | Masculino PT-BR |
| `glock_pt_female` | GlockFest | Feminina |
| `eleven_pt_br_female` | ElevenLabs | Natalia |

---

## 6. Instalação

### Requisito Único

```bash
# Um comando. Só isso.
curl -fsSL https://voiceuniversal.app/install.sh | bash
```

### Alternativa (sem curl)

1. Baixar Release de https://github.com/voiceuniversal/releases
2. Extrair ZIP para `~/VoiceUniversal`
3. Clicar `install.sh` (Linux/macOS) ou `install.bat` (Windows)

### Após Instalação

```bash
cd ~/VoiceUniversal
./voiceuniversal init     # Setup inicial
./voiceuniversal server    # Iniciar servidor
```

---

## 7. Comandos CLI

```bash
voiceuniversal --help

Commands:
  init           Inicializar (download modelos, setup)
  server         Iniciar servidor API (porta 18765)
  voice          Gravar → transcrever → corrigir → clipboard
  speak [texto]  Ler texto em voz alta
  pipe           STDIN → STT → LLM → TTS → audio output
  config         Abrir configurações
  status         Ver estado dos serviços

Flags:
  --stt MODEL   Forçar modelo STT
  --llm MODEL   Forçar modelo LLM
  --tts VOICE   Forçar voz TTS
  --no-gpu      Forçar modo CPU
  --api KEY     API key para serviços cloud
```

---

## 8. Configuração

### `~/.voiceuniversal/config.yaml`

```yaml
stt:
  engine: faster-whisper
  model: distil-whisper-large-v3-ptbr
  language: pt-BR
  gpu: auto  # auto | cuda | metal | cpu

llm:
  engine: ollama
  model: llama3-portuguese-tomcat-8b
  endpoint: http://localhost:11434
  temperature: 0.3
  # Alternativas:
  # - engine: openai | model: gpt-4o | api_key: xxx
  # - engine: groq   | model: llama-3.3-70b | api_key: xxx

tts:
  engine: kokoro
  voice: pf_dora
  endpoint: http://localhost:8880
  # Alternativas:
  # - engine: glockfest | voice: pt_female | api_key: xxx
  # - engine: elevenlabs | voice: Natalia | api_key: xxx

hotkeys:
  voice: F12
  speak: Ctrl+Shift+C
  interrupt: Ctrl+Shift+X

audio:
  input: default
  output: default
  sample_rate: 16000
```

---

## 9. Sem GPU — Modo CPU

Para utilizadores sem GPU, a app detecta automaticamente e usa:

| Componente | Modo GPU | Modo CPU |
|------------|----------|----------|
| STT | faster-whismer CUDA | whisper.cpp |
| LLM | Ollama CUDA | Ollama CPU (q4_0) |
| TTS | Kokoro | Piper TTS |

Modelos CPU recomendados:
- STT: `whisper-small` ou `whisper-base`
- LLM: `llama3.1:8b-instruct-q4_0` (quantizado)
- TTS: `piper-pt-br`

---

## 10. Alternativas de API

### Groq (Free tier — recomendado para começar)

```yaml
llm:
  engine: groq
  model: llama-3.3-70b-versatile
  api_key: gsk_xxxx  # free em console.groq.com
```

### GlockFest

```yaml
llm:
  engine: glockfest
  model: llama-3.3-70b
  api_key: gf_xxxx

tts:
  engine: glockfest
  voice: pt_female
  api_key: gf_xxxx
```

### OpenAI (backup)

```yaml
llm:
  engine: openai
  model: gpt-4o
  api_key: sk-xxxx

tts:
  engine: openai
  voice: nova
  api_key: sk-xxxx
```

---

## 11. Estrutura do Projeto

```
~/VoiceUniversal/
├── README.md
├── install.sh              # Instalador universal
├── voiceuniversal          # Binário principal (Go)
├── config.yaml             # Configuração local
├── models/                 # Modelos baixados
│   ├── whisper/           # faster-whisper models
│   ├── ollama/            # Ollama models
│   └── kokoro/            # Vozes Kokoro
├── scripts/
│   ├── install-deps.sh    # Instalar dependências
│   ├── download-models.sh # Baixar modelos
│   └── uninstall.sh       # Desinstalar
├── api/                   # Servidor HTTP
│   └── server.go
├── stt/                   # Speech to Text
│   ├── whisper.go
│   ├── whisper_cpp.go
│   └── deepgram.go
├── llm/                   # Language Model
│   ├── ollama.go
│   ├── openai.go
│   └── groq.go
├── tts/                   # Text to Speech
│   ├── kokoro.go
│   ├── elevenlabs.go
│   └── glockfest.go
├── audio/                 # Audio I/O
│   ├── pulse.go
│   ├── wasapi.go
│   └── coreaudio.go
└── ui/                    # System tray UI
    └── tray.go
```

---

## 12. Plataformas — Detalhes

### Linux

- **Audio:** PipeWire (pw-play), PulseAudio fallback
- **Hotkeys:** gsettings/dconf
- **Tray:** AppIndicator / libappindicator
- **Instalador:** `.deb` + `.AppImage`

### macOS

- **Audio:** CoreAudio
- **Hotkeys:** Carbon HotKeys
- **Tray:** NSStatusItem
- **Instalador:** `.dmg` + Homebrew

### Windows

- **Audio:** WASAPI
- **Hotkeys:** RegisterHotKey
- **Tray:** System Tray API
- **Instalador:** `.exe` NSIS + `.msi`

---

## 13. Setup Inicial — "Criança consegue"

```
┌─────────────────────────────────────────────────────────┐
│           🎤 VoiceUniversal — Setup Inicial              │
│                                                         │
│  Olá! Vamos configurar a tua assistente de voz.         │
│                                                         │
│  1. Tens GPU?                                           │
│     [ ] Sim (NVIDIA CUDA)                               │
│     [ ] Sim (Apple Silicon)                             │
│     [ ] Não / Não sei                                   │
│                                                         │
│  2. Queres usar modelos LOCAIS (grátis, offline) ou     │
│     APIs (mais potente, precisa de internet)?           │
│     [ ] Modelos LOCAIS (recomendado)                    │
│     [ ] APIs (Groq/OpenAI)                              │
│                                                         │
│  3. Qual o teu idioma principal?                        │
│     [ ] Português (BR) ← Recomendado                    │
│     [ ] English                                         │
│     [ ] Español                                         │
│                                                         │
│               [ Continuar → ]                            │
└─────────────────────────────────────────────────────────┘
```

O instalador:
1. Deteta OS + GPU
2. Baixa binários necessários
3. Baixa modelos (com progresso)
4. Cria atalhos no desktop
5. Configura hotkeys
6. Testa audio input/output

---

## 14. Teste de Aceitação

### Essencial

- [ ] `./voiceuniversal voice` — Fala, transcreve, cola no clipboard
- [ ] `./voiceuniversal speak "Olá mundo"` — Lê texto em voz alta
- [ ] System tray icon aparece
- [ ] Hotkeys funcionam (F12 = voice, Ctrl+Shift+C = speak)

### CPU Only

- [ ] Deteta ausência de GPU
- [ ] Usa whisper.cpp em vez de faster-whisper
- [ ] Usa Ollama CPU em vez de CUDA

### API Fallback

- [ ] Se Ollama offline, tenta Groq
- [ ] Se Kokoro offline, tenta GlockFest
- [ ] Mensagem clara quando API key necessária

---

## 15. Roadmap

| Fase | Conteúdo | Prioridade |
|------|----------|------------|
| **v0.1** | CLI básico: voice + speak + config | 🔴 NOW |
| **v0.2** | System tray + hotkeys cross-platform | 🟡 |
| **v0.3** | Ollama integrado (auto-download) | 🟡 |
| **v0.4** | Kokoro TTS local | 🟢 |
| **v0.5** | Groq/GlockFest API fallbacks | 🟢 |
| **v1.0** | Instalador de um comando | 🟣 |
