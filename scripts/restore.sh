#!/usr/bin/env bash
set -euo pipefail

# MasjidGo Database & Project Restore Script
# Usage: ./scripts/restore.sh [--latest | <backup_dir>] [--db-only | --files-only] [--target-db <db_name>] [--yes]

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
BACKUP_BASE_DIR="${BACKUP_DIR:-${PROJECT_ROOT}/backups}"

BACKUP_PATH=""
MODE="all" # all | db-only | files-only
TARGET_DB=""
AUTO_CONFIRM=false

while [[ $# -gt 0 ]]; do
  case "$1" in
    --latest)
      BACKUP_PATH="$(find "${BACKUP_BASE_DIR}" -mindepth 1 -maxdepth 1 -type d -name "20*" | sort -r | head -n1 || true)"
      shift
      ;;
    --db-only)
      MODE="db-only"
      shift
      ;;
    --files-only)
      MODE="files-only"
      shift
      ;;
    --target-db)
      TARGET_DB="${2:-}"
      shift 2
      ;;
    -y|--yes)
      AUTO_CONFIRM=true
      shift
      ;;
    -h|--help)
      echo "Usage: $0 [--latest | <backup_dir>] [--db-only | --files-only] [--target-db <db_name>] [--yes]"
      exit 0
      ;;
    *)
      if [[ -z "${BACKUP_PATH}" ]]; then
        BACKUP_PATH="$1"
        shift
      else
        echo "Unknown option: $1" >&2
        exit 1
      fi
      ;;
  esac
done

if [[ -z "${BACKUP_PATH}" ]]; then
  echo "ERROR: Please specify a backup directory or --latest." >&2
  exit 1
fi

if [[ ! -d "${BACKUP_PATH}" ]]; then
  if [[ -d "${PROJECT_ROOT}/${BACKUP_PATH}" ]]; then
    BACKUP_PATH="${PROJECT_ROOT}/${BACKUP_PATH}"
  else
    echo "ERROR: Backup directory not found: ${BACKUP_PATH}" >&2
    exit 1
  fi
fi

# Preserve CLI-provided DB_DSN before sourcing .env
PRESET_DB_DSN="${DB_DSN:-}"

