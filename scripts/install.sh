#!/usr/bin/env bash
# OpenRisk — one-command self-host installer.
#
# Tested on a clean Ubuntu 24.04 and Debian 12 VM (see the monthly CI job
# .github/workflows/selfhost-install.yml, which provisions a fresh runner and
# runs this end-to-end). It is idempotent: re-running keeps your existing .env
# and keys.
#
#   curl -fsSL https://raw.githubusercontent.com/opendefender/Risk/master/scripts/install.sh | bash
# or, from a clone:
#   ./scripts/install.sh
#
# The administrator's address is yours to choose (#1917): the installer asks for
# it, or takes --admin-email <address> / INITIAL_ADMIN_EMAIL for an unattended
# run, and refuses to continue without it on a new install. Through the curl
# one-liner above, pass it after `bash -s --`, for example
# `bash -s -- --admin-email you@example.com`.
set -euo pipefail

REPO_URL="${OPENRISK_REPO_URL:-https://github.com/opendefender/Risk.git}"
BRANCH="${OPENRISK_BRANCH:-master}"

log()  { printf '\033[1;36m[openrisk]\033[0m %s\n' "$*"; }
warn() { printf '\033[1;33m[openrisk]\033[0m %s\n' "$*"; }
die()  { printf '\033[1;31m[openrisk]\033[0m %s\n' "$*" >&2; exit 1; }

usage() {
  cat <<'USAGE'
Usage: install.sh [--admin-email <address>]

  --admin-email <address>  the administrator's sign-in address. Without it the
                           installer asks; with no terminal to ask on (CI,
                           cron) it needs this flag or INITIAL_ADMIN_EMAIL set
                           in the environment, and stops without it. Used only
                           on a new install: an existing .env keeps its value.
USAGE
}

ADMIN_EMAIL_ARG="${INITIAL_ADMIN_EMAIL:-}"
while [ $# -gt 0 ]; do
  case "$1" in
    --admin-email)
      [ $# -ge 2 ] || die "--admin-email needs an address."
      ADMIN_EMAIL_ARG="$2"; shift 2 ;;
    --admin-email=*) ADMIN_EMAIL_ARG="${1#*=}"; shift ;;
    -h|--help) usage; exit 0 ;;
    *) usage >&2; die "Unknown option: $1" ;;
  esac
done

# A bare address with a dotted domain; the backend applies the same rule and
# refuses to boot on anything else. Judged on the whole value, newline and CR
# refused outright (a second line would otherwise become a line of .env), after
# trimming and lower-casing as the backend does.
normalise_email() { printf '%s' "$1" | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//' | tr '[:upper:]' '[:lower:]'; }
valid_email() {
  case "$1" in *$'\n'*|*$'\r'*) return 1 ;; esac
  local e; e="$(normalise_email "$1")"
  [[ "$e" =~ ^[a-z0-9._%+-]+@[a-z0-9-]+(\.[a-z0-9-]+)+$ ]]
}

# Can the operator be asked? stdin is the script itself under the curl
# one-liner, so the question goes to the terminal directly, when there is one.
can_prompt() { ( : </dev/tty ) 2>/dev/null; }

# --- 1. Prerequisites --------------------------------------------------------
command -v docker >/dev/null 2>&1 || die "Docker is not installed. See https://docs.docker.com/engine/install/"
if docker compose version >/dev/null 2>&1; then
  DC="docker compose"
elif command -v docker-compose >/dev/null 2>&1; then
  DC="docker-compose"
else
  die "Docker Compose plugin is not installed. See https://docs.docker.com/compose/install/"
fi
docker info >/dev/null 2>&1 || die "Cannot talk to the Docker daemon (is it running / do you have permission?)."

# --- 2. Locate the repo (clone if piped from curl) ---------------------------
if [ -f "deploy/selfhost/docker-compose.yml" ]; then
  ROOT="$(pwd)"
