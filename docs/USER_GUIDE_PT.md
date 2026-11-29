# 📖 Manual do Usuário — Whisper AI - GO

[🇺🇸 English](USER_GUIDE.md) | [🇧🇷 Português (Brasil)](USER_GUIDE_PT.md) | [🇪🇸 Español](USER_GUIDE_ES.md)

Bem-vindo ao manual do **Whisper AI - GO** — a versão gêmea em Golang do **Whisper AI - PI**, alimentada por **Go**, **`whisper.cpp`**, **FFmpeg** e **Ollama**.

---

## 1. Instalação e Compilação do `whisper.cpp`
1. Compile o `whisper.cpp` e baixe um modelo:
   ```bash
   chmod +x scripts/setup_whisper_cpp.sh scripts/install_integration.sh
   ./scripts/setup_whisper_cpp.sh large-v3-turbo
   ```
2. Compile os binários Go e instale os atalhos de desktop:
   ```bash
   make all
   ./scripts/install_integration.sh
   ```

## 2. Três Interfaces Disponíveis
- **Fyne Desktop (`whisper-fyne`):** Interface gráfica nativa 100% Go (disponível no Menu de Aplicativos como **Whisper AI - GO**).
- **Bubble Tea TUI (`whisper-tui`):** Interface interativa ultra leve no terminal (`[a]` Adicionar, `[p]` Pausar, `[r]` Tentar novamente, `[x]` Cancelar, `[c]` Limpar, `[q]` Sair).
- **Wails Desktop (`whisper-wails`):** Interface moderna Catppuccin Mocha (Go + TypeScript/HTML/CSS).

## 3. Recursos (Paridade Total com Whisper AI - PI)
- **Leitura Assíncrona (`ffprobe`):** Adiciona pastas grandes sem travar a interface.
- **Diarização de Locutores Offline:** Rotulagem acústica (`[Speaker 1]`, `[Speaker 2]`).
- **Exportação Multi-Formato:** `.srt` (quebra 42 chars / 2 linhas), `.vtt`, `.txt`, `.md`, `.csv`, `.json`.
- **Resumos com IA Local (Ollama):** Descoberta dinâmica `/api/tags` + resumo em etapas (*map-reduce*) para transcrições longas.
- **Configuração e Histórico Compartilhados:** Usa `~/.config/whisper_queue/` (`config_go.json`, `history.json`, `presets.json`).
