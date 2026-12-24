#!/usr/bin/env bash
# OpenRisk: restore drill (#1630).
#
#   ./scripts/restore-drill.sh [--project NAME] [--report-dir DIR] <backup.tar.gz>
#
# Restores a backup made by scripts/backup.sh into a throwaway compose project
# of its own (its own database, volumes and network, no published port), checks
# what came back, writes a dated report and removes everything it created,
# on success and on failure. It never touches the running stack: the only thing
# it asks the live compose project is its name and image names, to refuse a
# drill that would share them.
#
# Checks, in this order. The first that fails stops the run; the report is
# still written.
#   rows      for every table with a tenant_id, the rows per tenant in the
#             restored database equal row-counts.tsv, the counts backup.sh took
#             from the dump. An archive made before #1630 has no row-counts.tsv:
#             the counts are then taken from the dump itself, which proves the
#             dump loaded whole but cannot see a row missing from the dump.
#   evidence  every evidence file's SHA-256 equals its content_hash. Legacy
#             files saved before hashing are counted and listed, not failed.
#   audit     every tenant's audit chain verifies, with the same code as
#             GET /governance/audit-events/verify.
#   archive   every uploaded file matches uploads.sha256.
#
# The report goes to <report-dir>/drill-<stamp>.md (default: backups/ of this
# clone). It names tables, tenants, evidence ids and hashes, never row content.
#
# Exit status: 0 every check passed, 1 a check failed, 2 the drill could not
# run, or something it created could not be removed.
#
# Settings, from the environment:
#   DRILL_BACKEND_IMAGE  the backend image that runs the checks (default: the
#                        live project's backend image). It must hold the
#                        `restore-check` command, so build or pull it first.
#   DRILL_DB_IMAGE       the PostgreSQL image (default: the live project's).
set -euo pipefail
umask 077

usage() { echo "usage: $0 [--project NAME] [--report-dir DIR] <backup.tar.gz>" >&2; exit 2; }
refuse() { echo "[drill] REFUSED: $*" >&2; exit 2; }

PROJECT=""
REPORT_DIR=""
ARCHIVE_ARG=""
while [ $# -gt 0 ]; do
  case "$1" in
    --project) [ $# -ge 2 ] || usage; PROJECT="$2"; shift 2 ;;
    --report-dir) [ $# -ge 2 ] || usage; REPORT_DIR="$2"; shift 2 ;;
    -h|--help) usage ;;
    -*) echo "[drill] unknown option: $1" >&2; usage ;;
    *) [ -z "$ARCHIVE_ARG" ] || usage; ARCHIVE_ARG="$1"; shift ;;
  esac
done
[ -n "$ARCHIVE_ARG" ] || usage
[ -f "$ARCHIVE_ARG" ] || refuse "no such file: $ARCHIVE_ARG"
case "$ARCHIVE_ARG" in
  *.age) refuse "$ARCHIVE_ARG is encrypted. Decrypt it first, with the private key kept off this machine:
  age -d -i openrisk-backup.key -o openrisk-backup.tar.gz $ARCHIVE_ARG
  $0 openrisk-backup.tar.gz" ;;
esac
ARCHIVE="$(cd "$(dirname "$ARCHIVE_ARG")" && pwd)/$(basename "$ARCHIVE_ARG")"

HERE="$(cd "$(dirname "$0")/.." && pwd)"
LIVE_DIR="$HERE/deploy/selfhost"
REPORT_DIR="${REPORT_DIR:-$HERE/backups}"
if docker compose version >/dev/null 2>&1; then DC=(docker compose); else DC=(docker-compose); fi
command -v jq >/dev/null 2>&1 || refuse "jq is required (apt install jq)"

STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
PROJECT="${PROJECT:-openrisk-drill-$(printf '%s' "$STAMP" | tr 'A-Z' 'a-z')}"
printf '%s' "$PROJECT" | grep -Eq '^[a-z0-9][a-z0-9_-]*$' ||
  refuse "project name '$PROJECT': use lower-case letters, digits, - and _ only"

