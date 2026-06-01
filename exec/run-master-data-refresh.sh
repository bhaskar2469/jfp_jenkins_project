#!/usr/bin/env bash
set -euo pipefail

#######################################
# CONFIGURATION (HARDCODED)
#######################################
EXE_FILE="/home/ubuntu/dist/master-data-refresh"
CONFIG_FILE="/home/ubuntu/config/osms.ini"
LOG_LEVEL="info"
WORKERS="10"

LOG_DIR="/home/ubuntu/logs/master-data-refresh"
LOCK_FILE="/home/ubuntu/logs/flags/master-data-refresh.lock"

#######################################
# SETUP LOGGING
#######################################
mkdir -p "${LOG_DIR}"
mkdir -p "$(dirname "${LOCK_FILE}")"

# Rotate log files older than 5 days
find "${LOG_DIR}" -type f -name "master-data-refresh-*.log" -mtime +5 -delete

LOG_FILE="${LOG_DIR}/master-data-refresh-$(date +%Y-%m-%d).log"
touch "${LOG_FILE}"

#######################################
# LOCKING (prevent duplicate runs)
#######################################
if [[ -e "${LOCK_FILE}" ]]; then
  echo "[ERROR] master-data-refresh (go) is already running. Exiting."
  exit 1
fi
touch "${LOCK_FILE}"

#######################################
# CLEANUP HANDLER
#######################################
TAIL_PID=""

cleanup() {
  echo "[INFO] Cleaning up..."
  if [[ -n "${TAIL_PID}" ]]; then
    kill "${TAIL_PID}" 2>/dev/null || true
  fi
  rm -f "${LOCK_FILE}"
}
trap cleanup EXIT INT TERM

#######################################
# STREAM LOGS TO STDOUT (Airflow SSHOperator)
#######################################
tail -F "${LOG_FILE}" &
TAIL_PID=$!

#######################################
# VALIDATION
#######################################
if [[ ! -x "${EXE_FILE}" ]]; then
  echo "[ERROR] Executable not found or not executable: ${EXE_FILE}"
  exit 1
fi

#######################################
# FUNCTION
#######################################
run_data_source() {
  local data_source="$1"
  echo "[INFO] Running master-data-refresh | data_source=${data_source} | workers=${WORKERS}"

  "${EXE_FILE}" \
    -config_file "${CONFIG_FILE}" \
    -log_file    "${LOG_FILE}" \
    -log_level   "${LOG_LEVEL}" \
    -data_source "${data_source}" \
    -workers     "${WORKERS}"

  echo "[INFO] Completed master-data-refresh for data_source=${data_source}"
}

#######################################
# MAIN EXECUTION
#######################################
main() {
  echo "[INFO] Starting master-data-refresh (go) — processing both data sources"
  echo "[INFO] Log file: ${LOG_FILE}"

  run_data_source "insite_360"
  run_data_source "vorex"

  echo "[INFO] All data sources processed successfully"
}

main

echo "[INFO] All tasks completed successfully"