elif [ -f "$(dirname "$0")/../deploy/selfhost/docker-compose.yml" ]; then
  ROOT="$(cd "$(dirname "$0")/.." && pwd)"
else
  command -v git >/dev/null 2>&1 || die "git is required to fetch OpenRisk."
  ROOT="${OPENRISK_DIR:-$HOME/openrisk}"
  if [ ! -d "$ROOT/.git" ]; then
    log "Cloning OpenRisk into $ROOT ..."
    git clone --depth 1 --branch "$BRANCH" "$REPO_URL" "$ROOT"
  fi
fi
cd "$ROOT/deploy/selfhost"
log "Deployment directory: $(pwd)"

# --- 3. Secret generation helpers -------------------------------------------
rand_hex() { openssl rand -hex "${1:-32}"; }
rand_b64_32() { openssl rand -base64 32; }
command -v openssl >/dev/null 2>&1 || die "openssl is required to generate secrets."

# --- 4. RSA keypair for RS256 JWTs ------------------------------------------
mkdir -p secrets
if [ ! -f secrets/private.pem ]; then
  log "Generating RS256 keypair ..."
  openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out secrets/private.pem 2>/dev/null
  openssl rsa -in secrets/private.pem -pubout -out secrets/public.pem 2>/dev/null
  chmod 600 secrets/private.pem
else
  log "RSA keypair already present — keeping it."
fi

# --- 5a. The administrator's address, settled BEFORE anything is written ------
# An aborted run (no terminal and no flag, or five bad answers) must leave no
# half-written .env: the next run would take it for a finished install and never
# ask. INITIAL_ADMIN_EMAIL: kept when .env already holds one; else the flag or
# the environment; else asked, when this install has no administrator password
# yet (a new .env, or one that never got that far). An .env that predates #1917
# has its administrator already, so it is not asked: the backend only reads the
# address when the users table is empty.
EXISTING_EMAIL=""
NEEDS_ADMIN=1
if [ -f .env ]; then
  EXISTING_EMAIL="$(grep -E '^INITIAL_ADMIN_EMAIL=.+' .env | head -1 | cut -d= -f2- || true)"
  if grep -qE '^INITIAL_ADMIN_PASSWORD=.+' .env; then NEEDS_ADMIN=0; fi
fi
ADMIN_EMAIL="$EXISTING_EMAIL"
if [ -n "$ADMIN_EMAIL" ]; then
  if [ -n "$ADMIN_EMAIL_ARG" ] && [ "$(normalise_email "$ADMIN_EMAIL_ARG")" != "$ADMIN_EMAIL" ]; then
    warn "INITIAL_ADMIN_EMAIL is already set in .env (${ADMIN_EMAIL}); keeping it."
  fi
elif [ -n "$ADMIN_EMAIL_ARG" ]; then
  valid_email "$ADMIN_EMAIL_ARG" || die "The administrator email is not a valid single-line address."
  ADMIN_EMAIL="$(normalise_email "$ADMIN_EMAIL_ARG")"
elif [ "$NEEDS_ADMIN" -eq 1 ]; then
  if can_prompt; then
    log "Which email address should the administrator sign in with? It is also where"
    log "password-reset links are sent, so use a mailbox you read."
    for _ in 1 2 3 4 5; do
      printf '\033[1;36m[openrisk]\033[0m Administrator email: ' >/dev/tty
      IFS= read -r answer </dev/tty || answer=""
      if valid_email "$answer"; then ADMIN_EMAIL="$(normalise_email "$answer")"; break; fi
      warn "That is not a valid email address."
    done
    [ -n "$ADMIN_EMAIL" ] || die "No valid administrator email given. Nothing was written."
  else
    die "No administrator email. Run: ./install.sh --admin-email you@example.com (or set INITIAL_ADMIN_EMAIL)."
  fi
fi