# --- Isolation, settled before anything is created ---------------------------
# The live project's name, as compose resolves it. A drill under that name
# would write into the live volumes, so it is refused, and so is any project
# that already owns a container, volume or network.
LIVE_CONFIG=""
if [ -f "$LIVE_DIR/.env" ]; then
  LIVE_CONFIG="$(cd "$LIVE_DIR" && "${DC[@]}" config --format json 2>/dev/null)" || LIVE_CONFIG=""
fi
LIVE_PROJECT="$(printf '%s' "$LIVE_CONFIG" | jq -r '.name // empty' 2>/dev/null || true)"
if [ -n "$LIVE_PROJECT" ] && [ "$PROJECT" = "$LIVE_PROJECT" ]; then
  refuse "'$PROJECT' is the live compose project of $LIVE_DIR. The drill only ever runs in a project of its own."
fi
if [ -z "$LIVE_PROJECT" ] && [ -n "${PROJECT##openrisk-drill-*}" ]; then
  refuse "the live compose project cannot be resolved (no readable $LIVE_DIR/.env), so '$PROJECT' cannot be shown to differ from it. Leave --project out, or name it openrisk-drill-<something>."
fi
leftovers() {
  {
    docker ps -aq --filter "label=com.docker.compose.project=$PROJECT"
    docker volume ls -q --filter "label=com.docker.compose.project=$PROJECT"
    docker network ls -q --filter "label=com.docker.compose.project=$PROJECT"
  } 2>/dev/null | sed '/^$/d'
}
[ -z "$(leftovers)" ] || refuse "compose project '$PROJECT' already has containers, volumes or networks. Pick another name."

BACKEND_IMAGE="${DRILL_BACKEND_IMAGE:-$(printf '%s' "$LIVE_CONFIG" | jq -r '.services.backend.image // empty' 2>/dev/null || true)}"
DB_IMAGE="${DRILL_DB_IMAGE:-$(printf '%s' "$LIVE_CONFIG" | jq -r '.services.db.image // empty' 2>/dev/null || true)}"
DB_IMAGE="${DB_IMAGE:-postgres:16-alpine}"
HELPER_IMAGE="${OPENRISK_HELPER_IMAGE:-redis:7-alpine}"
[ -n "$BACKEND_IMAGE" ] || refuse "no backend image: set DRILL_BACKEND_IMAGE"
docker image inspect "$BACKEND_IMAGE" >/dev/null 2>&1 ||
  refuse "backend image $BACKEND_IMAGE is not on this machine. Build it (cd deploy/selfhost && docker compose build backend) or set DRILL_BACKEND_IMAGE."

mkdir -p "$REPORT_DIR" || refuse "cannot create $REPORT_DIR"
REPORT_DIR="$(cd "$REPORT_DIR" && pwd)"
REPORT="$REPORT_DIR/drill-$STAMP.md"
[ ! -e "$REPORT" ] || refuse "$REPORT already exists"

# --- From here on, the exit trap tears the project down and writes the report.
# Inside the clone, not /tmp: the containers bind-mount this directory, and
# Docker Desktop shares only some host paths (/tmp is not one of them).
WORK="$(mktemp -d "$HERE/.drill-work.XXXXXX")"
COMPOSE=("${DC[@]}" -p "$PROJECT" -f "$WORK/compose/docker-compose.yml" --project-directory "$WORK/compose")
STARTED_AT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
T0="$(date +%s)"
RESTORE_SECONDS=""
STEP="starting"
RESULT=""
COUNTS_SOURCE=""
ARCHIVE_SECTION=""

say() { echo "[drill] $*"; }
fail() { RESULT="could not run: $STEP failed: $*"; echo "[drill] FAILED: $STEP: $*" >&2; exit 2; }