# Load .env if present
if [[ -f "${PROJECT_ROOT}/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "${PROJECT_ROOT}/.env"
  set +a
fi

DB_DSN="${PRESET_DB_DSN:-${DB_DSN:-}}"
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-appuser}"
DB_PASSWORD="${DB_PASSWORD:-secretpassword}"
DB_NAME="${TARGET_DB:-${DB_NAME:-appdb}}"
TARGET_LABEL="${DB_NAME}"
if [[ -n "${DB_DSN}" ]]; then
  TARGET_LABEL="DB_DSN"
fi

LOG_FILE="${BACKUP_BASE_DIR}/restore.log"
mkdir -p "${BACKUP_BASE_DIR}"

log() {
  local msg="[$(date -Iseconds)] $1"
  echo "${msg}"
  echo "${msg}" >> "${LOG_FILE}"
}

log "=== Starting MasjidGo Restore from ${BACKUP_PATH} (mode=${MODE}, target=${TARGET_LABEL}) ==="

# 1. Verify SHA-256 checksums
if [[ ! -f "${BACKUP_PATH}/SHA256SUMS" ]]; then
  log "ERROR: SHA256SUMS missing in ${BACKUP_PATH}. Aborting for safety."
  exit 1
fi

log "Verifying backup integrity (SHA256SUMS)..."
(
  cd "${BACKUP_PATH}"
  sha256sum -c SHA256SUMS
)
log "Checksum verification passed."

if [[ "${AUTO_CONFIRM}" != "true" ]]; then
  read -r -p "Restore will overwrite target (${MODE}, DB=${TARGET_LABEL}). Continue? [y/N] " confirm
  if [[ ! "${confirm}" =~ ^[Yy]$ ]]; then
    log "Restore cancelled by user."
    exit 0
  fi
fi

# 2. Database Restore
if [[ "${MODE}" == "all" || "${MODE}" == "db-only" ]]; then
  DB_DUMP_FILE="$(find "${BACKUP_PATH}" -maxdepth 1 -type f -name "db_*.dump" | head -n1 || true)"
  if [[ -z "${DB_DUMP_FILE}" ]]; then
    log "ERROR: No database dump (*.dump) found in ${BACKUP_PATH}"
    exit 1
  fi

  if [[ -n "${DB_DSN}" ]]; then
    if ! command -v pg_restore >/dev/null 2>&1; then
      log "ERROR: local pg_restore is required when using DB_DSN."
      exit 1
    fi
    log "Restoring database via DB_DSN..."
    pg_restore \
      --dbname="${DB_DSN}" \
      --clean --if-exists --no-owner --no-acl "${DB_DUMP_FILE}"
  else
    PG_CONTAINER=""
    if command -v docker >/dev/null 2>&1; then
      if docker compose -f "${PROJECT_ROOT}/docker-compose.yml" ps --status running -q postgres >/dev/null 2>&1; then
        PG_CONTAINER="$(docker compose -f "${PROJECT_ROOT}/docker-compose.yml" ps --status running -q postgres | head -n1)"
      fi
      if [[ -z "${PG_CONTAINER}" ]]; then
        PG_CONTAINER="$(docker ps --filter "name=postgres" --filter "status=running" -q | head -n1 || true)"
      fi
    fi

    if [[ -n "${PG_CONTAINER}" ]]; then
      log "Restoring database '${DB_NAME}' inside Docker container (${PG_CONTAINER})..."
      # Ensure target DB exists if restoring to a separate test DB
      docker exec -e PGPASSWORD="${DB_PASSWORD}" "${PG_CONTAINER}" \
        psql -U "${DB_USER}" -d postgres -tc "SELECT 1 FROM pg_database WHERE datname = '${DB_NAME}'" | grep -q 1 || \
        docker exec -e PGPASSWORD="${DB_PASSWORD}" "${PG_CONTAINER}" \
          psql -U "${DB_USER}" -d postgres -c "CREATE DATABASE \"${DB_NAME}\";"

      docker exec -i -e PGPASSWORD="${DB_PASSWORD}" "${PG_CONTAINER}" \
        pg_restore -U "${DB_USER}" -d "${DB_NAME}" --clean --if-exists --no-owner --no-acl < "${DB_DUMP_FILE}"
    elif command -v pg_restore >/dev/null 2>&1; then
      log "Restoring database '${DB_NAME}' on host (${DB_HOST}:${DB_PORT})..."
      PGPASSWORD="${DB_PASSWORD}" pg_restore \
        -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -d "${DB_NAME}" \
        --clean --if-exists --no-owner --no-acl "${DB_DUMP_FILE}"
    else
      log "ERROR: Neither running PostgreSQL Docker container nor local pg_restore found."
      exit 1
    fi
  fi
  log "Database restore completed for '${TARGET_LABEL}'."
fi

# 3. Files Restore (uploads & project files)
if [[ "${MODE}" == "all" || "${MODE}" == "files-only" ]]; then
  UPLOADS_ARCHIVE="$(find "${BACKUP_PATH}" -maxdepth 1 -type f -name "uploads_*.tar.gz" | head -n1 || true)"
  if [[ -n "${UPLOADS_ARCHIVE}" ]]; then
    log "Restoring uploads from $(basename "${UPLOADS_ARCHIVE}")..."
    tar -xzf "${UPLOADS_ARCHIVE}" -C "${PROJECT_ROOT}"
  fi

  PROJECT_ARCHIVE="$(find "${BACKUP_PATH}" -maxdepth 1 -type f -name "project_files_*.tar.gz" | head -n1 || true)"
  if [[ -n "${PROJECT_ARCHIVE}" ]]; then
    log "Restoring project files from $(basename "${PROJECT_ARCHIVE}")..."
    tar -xzf "${PROJECT_ARCHIVE}" -C "${PROJECT_ROOT}"
  fi

  ENV_ARCHIVE="$(find "${BACKUP_PATH}" -maxdepth 1 -type f -name "env_config_*.tar.gz" | head -n1 || true)"
  if [[ -n "${ENV_ARCHIVE}" ]]; then
    log "Restoring env config from $(basename "${ENV_ARCHIVE}")..."
    tar -xzf "${ENV_ARCHIVE}" -C "${PROJECT_ROOT}"
  fi
fi

log "=== Restore completed successfully ==="
