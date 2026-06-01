#!/bin/bash

EXE_FILE="/home/ubuntu/dist/is360-enriched-indexer"
CONFIG_FILE="/home/ubuntu/config/osms.ini"
LOG_DIRECTORY="/home/ubuntu/logs/is360-enriched-indexer/"
LOG_LEVEL="info"
LOCK_DIR="/home/ubuntu/logs/flags"
LOCK_FILE="${LOCK_DIR}/is360-enriched-indexer.lock"

mkdir -p "${LOCK_DIR}"

cleanup() {
    rm -f "$LOCK_FILE"
    exit
}

trap cleanup EXIT

if [ -e "$LOCK_FILE" ]; then
    pid=$(cat "$LOCK_FILE")
    if ps -p "$pid" > /dev/null 2>&1; then
        echo "Script is already running with PID $pid"
        exit 1
    else
        echo "Removing stale lock file"
        rm -f "$LOCK_FILE"
    fi
fi

echo $$ > "$LOCK_FILE"

mkdir -p "${LOG_DIRECTORY}"

LOG_FILE="${LOG_DIRECTORY}is360-enriched-indexer.log"

"${EXE_FILE}" -config_file "${CONFIG_FILE}" -log_file "${LOG_FILE}" -log_level "${LOG_LEVEL}" &

child=$!

echo $child > "$LOCK_FILE"

wait $child