finish() {
  local rc=$?
  set +e
  trap - EXIT
  [ -n "$RESULT" ] || RESULT="could not run: stopped during $STEP"
  say "removing compose project $PROJECT ..."
  if [ -f "$WORK/compose/docker-compose.yml" ]; then
    "${COMPOSE[@]}" --profile tools down -v --remove-orphans --timeout 5 >/dev/null 2>&1
  fi
  local left
  left="$(leftovers)"
  local cleanup="Nothing left: no container, volume or network of project $PROJECT remains"
  if [ -n "$left" ]; then
    cleanup="NOT CLEAN: these objects of project $PROJECT remain: $(echo "$left" | tr '\n' ' ')"
    [ "$rc" -ne 0 ] || rc=2
    RESULT="$RESULT; clean-up incomplete"
  fi
  local ended_at total size
  ended_at="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  total=$(( $(date +%s) - T0 ))
  size="$(wc -c < "$ARCHIVE" | tr -d ' ')"
  {
    echo "# Restore drill, $STARTED_AT"
    echo
    echo "| | |"
    echo "|---|---|"
    echo "| Result | $RESULT |"
    echo "| Archive | $(basename "$ARCHIVE") |"
    echo "| Archive size | $size bytes |"
    echo "| Started | $STARTED_AT |"
    echo "| Ended | $ended_at |"
    echo "| Restore duration | ${RESTORE_SECONDS:-not reached} s (database loaded and files unpacked) |"
    echo "| Total duration | $total s (restore and checks) |"
    echo "| Row counts | ${COUNTS_SOURCE:-not read} |"
    echo "| Drill project | $PROJECT, removed at the end |"
    echo "| Images | backend $BACKEND_IMAGE, database $DB_IMAGE |"
    echo
    if [ -s "$WORK/checks.md" ]; then cat "$WORK/checks.md"; echo; fi
    if [ -s "$WORK/check.err" ]; then
      echo "## Messages from the checks"
      echo
      sed 's/^/    /' "$WORK/check.err"
      echo
    fi
    if [ -n "$ARCHIVE_SECTION" ]; then printf '%s\n\n' "$ARCHIVE_SECTION"; fi
    echo "## Clean-up"
    echo
    echo "$cleanup."
  } > "$REPORT"
  rm -rf "$WORK"
  say "report: $REPORT"
  say "result: $RESULT"
  exit "$rc"
}
trap finish EXIT

# --- Unpack the archive -------------------------------------------------------
STEP="extracting the archive"
mkdir "$WORK/archive" "$WORK/u" "$WORK/check" "$WORK/compose"
tar -C "$WORK/archive" -xzf "$ARCHIVE" || fail "tar could not read $ARCHIVE"
[ -f "$WORK/archive/database.sql" ] || fail "the archive holds no database.sql"

STEP="reading the row counts"
if [ -f "$WORK/archive/row-counts.tsv" ]; then
  cp "$WORK/archive/row-counts.tsv" "$WORK/check/row-counts.tsv"
  COUNTS_SOURCE="recorded by backup.sh (row-counts.tsv)"
else
  awk -f "$HERE/scripts/lib/dump-counts.awk" "$WORK/archive/database.sql" > "$WORK/check/row-counts.tsv" ||
    fail "counting the rows of database.sql"
  COUNTS_SOURCE="counted from database.sql: this archive predates #1630 and has no row-counts.tsv, so a row missing from the dump itself goes unseen"
fi
[ -s "$WORK/check/row-counts.tsv" ] || fail "the dump has no table with a tenant_id: nothing to compare"

for f in uploads.tgz uploads.sha256; do
  if [ -f "$WORK/archive/$f" ]; then mv "$WORK/archive/$f" "$WORK/u/"; fi
done
[ -f "$WORK/u/uploads.tgz" ] ||
  fail "the archive holds no uploads.tgz (made before #1502?): evidence files cannot be checked"

# The database user and name of the instance the dump came from, so its
# ownership statements load as they would on a real restore.
DB_USER="$(sed -n 's/^DB_USER=//p' "$WORK/archive/.env" 2>/dev/null | head -1)"; DB_USER="${DB_USER:-openrisk}"
DB_NAME="$(sed -n 's/^DB_NAME=//p' "$WORK/archive/.env" 2>/dev/null | head -1)"; DB_NAME="${DB_NAME:-openrisk}"
DB_PASSWORD="$(od -An -N24 -tx1 /dev/urandom | tr -d ' \n')"
printf '%s' "$DB_USER$DB_NAME" | grep -Eq '^[A-Za-z0-9_]+$' ||
  fail "DB_USER or DB_NAME in the archive's .env has characters the drill does not pass on"

