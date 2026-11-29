# 📖 Whisper AI - GO — Complete User Manual

[🇺🇸 English](USER_GUIDE.md) | [🇧🇷 Português (Brasil)](USER_GUIDE_PT.md) | [🇪🇸 Español](USER_GUIDE_ES.md)

Welcome to the **Whisper AI - GO** user manual — the Golang twin of **Whisper AI - PI**, powered by **Go**, **`whisper.cpp`**, **FFmpeg**, and **Ollama**.

---

## 1. Installation & Building `whisper.cpp`
1. Clone and build `whisper.cpp` + download a model:
   ```bash
   chmod +x scripts/setup_whisper_cpp.sh scripts/install_integration.sh
   ./scripts/setup_whisper_cpp.sh large-v3-turbo
   ```
2. Build the Go binaries and install desktop shortcuts:
   ```bash
   make all
   ./scripts/install_integration.sh
   ```

## 2. Three Available Interfaces
- **Fyne Desktop (`whisper-fyne`):** Native 100% Go desktop GUI (available in your Application Menu as **Whisper AI - GO**).
- **Bubble Tea TUI (`whisper-tui`):** Ultra-lightweight interactive terminal UI (`[a]` Add, `[p]` Pause, `[r]` Retry, `[x]` Cancel, `[c]` Clear, `[q]` Quit).
- **Wails Desktop (`whisper-wails`):** Modern Catppuccin Mocha UI (Go + TypeScript/HTML/CSS).

## 3. Features (100% Parity with Whisper AI - PI)
- **Async Media Probing:** `ffprobe` runs in the background when adding files or folders.
- **Offline Speaker Diarization:** Acoustic speaker labeling (`[Speaker 1]`, `[Speaker 2]`).
- **Multi-Format Export:** `.srt` (42-char / 2-line wrapping), `.vtt`, `.txt`, `.md`, `.csv`, `.json`.
- **Local AI Summaries (Ollama):** Dynamic `/api/tags` discovery + *map-reduce* chunking for long transcripts.
- **Shared Config & History:** Uses `~/.config/whisper_queue/` (`config_go.json`, `history.json`, `presets.json`).
