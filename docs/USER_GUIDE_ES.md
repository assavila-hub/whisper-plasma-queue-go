# 📖 Manual del Usuario — Whisper AI - GO

[🇺🇸 English](USER_GUIDE.md) | [🇧🇷 Português (Brasil)](USER_GUIDE_PT.md) | [🇪🇸 Español](USER_GUIDE_ES.md)

Bienvenido al manual de **Whisper AI - GO** — la versión gemela en Golang de **Whisper AI - PI**, impulsada por **Go**, **`whisper.cpp`**, **FFmpeg** y **Ollama**.

---

## 1. Instalación y Compilación de `whisper.cpp`
1. Compila `whisper.cpp` y descarga un modelo:
   ```bash
   chmod +x scripts/setup_whisper_cpp.sh scripts/install_integration.sh
   ./scripts/setup_whisper_cpp.sh large-v3-turbo
   ```
2. Compila los binarios Go e instala los accesos directos:
   ```bash
   make all
   ./scripts/install_integration.sh
   ```

## 2. Tres Interfaces Disponibles
- **Fyne Desktop (`whisper-fyne`):** Interfaz gráfica nativa 100% Go (disponible en tu Menú de Aplicaciones como **Whisper AI - GO**).
- **Bubble Tea TUI (`whisper-tui`):** Interfaz interactiva ultraligera en terminal (`[a]` Agregar, `[p]` Pausar, `[r]` Reintentar, `[x]` Cancelar, `[c]` Limpiar, `[q]` Salir).
- **Wails Desktop (`whisper-wails`):** Interfaz moderna Catppuccin Mocha (Go + TypeScript/HTML/CSS).

## 3. Funciones (Paridad Total con Whisper AI - PI)
- **Lectura Asíncrona (`ffprobe`):** Agrega carpetas grandes sin congelar la interfaz.
- **Diarización de Hablantes Offline:** Etiquetado acústico (`[Speaker 1]`, `[Speaker 2]`).
- **Exportación Multiformato:** `.srt` (42 caracteres / 2 líneas), `.vtt`, `.txt`, `.md`, `.csv`, `.json`.
- **Resúmenes con IA Local (Ollama):** Descubrimiento dinámico `/api/tags` + resumen *map-reduce* para transcripciones largas.
- **Configuración e Historial Compartidos:** Usa `~/.config/whisper_queue/` (`config_go.json`, `history.json`, `presets.json`).