# --- The scratch project ------------------------------------------------------
# Its own compose file: nothing of deploy/selfhost (its .env, secrets/,
# volumes, ports) is read or mounted.
yq_path() { printf "'%s'" "$(printf '%s' "$1" | sed "s/'/''/g")"; }
cat > "$WORK/compose/docker-compose.yml" <<YAML
services:
  db:
    image: $(yq_path "$DB_IMAGE")
    environment:
      POSTGRES_USER: $DB_USER
      POSTGRES_PASSWORD: $DB_PASSWORD
      POSTGRES_DB: $DB_NAME
    volumes:
      - data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U $DB_USER -d $DB_NAME"]
      interval: 2s
      timeout: 5s
      retries: 60
  unpack:
    image: $(yq_path "$HELPER_IMAGE")
    profiles: [tools]
    entrypoint: ["sh", "-c"]
    network_mode: none
    volumes:
      - uploads:/data
      - $(yq_path "$WORK/u:/backup:ro")
  check:
    image: $(yq_path "$BACKEND_IMAGE")
    profiles: [tools]
    entrypoint: ["/usr/local/bin/openrisk", "restore-check"]
    environment:
      DATABASE_URL: postgres://$DB_USER:$DB_PASSWORD@db:5432/$DB_NAME?sslmode=disable
    volumes:
      - uploads:/app/uploads:ro
      - $(yq_path "$WORK/check:/drill:ro")
volumes:
  data: {}
  uploads: {}
YAML

STEP="starting the scratch database"
say "restoring $(basename "$ARCHIVE") into project $PROJECT ..."
"${COMPOSE[@]}" up -d --wait db >/dev/null || fail "the database container did not become healthy"

STEP="loading database.sql"
say "loading database.sql ..."
"${COMPOSE[@]}" exec -T db psql -q -v ON_ERROR_STOP=1 -U "$DB_USER" -d "$DB_NAME" \
  < "$WORK/archive/database.sql" > "$WORK/psql.log" 2>&1 ||
  fail "psql stopped on an error: $(grep -m1 ERROR "$WORK/psql.log" || tail -1 "$WORK/psql.log")"

STEP="unpacking uploads.tgz"
say "unpacking uploads.tgz ..."
"${COMPOSE[@]}" run --rm -T unpack 'set -eu; tar -C /data -xzf /backup/uploads.tgz' >/dev/null ||
  fail "tar could not unpack uploads.tgz"
RESTORE_SECONDS=$(( $(date +%s) - T0 ))
say "restored in ${RESTORE_SECONDS}s"

# --- Checks -------------------------------------------------------------------
STEP="running the checks"
say "checking rows, evidence files and audit chains ..."
set +e
"${COMPOSE[@]}" run --rm -T check --counts /drill/row-counts.tsv --uploads /app/uploads --report - \
  > "$WORK/checks.md" 2> "$WORK/check.err"
rc=$?
set -e
# compose itself prints progress lines on stderr; keep only the check's own.
grep '^restore-check:' "$WORK/check.err" > "$WORK/check.err.own" || true
mv "$WORK/check.err.own" "$WORK/check.err"
case "$rc" in
  0) ;;
  1) RESULT="FAILED: $(sed -n 's/^restore-check: //p' "$WORK/check.err" | tail -1)"; exit 1 ;;
  *) fail "restore-check exited $rc" ;;
esac

STEP="checking uploads.sha256"
if [ -f "$WORK/u/uploads.sha256" ]; then
  set +e
  bad="$("${COMPOSE[@]}" run --rm -T unpack \
    'cd /data && sha256sum -c /backup/uploads.sha256 2>/dev/null | grep -v ": OK$"' 2>/dev/null)"
  set -e
  total="$(wc -l < "$WORK/u/uploads.sha256" | tr -d ' ')"
  if [ -n "$bad" ]; then
    ARCHIVE_SECTION="## Archive manifest

FAILED: these files do not match uploads.sha256 ($total listed):

$(printf '%s\n' "$bad" | sed 's/^/    /')"
    RESULT="FAILED: the archive check failed"
    exit 1
  fi
  ARCHIVE_SECTION="## Archive manifest

All $total files match uploads.sha256."
else
  ARCHIVE_SECTION="## Archive manifest

The archive has no uploads.sha256: not checked."
fi

STEP="done"
RESULT="PASSED: every check"
exit 0
