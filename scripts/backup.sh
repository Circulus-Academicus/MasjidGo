#!/usr/bin/env bash
set -euo pipefail

# MasjidGo Database & Project Backup Script
# Usage: ./scripts/backup.sh [--no-env] [--keep N]

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
BACKUP_BASE_DIR="${BACKUP_DIR:-${PROJECT_ROOT}/backups}"
KEEP_COUNT="${BACKUP_KEEP_COUNT:-10}"
INCLUDE_ENV=true

while [[ $# -gt 0 ]]; do
  case "$1" in
    --no-env)
      INCLUDE_ENV=false
      shift
      ;;
    --keep)
      KEEP_COUNT="${2:-10}"
      shift 2
      ;;
    -h|--help)
      echo "Usage: $0 [--no-env] [--keep N]"
      echo "  --no-env   Skip backing up .env configuration files"
      echo "  --keep N   Number of recent backups to retain (default: 10)"
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      exit 1
      ;;
  esac
done

# Load .env if present
if [[ -f "${PROJECT_ROOT}/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "${PROJECT_ROOT}/.env"
  set +a
fi

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-appuser}"
DB_PASSWORD="${DB_PASSWORD:-secretpassword}"
DB_NAME="${DB_NAME:-appdb}"

TIMESTAMP="$(date +%Y%m%d_%H%M%S)"
TARGET_DIR="${BACKUP_BASE_DIR}/${TIMESTAMP}"
LOG_FILE="${BACKUP_BASE_DIR}/backup.log"

mkdir -p "${TARGET_DIR}"
chmod 700 "${BACKUP_BASE_DIR}" "${TARGET_DIR}"

log() {
  local msg="[$(date -Iseconds)] $1"
  echo "${msg}"
  echo "${msg}" >> "${LOG_FILE}"
}

log "=== Starting MasjidGo Backup (${TIMESTAMP}) ==="

# 1. Database Backup (PostgreSQL)
DB_DUMP_FILE="${TARGET_DIR}/db_${DB_NAME}_${TIMESTAMP}.dump"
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
  log "Backing up PostgreSQL from Docker container (${PG_CONTAINER})..."
  docker exec -e PGPASSWORD="${DB_PASSWORD}" "${PG_CONTAINER}" \
    pg_dump -U "${DB_USER}" -d "${DB_NAME}" --format=custom --no-owner --no-acl \
    > "${DB_DUMP_FILE}"
  # Verify dump archive readability
  docker exec -i "${PG_CONTAINER}" pg_restore --list < "${DB_DUMP_FILE}" >/dev/null
elif command -v pg_dump >/dev/null 2>&1; then
  log "Backing up PostgreSQL from host (${DB_HOST}:${DB_PORT}/${DB_NAME})..."
  PGPASSWORD="${DB_PASSWORD}" pg_dump \
    -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -d "${DB_NAME}" \
    --format=custom --no-owner --no-acl \
    -f "${DB_DUMP_FILE}"
  pg_restore --list "${DB_DUMP_FILE}" >/dev/null
else
  log "ERROR: Neither running PostgreSQL Docker container nor local pg_dump found."
  exit 1
fi

chmod 600 "${DB_DUMP_FILE}"
log "Database backup verified: $(basename "${DB_DUMP_FILE}") ($(du -h "${DB_DUMP_FILE}" | cut -f1))"

# 2. Uploads Backup
UPLOADS_ARCHIVE="${TARGET_DIR}/uploads_${TIMESTAMP}.tar.gz"
if [[ -d "${PROJECT_ROOT}/backend/uploads" ]]; then
  log "Backing up backend/uploads..."
  tar -czf "${UPLOADS_ARCHIVE}" -C "${PROJECT_ROOT}" backend/uploads
  chmod 600 "${UPLOADS_ARCHIVE}"
  log "Uploads backup created: $(basename "${UPLOADS_ARCHIVE}") ($(du -h "${UPLOADS_ARCHIVE}" | cut -f1))"
else
  log "Skipping backend/uploads (directory not found)."
fi

# 3. Project Source Files Backup (excluding node_modules, dist, .git, backups, .env)
PROJECT_ARCHIVE="${TARGET_DIR}/project_files_${TIMESTAMP}.tar.gz"
log "Backing up project source files..."
tar -czf "${PROJECT_ARCHIVE}" \
  --exclude="backups" \
  --exclude=".git" \
  --exclude="frontend/node_modules" \
  --exclude="frontend/dist" \
  --exclude="backend/uploads" \
  --exclude=".env" \
  --exclude="backend/.env" \
  --exclude="frontend/.env" \
  -C "${PROJECT_ROOT}" .
chmod 600 "${PROJECT_ARCHIVE}"
log "Project files backup created: $(basename "${PROJECT_ARCHIVE}") ($(du -h "${PROJECT_ARCHIVE}" | cut -f1))"

# 4. Environment Config Backup (restricted 600 permissions)
if [[ "${INCLUDE_ENV}" == "true" ]]; then
  ENV_FILES=()
  for f in ".env" "backend/.env" "frontend/.env"; do
    if [[ -f "${PROJECT_ROOT}/${f}" ]]; then
      ENV_FILES+=("${f}")
    fi
  done
  if [[ ${#ENV_FILES[@]} -gt 0 ]]; then
    ENV_ARCHIVE="${TARGET_DIR}/env_config_${TIMESTAMP}.tar.gz"
    log "Backing up environment config files (${ENV_FILES[*]})..."
    tar -czf "${ENV_ARCHIVE}" -C "${PROJECT_ROOT}" "${ENV_FILES[@]}"
    chmod 600 "${ENV_ARCHIVE}"
  fi
fi

# 5. Generate SHA-256 Checksums
(
  cd "${TARGET_DIR}"
  sha256sum ./* > SHA256SUMS
  chmod 600 SHA256SUMS
)
log "Generated SHA256SUMS for backup integrity verification."

# 6. Retention Policy: Keep only last KEEP_COUNT backups
if [[ "${KEEP_COUNT}" =~ ^[0-9]+$ ]] && [[ "${KEEP_COUNT}" -gt 0 ]]; then
  mapfile -t ALL_BACKUPS < <(find "${BACKUP_BASE_DIR}" -mindepth 1 -maxdepth 1 -type d -name "20*" | sort -r)
  if [[ ${#ALL_BACKUPS[@]} -gt ${KEEP_COUNT} ]]; then
    for old_dir in "${ALL_BACKUPS[@]:${KEEP_COUNT}}"; do
      log "Pruning old backup: $(basename "${old_dir}")"
      rm -rf "${old_dir}"
    done
  fi
fi

log "=== Backup completed successfully: ${TARGET_DIR} ==="
