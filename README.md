# 🎙️ Whisper AI - GO

**Whisper AI - GO** is a modern, fast, and feature-rich desktop and terminal application for batch audio and video transcription on **Linux**, powered by **Go**, **`whisper.cpp`**, **Fyne**, **Wails**, and **Bubble Tea**, featuring GPU/CPU acceleration, native **KDE Plasma (Dolphin)** integration, offline speaker diarization, local AI summarization via **Ollama**, and professional subtitle formatting.

[![Linux](https://img.shields.io/badge/Platform-Linux-orange.svg)](https://kernel.org)
[![Go 1.24+](https://img.shields.io/badge/Go-1.24%2B-00ADD8.svg)](https://go.dev/)
[![GUI](https://img.shields.io/badge/GUI-Fyne%20%7C%20Wails%20%7C%20BubbleTea-blue.svg)](https://fyne.io/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

> **Twin Versions Available:**
> - 🐹 **Golang (`Whisper AI - GO`):** [github.com/assavila-hub/whisper-plasma-queue-go](https://github.com/assavila-hub/whisper-plasma-queue-go) *(This repository)*
> - 🐍 **Python (`Whisper AI - PI`):** [github.com/assavila-hub/whisper-plasma-queue-py](https://github.com/assavila-hub/whisper-plasma-queue-py)

---

## 🌟 Key Features (100% Parity with Whisper AI - PI)

- 🖥️ **3 Interfaces Sharing One Core:**
  - **Fyne Desktop (`whisper-fyne`):** Native 100% Go desktop GUI *(twin of PyQt6 Desktop)*.
  - **Wails Desktop (`whisper-wails`):** Modern Catppuccin Mocha HTML/CSS/TypeScript app *(twin of Python Web UI)*.
  - **Bubble Tea TUI (`whisper-tui`):** Ultra-lightweight interactive terminal UI *(twin of Python `curses` TUI)*.
- ⚡ **Extreme Performance:** Native Go concurrency + `whisper.cpp` (`whisper-cli`) + `ffmpeg` 16kHz PCM audio extraction.
- 🔀 **Dynamic Queue & Priority Sorting:** Reorder pending items, pause/resume queue, and track progress in real time.
- 🤖 **Local AI Summaries (Ollama):** Generate executive summaries and action items using local models like `llama3.2` or `qwen2.5` (with automatic map-reduce chunking for long transcripts and dynamic `/api/tags` model discovery).
- 🗣️ **Offline Speaker Diarization:** Identify and label speakers (`[Speaker 1]`, `[Speaker 2]`) across `.txt`, `.md`, `.srt`, `.vtt`, `.csv`, and `.json` exports with zero external dependencies.
- 📜 **Persistent History Browser & Presets:** Compatible with `~/.config/whisper_queue/` (`history.json`, `presets.json`, `config_go.json`).
- 🎛️ **Retry & Live Preview:** Retry failed/canceled items in one click and follow recognized segments in real time.
- 📦 **Multi-Format Export:** `.srt` (with professional 42-character / 2-line wrapping), `.vtt`, `.txt`, `.md` (Markdown), `.csv`, and `.json`.
- 💾 **Session Persistence:** Remembers user preferences and transcription history in `~/.config/whisper_queue/`.

---

## 🚀 One-Click Quick Installation (Beginner Friendly)

We provide automated scripts to build `whisper.cpp`, download a model, compile the 3 Go interfaces, and configure desktop shortcuts:

```bash
git clone https://github.com/assavila-hub/whisper-plasma-queue-go.git
cd whisper-plasma-queue-go
chmod +x scripts/setup_whisper_cpp.sh scripts/install_integration.sh
./scripts/setup_whisper_cpp.sh large-v3-turbo
make all
./scripts/install_integration.sh
```

Once installed, launch any of the **3 Go interfaces**:
```bash
# 1. Fyne Desktop (Default — also in Application Menu as "Whisper AI - GO")
./bin/whisper-fyne

# 2. Bubble Tea Terminal TUI
./bin/whisper-tui

# 3. Wails Desktop (HTML/CSS/TypeScript)
./bin/whisper-wails
```

---

## 🐧 Linux Distribution Compatibility

| Distribution | Supported Versions | Desktop Environments |
| :--- | :--- | :--- |
| **Arch Linux / Manjaro / EndeavourOS** | Rolling Release (All) | KDE Plasma 5/6, GNOME, XFCE, Cinnamon |
| **Ubuntu / Pop!_OS / Linux Mint** | 22.04 LTS, 24.04 LTS+ | KDE Plasma, GNOME, Cinnamon, XFCE |
| **Debian** | 11 (Bullseye), 12 (Bookworm)+ | KDE Plasma, GNOME, XFCE |
| **Fedora / RHEL / AlmaLinux** | Fedora 38, 39, 40+, RHEL 9+ | KDE Plasma, GNOME |
| **openSUSE** | Leap 15.5+, Tumbleweed | KDE Plasma, GNOME |

---

## 📖 Documentation & User Guide

For a complete walkthrough of all features, workflows, and configuration options, read the **[Complete User Manual (docs/USER_GUIDE.md)](docs/USER_GUIDE.md)** (also available in [Português](docs/USER_GUIDE_PT.md) and [Español](docs/USER_GUIDE_ES.md)).

---

## 🗂️ Project Structure

```text
whisper-plasma-queue-go/
├── go.mod / Makefile             # Go module & build targets (tui, fyne, wails, test)
├── docs/                         # Multi-language user manuals (EN, PT-BR, ES)
├── scripts/                      # setup_whisper_cpp.sh & install_integration.sh
├── internal/                     # config/, diarization/, exporters/, media/, ollama/, queue/
└── cmd/                          # whisper-tui, whisper-fyne, whisper-wails
```

---

## 🛠️ Manual Installation (For Advanced Users)

### 1. Install System Dependencies
- **Arch / Manjaro:** `sudo pacman -S go ffmpeg cmake gcc make`
- **Ubuntu / Debian / Mint:** `sudo apt install -y golang-go ffmpeg cmake build-essential libgl1-mesa-dev xorg-dev`
- **Fedora:** `sudo dnf install -y golang ffmpeg cmake gcc-c++ make mesa-libGL-devel libX11-devel`

### 2. Build Binaries & Run Tests
```bash
go test ./...
make all
```

### 3. Install Desktop Shortcuts & Context Menu
```bash
chmod +x scripts/install_integration.sh
./scripts/install_integration.sh
```

---

## 🧹 Uninstallation

To remove desktop shortcuts and binaries from `~/.local/bin`:
```bash
rm -f ~/.local/bin/whisper-tui ~/.local/bin/whisper-fyne ~/.local/bin/whisper-wails
rm -f ~/.local/share/applications/whisper-ai-go.desktop ~/.local/share/kio/servicemenus/whisper_transcribe_go.desktop
```

---

## 📄 License

Distributed under the **MIT License**. See `LICENSE` for details.
