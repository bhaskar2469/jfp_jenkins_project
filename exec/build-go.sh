#!/bin/bash
set -e

SRC_DIR="${SRC_DIR:-/home/ubuntu/app/scripts/}"
DEST_DIR="${DEST_DIR:-/home/ubuntu/dist/}"
# go.mod lives one level up from scripts/ → in app/
APP_DIR="${SRC_DIR%scripts/}"

echo "SRC_DIR  = $SRC_DIR"
echo "DEST_DIR = $DEST_DIR"
echo "APP_DIR  = $APP_DIR"

mkdir -p "${DEST_DIR}"

# Must run go build from the app/ directory where go.mod lives
cd "${APP_DIR}"

for SCRIPT_DIR in "${SRC_DIR}"*/; do
    [ -d "$SCRIPT_DIR" ] || continue

    SCRIPT_DIR="${SCRIPT_DIR%/}"
    DIR_NAME=$(basename "$SCRIPT_DIR")

    # Collect .go files in this dir
    MAIN_FILE=""
    HELPER_ARGS=""

    for f in "$SCRIPT_DIR"/*.go; do
        [ -f "$f" ] || continue
        fname=$(basename "$f")
        if [[ "${fname,,}" == *"helper"* ]]; then
            HELPER_ARGS="$HELPER_ARGS $f"
            echo "  Helper: $fname"
        else
            MAIN_FILE="$f"
            EXE_NAME="${fname%.*}"
        fi
    done

    if [ -z "$MAIN_FILE" ]; then
        echo "Skipping (no main file): $DIR_NAME"
        continue
    fi

    OUTPUT="${DEST_DIR}${EXE_NAME}"
    echo "Building: $(basename $MAIN_FILE) → $EXE_NAME"

    if go build -o "$OUTPUT" $HELPER_ARGS "$MAIN_FILE"; then
        chmod +x "$OUTPUT"
        echo "Build completed successfully for: $(basename $MAIN_FILE)"
    else
        echo "Failed to build: $(basename $MAIN_FILE)"
    fi
done

echo "Done. Binaries in: ${DEST_DIR}"
