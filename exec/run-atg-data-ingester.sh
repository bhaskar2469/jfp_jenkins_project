#!/bin/bash

# Lock file path
LOCK_FILE="/home/ubuntu/logs/flags/atg-data-ingester.lock"

# Check if the script is already running
if [ -e "${LOCK_FILE}" ]; then
    echo "Script is already running. Exiting."
    exit 0
fi

# Create the lock file
touch "${LOCK_FILE}"

# Ensure the lock file is removed when the script exits
trap 'rm -f "${LOCK_FILE}"; exit $?' INT TERM EXIT

EXE_FILE="/home/ubuntu/dist/atg-data-ingester"
CONFIG_FILE="/home/ubuntu/config/OSMS.ini"
LOG_DIRECTORY="/home/ubuntu/logs/atg-data-ingester/"
LOG_LEVEL="info"

# Create log directory if it doesn't exist
mkdir -p "${LOG_DIRECTORY}"

# Remove old log files older than 5 days
find "${LOG_DIRECTORY}" -type f -mtime +5 -delete

# Set log file name with timestamp
LOG_FILE="${LOG_DIRECTORY}atg-data-ingester.log"

# Execute the command
"${EXE_FILE}" -config_file "${CONFIG_FILE}" -log_file "${LOG_FILE}" -log_level "${LOG_LEVEL}"