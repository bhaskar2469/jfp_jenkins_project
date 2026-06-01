#!/usr/bin/env bash
set -euo pipefail
 
#######################################
# CONFIGURATION (HARDCODED)
#######################################
CONFIG_FILE="/home/ubuntu/config/osms.ini"
 
LOG_DIR="/home/ubuntu/logs/master-data-refresh/"
LOG_RETENTION_DAYS=15
LOG_LEVEL="info"
WORKERS=10
 
LOCK_FILE="/home/ubuntu/logs/flags/master-data-refresh.lock"
 
RUN_INSITE_360=true
RUN_VOREX=true
 
GO_SCRIPT_PATH="/home/ubuntu/app/scripts/master-data-refresh"
 
#######################################
# SETUP LOGGING
#######################################
mkdir -p "${LOG_DIR}"
 
# Cleanup old logs
find "${LOG_DIR}" -type f -name "master-data-refresh-go-*.log" -mtime +"${LOG_RETENTION_DAYS}" -delete || true
 
LOG_FILE="${LOG_DIR}/master-data-refresh-go-$(date +%Y-%m-%d).log"
touch "${LOG_FILE}"
 
#######################################
# LOCKING (prevent duplicate runs)
#######################################
if [[ -e "${LOCK_FILE}" ]]; then
  echo "[ERROR] master-data-refresh-go is already running. Exiting."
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
# STREAM LOGS (Airflow)
#######################################
tail -F "${LOG_FILE}" &
TAIL_PID=$!
 
#######################################
# VALIDATION
#######################################
if [[ ! -d "$(dirname "${GO_SCRIPT_PATH}")" ]]; then
  echo "[ERROR] Go script path not found: ${GO_SCRIPT_PATH}"
  exit 1
fi
 
#######################################
# FUNCTION
#######################################
run_master_refresh() {
  local source="$1"
 
  echo "[INFO] Starting job for data_source=${source}"
 
  if [[ -n "${CONFIG_FILE}" ]]; then
    go run "${GO_SCRIPT_PATH}" \
      -config_file "${CONFIG_FILE}" \
      -log_file "${LOG_FILE}" \
      -log_level "${LOG_LEVEL}" \
      -data_source "${source}" \
      -workers "${WORKERS}"
  else
    go run "${GO_SCRIPT_PATH}" \
      -log_file "${LOG_FILE}" \
      -log_level "${LOG_LEVEL}" \
      -data_source "${source}" \
      -workers "${WORKERS}"
  fi
 
  echo "[INFO] Completed job for data_source=${source}"
}
 
#######################################
# MAIN EXECUTION
#######################################
main() {
  if [[ "${RUN_INSITE_360}" == true ]]; then
    run_master_refresh "insite_360"
  fi
 
  if [[ "${RUN_VOREX}" == true ]]; then
    run_master_refresh "vorex"
  fi
}
 
main
 
echo "[INFO] All jobs completed successfully"
