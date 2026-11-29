#!/usr/bin/env bash
set -e

GO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN_EXEC="${HOME}/.local/bin/whisper-fyne"

mkdir -p "${HOME}/.local/bin"
ln -sf "${GO_DIR}/bin/whisper-tui" "${HOME}/.local/bin/whisper-tui"
ln -sf "${GO_DIR}/bin/whisper-fyne" "${HOME}/.local/bin/whisper-fyne"
ln -sf "${GO_DIR}/bin/whisper-wails" "${HOME}/.local/bin/whisper-wails"

APPS_DIR="${HOME}/.local/share/applications"
mkdir -p "${APPS_DIR}"
cat <<EOF > "${APPS_DIR}/whisper-ai-go.desktop"
[Desktop Entry]
Type=Application
Version=1.0
Name=Whisper AI - GO
Name[pt_BR]=Whisper AI - GO
Name[es]=Whisper AI - GO
Comment=Smart Batch Audio & Video Transcription (Go)
Comment[pt_BR]=Transcrição inteligente de áudios e vídeos em lote (Go)
Exec=${BIN_EXEC} %F
Icon=audio-x-generic
Terminal=false
Categories=AudioVideo;Audio;AudioVideoEditing;Utility;
MimeType=audio/mp4;audio/mpeg;audio/ogg;audio/flac;audio/x-wav;video/mp4;video/x-matroska;video/quicktime;video/webm;video/x-msvideo;
EOF
chmod +x "${APPS_DIR}/whisper-ai-go.desktop"

KDE_MENU_DIR="${HOME}/.local/share/kio/servicemenus"
mkdir -p "${KDE_MENU_DIR}"
cat <<EOF > "${KDE_MENU_DIR}/whisper_transcribe_go.desktop"
[Desktop Entry]
Type=Service
ServiceTypes=KonqPopupMenu/Plugin
MimeType=audio/*;video/*;application/ogg;application/x-ogg;
Actions=TranscribeWhisperGo;
X-KDE-Priority=TopLevel

[Desktop Action TranscribeWhisperGo]
Name=Transcrever com Whisper AI - GO
Name[pt_BR]=Transcrever com Whisper AI - GO
Name[en]=Transcribe with Whisper AI - GO
Name[es]=Transcribir con Whisper AI - GO
Icon=audio-x-generic
Exec=${BIN_EXEC} %F
EOF
chmod +x "${KDE_MENU_DIR}/whisper_transcribe_go.desktop"

which update-desktop-database >/dev/null 2>&1 && update-desktop-database "${APPS_DIR}" || true
which kbuildsycoca6 >/dev/null 2>&1 && kbuildsycoca6 || true
echo "✅ Whisper AI - GO desktop integration installed!"