# --- 5. .env with strong random secrets -------------------------------------
# set_kv is defined outside the block below so it can also fill a key that an
# older install predates, without rewriting that install's other settings.
set_kv() { # key value
  if grep -q "^$1=" .env; then
    # Use a temp file so any char in $2 is safe.
    awk -v k="$1" -v v="$2" 'BEGIN{FS=OFS="="} $1==k{$0=k"="v} {print}' .env > .env.tmp && mv .env.tmp .env
  else
    printf '%s=%s\n' "$1" "$2" >> .env
  fi
}

# 32 alphanumeric characters from OpenSSL's CSPRNG (the backend requires >= 12
# and three character classes). Deliberately not `tr -dc < /dev/urandom | head`:
# head closing the pipe SIGPIPEs its producer, which trips `set -o pipefail`.
gen_password() {
  local raw
  raw="$(openssl rand -base64 64 | tr -d '\n+/=')"
  printf '%s' "${raw:0:32}"
}

if [ ! -f .env ]; then
  log "Creating .env with generated secrets ..."
  cp .env.example .env
  set_kv DB_PASSWORD "$(rand_hex 24)"
  set_kv MFA_ENCRYPTION_KEY "$(rand_hex 32)"       # 32 bytes hex → 64 chars; backend takes 32 bytes
  set_kv SCANNER_CREDENTIAL_KEY "$(rand_b64_32)"
  set_kv AUDIT_EXPORT_KEY "$(rand_b64_32)"
else
  log ".env already present — keeping your configuration."
fi

# The audit hash key (D-065, #879) arrived after the first installs, and the
# backend refuses to boot without it. Fill it on an existing .env too, once:
# changing it later breaks the link between older and newer audit entries.
# MFA_ENCRYPTION_KEY has always been generated here, but a hand-made .env may
# lack it, and production now refuses to boot without it (#1062). Filled only
# when absent: secrets encrypted without a key are moved onto it at boot, and
# an existing key must never change.
if ! grep -qE '^[[:space:]]*(export[[:space:]]+)?MFA_ENCRYPTION_KEY=[^[:space:]]' .env; then
  set_kv MFA_ENCRYPTION_KEY "$(rand_hex 32)"
fi

# Same for SCANNER_CREDENTIAL_KEY (#1200): production refuses to boot without
# it, and credentials saved while it was unset move onto it at boot.
if ! grep -qE '^[[:space:]]*(export[[:space:]]+)?SCANNER_CREDENTIAL_KEY=[^[:space:]]' .env; then
  set_kv SCANNER_CREDENTIAL_KEY "$(rand_b64_32)"
fi

# Any existing line counts, however it is written (`export`, leading spaces):
# adding a second one could silently replace the key in use.
if ! grep -qE '^[[:space:]]*(export[[:space:]]+)?AUDIT_HASH_KEY=[^[:space:]]' .env; then
  set_kv AUDIT_HASH_KEY "$(rand_b64_32)"
fi

# The first administrator.
#
# APP_ENV is `production` in the self-hosted compose, and in production the
# backend REFUSES TO BOOT rather than seed a publicly-known default password
# (handler.SeedAdminUser). Without this the container fatally restart-loops on a
# fresh database, which is why the install never completed (#328).
#
# So the password is generated here and stored in .env, next to DB_PASSWORD and
# the encryption keys, with the same 0600. On the first boot — and only then,
# because the seeder runs when the users table is empty — the backend creates
# the administrator with it, together with an organisation and a root
# membership, so the account can actually sign in.
#
# It is generated ONCE and then kept: regenerating it on a re-run would print a
# password that no longer matches the seeded account.
#
# The address is the operator's (#1917). Nothing is ever created under an address
# the project owns, so a "forgot password" mail can only reach the operator.
if ! grep -qE '^INITIAL_ADMIN_PASSWORD=.+' .env; then
  set_kv INITIAL_ADMIN_PASSWORD "$(gen_password)"
  ADMIN_IS_NEW=1
