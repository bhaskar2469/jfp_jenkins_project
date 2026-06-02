#!/bin/bash
set -e

# Use env vars if set by Jenkins, otherwise fall back to defaults
SRC_DIR="${SRC_DIR:-/home/ubuntu/app/scripts/}"
DEST_DIR="${DEST_DIR:-/home/ubuntu/dist/}"

echo "SRC_DIR  = $SRC_DIR"
echo "DEST_DIR = $DEST_DIR"

mkdir -p "${DEST_DIR}"

# Find only direct subdirectories of app/scripts/ (each is one main package)
for SCRIPT_DIR in "${SRC_DIR}"*/; do
    [ -d "$SCRIPT_DIR" ] || continue

    SCRIPT_DIR="${SCRIPT_DIR%/}"
    DIR_NAME=$(basename "$SCRIPT_DIR")

    # Skip helper-only dirs
    GO_FILES=("$SCRIPT_DIR"/*.go)
    MAIN_FILES=()
    HELPER_FILES=()

    for f in "${GO_FILES[@]}"; do
        fname=$(basename "$f")
        if [[ "${fname,,}" == *"helper"* ]]; then
            HELPER_FILES+=("$f")
        else
            MAIN_FILES+=("$f")
        fi
    done

    if [ ${#MAIN_FILES[@]} -eq 0 ]; then
        echo "Skipping (no main file): $DIR_NAME"
        continue
    fi

    MAIN_FILE="${MAIN_FILES[0]}"
    MAIN_NAME=$(basename "$MAIN_FILE")
    EXE_NAME="${MAIN_NAME%.*}"
    OUTPUT="${DEST_DIR}${EXE_NAME}"

    BUILD_CMD="go build -o \"${OUTPUT}\""
    for h in "${HELPER_FILES[@]}"; do
        BUILD_CMD="${BUILD_CMD} \"${h}\""
    done
    BUILD_CMD="${BUILD_CMD} \"${MAIN_FILE}\""

    echo "Building: $MAIN_NAME → $EXE_NAME"
    if eval ${BUILD_CMD}; then
        chmod +x "${OUTPUT}"
        echo "Build completed successfully for: ${MAIN_NAME}"
    else
        echo "Failed to build: ${MAIN_NAME}"
    fi
done

echo "Done. Binaries in: ${DEST_DIR}"
