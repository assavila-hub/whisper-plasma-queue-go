#!/usr/bin/env bash
set -e

WHISPER_DIR="${HOME}/.local/share/whisper.cpp"
MODEL_NAME="${1:-large-v3-turbo}"

echo "Building whisper.cpp in ${WHISPER_DIR}..."
if [ ! -d "${WHISPER_DIR}/repo" ]; then
    mkdir -p "${WHISPER_DIR}"
    git clone --depth 1 https://github.com/ggml-org/whisper.cpp.git "${WHISPER_DIR}/repo"
fi

cmake -B "${WHISPER_DIR}/repo/build" -S "${WHISPER_DIR}/repo"
cmake --build "${WHISPER_DIR}/repo/build" -j"$(nproc)" --config Release

mkdir -p "${HOME}/.local/bin"
ln -sf "${WHISPER_DIR}/repo/build/bin/whisper-cli" "${HOME}/.local/bin/whisper-cli"

echo "Downloading ggml-${MODEL_NAME}.bin..."
bash "${WHISPER_DIR}/repo/models/download-ggml-model.sh" "${MODEL_NAME}" "${WHISPER_DIR}"

if [ -f "${WHISPER_DIR}/repo/models/for-tests-silero-v6.2.0-ggml.bin" ]; then
    cp -n "${WHISPER_DIR}/repo/models/for-tests-silero-v6.2.0-ggml.bin" "${WHISPER_DIR}/ggml-silero-v6.2.0.bin" || true
fi

echo "Done! Ensure ${HOME}/.local/bin is in your PATH."