else
  ADMIN_IS_NEW=0
fi

# Persist the address resolved above (step 5, before anything was written).
if [ -n "$ADMIN_EMAIL" ] && [ -z "$EXISTING_EMAIL" ]; then
  set_kv INITIAL_ADMIN_EMAIL "$ADMIN_EMAIL"
fi
chmod 600 .env

# --- 6. Bring the stack up ---------------------------------------------------
# The uploads move first (#1502): `up` below recreates the backend container,
# and an older install still holds its evidence files in that container's
# layer. Idempotent, and a no-op on a fresh install beyond writing its marker.
# If it fails, stop here: recreating the container would lose those files.
log "Moving uploaded files into the openrisk_uploads volume (once) ..."
bash "$ROOT/scripts/migrate-uploads.sh" ||
  die "The uploads migration failed; the stack was NOT recreated, so no file is lost. Fix the cause above and re-run."

log "Building and starting the stack (this can take a few minutes on first run) ..."
$DC up -d --build

# --- 7. Wait for backend health ---------------------------------------------
PORT="$(grep -E '^BACKEND_PORT=' .env | cut -d= -f2)"; PORT="${PORT:-8080}"
FPORT="$(grep -E '^FRONTEND_PORT=' .env | cut -d= -f2)"; FPORT="${FPORT:-3000}"
log "Waiting for the backend to become healthy on :$PORT ..."
HEALTHY=0
for _ in $(seq 1 60); do
  if curl -fsS "http://localhost:${PORT}/api/v1/health" >/dev/null 2>&1; then
    HEALTHY=1
    break
  fi
  sleep 3
done
if [ "$HEALTHY" -ne 1 ]; then
  warn "Backend did not report healthy in time. Inspect logs with:"
  warn "  (cd deploy/selfhost && $DC logs backend)"
  exit 1
fi
log "Backend is healthy."

# --- 8. Tell the operator what they have ------------------------------------
# An install that stops at "the stack is up" is not finished: the operator still
# has to work out how to get in.
ADMIN_PASSWORD="$(grep -E '^INITIAL_ADMIN_PASSWORD=' .env | cut -d= -f2-)"

log "✅ OpenRisk is up."
log "   • App:  http://localhost:${FPORT}"
log "   • API:  http://localhost:${PORT}/api/v1"
log "   • Logs: (cd deploy/selfhost && $DC logs -f)"
printf '\n'
if [ -n "$ADMIN_EMAIL" ]; then
  log "Sign in with:"
  log "   • Email:    ${ADMIN_EMAIL}"
  log "   • Password: ${ADMIN_PASSWORD}"
else
  # An .env that predates #1917 and holds no address: the administrator it
  # seeded earlier is in the database, under the address chosen then. If the
  # database is new, nothing was created and the setup page is open.
  log "No INITIAL_ADMIN_EMAIL in .env. If this database is new, no account exists yet:"
  log "   • open http://localhost:${FPORT}/setup"
  log "   • setup token: (cd deploy/selfhost && $DC exec backend cat /app/uploads/.setup/setup_token)"
  log "An existing install keeps signing in with the address it already has."
fi
printf '\n'
# Both branches have to be true even when a previous run died AFTER writing .env
# but before the stack ever came up — in that case the operator has never seen a
# successful install, and telling them the password is "unchanged from your
# existing install" is simply false.
if [ "$ADMIN_IS_NEW" -eq 1 ]; then
  warn "Change this password on first login. It is stored in deploy/selfhost/.env (0600)."
else
  log "This value comes from deploy/selfhost/.env (0600). If you have already"
  log "changed the password in the app, the app is right and .env is stale."
fi
printf '\n'
log "Source, issues and discussions: https://github.com/opendefender/Risk"
log "If it helps your team, a GitHub star helps other risk teams find it."

exit 0
