#!/usr/bin/env bash
# OpenRisk: scripted proof of the restore drill (#1630), one scenario per
# acceptance criterion, on the self-hosted compose stack.
#
#   scripts/ci/restore-drill-proof.sh [report-dir]
#
# Run it from a clone whose deploy/selfhost holds the .env of a running stack
# built by scripts/install.sh. It writes to that stack: it signs up a second
# organisation and uploads evidence in both, then takes one backup with
# scripts/backup.sh. It never restores over the stack: every drill runs in a
# project of its own. The drill reports go to report-dir (default
# backups/drill-proof), which CI uploads as an artefact.
#
# One line per check, PASS or FAIL; the exit status is non-zero if any failed.
#   C1  a backup with two tenants, evidence and audit events: the drill exits 0,
#       both tenants are listed with equal counts, the live stack is untouched
#   C2  an evidence file corrupted inside the archive: non-zero, the report
#       names the evidence id, the expected and the observed hash
#   C3  a row deleted from one tenant's table in the dump: non-zero, the report
#       names the table and the tenant
#   C4  a broken audit chain in the dump: non-zero, the report names the tenant
#   C5  after every drill, no container, volume or network of it remains
#   C6  the live project name as target: refused before any action
#   C0  no archive, or one that does not exist: refused with exit 2
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
OUT="${1:-$ROOT/backups/drill-proof}"
mkdir -p "$OUT"
OUT="$(cd "$OUT" && pwd)"
cd "$ROOT/deploy/selfhost"
if docker compose version >/dev/null 2>&1; then DC="docker compose"; else DC="docker-compose"; fi
command -v jq >/dev/null || { echo "jq is required"; exit 2; }
command -v python3 >/dev/null || { echo "python3 is required"; exit 2; }

PORT="$(grep -E '^BACKEND_PORT=' .env | cut -d= -f2)"; PORT="${PORT:-8080}"
API="http://localhost:${PORT}/api/v1"
ADMIN_EMAIL="$(grep -E '^INITIAL_ADMIN_EMAIL=' .env | cut -d= -f2-)"
[ -n "$ADMIN_EMAIL" ] || { echo "INITIAL_ADMIN_EMAIL is not set in deploy/selfhost/.env (install.sh writes it)"; exit 2; }
ADMIN_PASSWORD="$(grep -E '^INITIAL_ADMIN_PASSWORD=' .env | cut -d= -f2-)"
DB_USER="$(grep -E '^DB_USER=' .env | cut -d= -f2)"; DB_USER="${DB_USER:-openrisk}"
DB_NAME="$(grep -E '^DB_NAME=' .env | cut -d= -f2)"; DB_NAME="${DB_NAME:-openrisk}"
LIVE_PROJECT="$($DC config --format json | jq -r .name)"
WORK="$(mktemp -d "$ROOT/.drill-proof.XXXXXX")"
trap 'rm -rf "$WORK"' EXIT

FAILED=0; PASSED=0
pass() { PASSED=$((PASSED + 1)); echo "PASS  $*"; }
fail() { FAILED=$((FAILED + 1)); echo "FAIL  $*"; }
say()  { echo "----  $*"; }
sql()  { $DC exec -T db psql -U "$DB_USER" -d "$DB_NAME" -tAc "$1"; }

login() { # email password -> prints an access token
  local body res
  body="$(jq -n --arg e "$1" --arg p "$2" '{email:$e,password:$p}')"
  for attempt in $(seq 1 10); do
    res="$(curl -sS -w '\n%{http_code}' -X POST "$API/auth/login" -H 'Content-Type: application/json' -d "$body")"
    [ "$(tail -1 <<<"$res")" = "429" ] || break
    sleep $((attempt * 6))
  done
  sed '$d' <<<"$res" | jq -r '.token_pair.access_token // empty'
}
upload() { # token name -> prints the evidence id
  local f="$WORK/$2.txt"
  openssl rand -hex 2048 > "$f"
  curl -fsS -X POST "$API/evidence" -H "Authorization: Bearer $1" \
    -F "title=drill proof $2" -F "file=@$f;type=text/plain" | jq -r '.id // empty'
}

# Everything that tells whether the live stack moved: its containers and the
# rows per tenant of every table, read from a fresh dump.
live_snapshot() {
  $DC ps -q | sort
  $DC exec -T db pg_dump -U "$DB_USER" -d "$DB_NAME" | awk -f "$ROOT/scripts/lib/dump-counts.awk"
}
no_leftovers() { # project
  [ -z "$({
    docker ps -aq --filter "label=com.docker.compose.project=$1"
    docker volume ls -q --filter "label=com.docker.compose.project=$1"
    docker network ls -q --filter "label=com.docker.compose.project=$1"
  } | sed '/^$/d')" ]
}
# drill <project> <archive> -> sets RC and REPORT (the newest report of the run)
drill() {
  local dir="$OUT/$1"
  mkdir -p "$dir"
  set +e
  "$ROOT/scripts/restore-drill.sh" --project "$1" --report-dir "$dir" "$2" > "$dir/drill.log" 2>&1
  RC=$?
  set -e
  REPORT="$(find "$dir" -name 'drill-*.md' | sort | tail -1)"
  if no_leftovers "$1"; then pass "C5 $1: no container, volume or network left"
  else fail "C5 $1: objects of the drill project remain"; fi
}
# repack <archive> <new archive> <python editing the extracted dir in sys.argv[1]>
repack() {
  local d="$WORK/repack"
  rm -rf "$d"; mkdir -p "$d/a"
  tar -C "$d/a" -xzf "$1"
  python3 -I -c "$3" "$d/a"
  tar -C "$d/a" -czf "$2" .
}

# --- A stack with two tenants, evidence and audit events ----------------------
say "setting up two tenants on $API"
TOKEN_A="$(login "$ADMIN_EMAIL" "$ADMIN_PASSWORD")"
[ -n "$TOKEN_A" ] || { echo "administrator login failed"; exit 2; }
EMAIL_B="drill-proof-$(openssl rand -hex 4)@example.com"
# Upper case, lower case, digits and a symbol: the sign-up password rule.
PASSWORD_B="Dp-$(openssl rand -hex 12)"
res="$(curl -sS -w '\n%{http_code}' -X POST "$API/auth/register" -H 'Content-Type: application/json' \
  -d "$(jq -n --arg e "$EMAIL_B" --arg p "$PASSWORD_B" '{email:$e,password:$p,full_name:"Drill Proof",company_name:"Drill Proof B"}')")"
case "$(tail -1 <<<"$res")" in
  2*) ;;
  *) echo "sign-up of the second organisation failed: $(sed '$d' <<<"$res")"; exit 2 ;;
esac
TOKEN_B="$(login "$EMAIL_B" "$PASSWORD_B")"
[ -n "$TOKEN_B" ] || { echo "second organisation login failed"; exit 2; }
EV_A="$(upload "$TOKEN_A" a1)"; upload "$TOKEN_A" a2 >/dev/null
EV_B="$(upload "$TOKEN_B" b1)"
[ -n "$EV_A" ] && [ -n "$EV_B" ] || { echo "evidence upload failed"; exit 2; }
TENANT_A="$(sql "SELECT tenant_id FROM evidences WHERE id = '$EV_A'")"
TENANT_B="$(sql "SELECT tenant_id FROM evidences WHERE id = '$EV_B'")"
FILE_A="$(sql "SELECT file_ref FROM evidences WHERE id = '$EV_A'")"
HASH_A="$(sql "SELECT content_hash FROM evidences WHERE id = '$EV_A'")"
for t in "$TENANT_A" "$TENANT_B"; do
  n="$(sql "SELECT count(*) FROM audit_events WHERE tenant_id = '$t'")"
  [ "$n" -gt 0 ] || { echo "tenant $t has no audit events: the chain check would prove nothing"; exit 2; }
done
[ "$TENANT_A" != "$TENANT_B" ] || { echo "both uploads landed in one tenant"; exit 2; }
say "tenant A $TENANT_A, tenant B $TENANT_B"

"$ROOT/scripts/backup.sh" "$WORK/backups" > "$WORK/backup.log" 2>&1 || { cat "$WORK/backup.log"; exit 2; }
ARCHIVE="$(find "$WORK/backups" -name 'openrisk-backup-*.tar.gz' | sort | tail -1)"
tar -xzOf "$ARCHIVE" ./row-counts.tsv > "$WORK/row-counts.tsv" ||
  { echo "the backup holds no row-counts.tsv"; exit 2; }
say "backup $(basename "$ARCHIVE"), $(wc -l < "$WORK/row-counts.tsv") table and tenant pairs recorded"

# --- C0: missing input ----------------------------------------------------------
set +e
"$ROOT/scripts/restore-drill.sh" > "$WORK/c0a.log" 2>&1; rc_a=$?
"$ROOT/scripts/restore-drill.sh" "$WORK/no-such-backup.tar.gz" > "$WORK/c0b.log" 2>&1; rc_b=$?
set -e
if [ "$rc_a" = 2 ] && [ "$rc_b" = 2 ]; then pass "C0 no archive and a missing archive: exit 2 (got $rc_a, $rc_b)"
else fail "C0 no archive and a missing archive: expected exit 2, got $rc_a and $rc_b"; fi

# --- C6: the live project name is refused before any action ------------------------
before="$(live_snapshot)"
set +e
"$ROOT/scripts/restore-drill.sh" --project "$LIVE_PROJECT" --report-dir "$OUT/c6" "$ARCHIVE" > "$WORK/c6.log" 2>&1; rc=$?
set -e
if [ "$rc" = 2 ] && grep -q "REFUSED: '$LIVE_PROJECT' is the live compose project" "$WORK/c6.log" &&
   [ -z "$(find "$OUT/c6" -name 'drill-*.md' 2>/dev/null)" ] && [ "$(live_snapshot)" = "$before" ]; then
  pass "C6 --project $LIVE_PROJECT: refused (exit 2), no report, live stack unchanged"
else
  fail "C6 --project $LIVE_PROJECT: exit $rc, $(tail -1 "$WORK/c6.log")"
fi

# --- C1: the drill passes and the live stack does not move ---------------------------
before="$(live_snapshot)"
drill openrisk-drill-proof-c1 "$ARCHIVE"
after="$(live_snapshot)"
if [ "$RC" = 0 ] && grep -q "| Result | PASSED: every check |" "$REPORT"; then pass "C1 drill exit 0: $(basename "$REPORT")"
else fail "C1 drill exit $RC: $(tail -3 "$OUT/openrisk-drill-proof-c1/drill.log" | tr '\n' ' ')"; fi
ok_tenants=0
for t in "$TENANT_A" "$TENANT_B"; do
  n="$(awk -F'\t' -v t="$t" '$2 == t { s += $3 } END { print s + 0 }' "$WORK/row-counts.tsv")"
  if [ -n "$REPORT" ] && grep -q "| $t | $n | $n |" "$REPORT"; then ok_tenants=$((ok_tenants + 1)); fi
done
if [ "$ok_tenants" = 2 ]; then pass "C1 both tenants listed with equal counts in the report"
else fail "C1 only $ok_tenants of 2 tenants listed with equal counts"; fi
if [ "$after" = "$before" ]; then pass "C1 live stack untouched: same container ids, same rows per tenant"
else fail "C1 the live stack changed during the drill"; fi
for f in "Archive size" "Started" "Ended" "Restore duration"; do
  grep -q "| $f |" "${REPORT:-/dev/null}" || fail "C1 the report has no '$f' line"
done

# --- C2: a corrupted evidence file inside the archive ------------------------------
CORRUPT="tampered by the restore drill proof"
OBSERVED="$(printf '%s' "$CORRUPT" | sha256sum | cut -d' ' -f1)"
repack "$ARCHIVE" "$WORK/c2.tar.gz" "
import os, sys, subprocess, tempfile
d = sys.argv[1]
u = tempfile.mkdtemp(dir=d)
subprocess.run(['tar', '-C', u, '-xzf', os.path.join(d, 'uploads.tgz')], check=True)
with open(os.path.join(u, '$FILE_A'), 'w') as f:
    f.write('$CORRUPT')
subprocess.run(['tar', '-C', u, '-czf', os.path.join(d, 'uploads.tgz'), '.'], check=True)
subprocess.run(['rm', '-rf', u], check=True)
"
drill openrisk-drill-proof-c2 "$WORK/c2.tar.gz"
if [ "$RC" = 1 ] && grep -q "| $EV_A | $TENANT_A | $HASH_A | $OBSERVED |" "$REPORT"; then
  pass "C2 corrupted evidence: exit 1, report names $EV_A, expected $HASH_A, observed $OBSERVED"
else fail "C2 corrupted evidence: exit $RC, report $(basename "${REPORT:-none}")"; fi

# --- C3: a row deleted from one tenant's table in the dump -------------------------
repack "$ARCHIVE" "$WORK/c3.tar.gz" "
import sys, os
p = os.path.join(sys.argv[1], 'database.sql')
out, block, gone = [], None, False
for line in open(p, encoding='utf-8'):
    if line.startswith('COPY public.evidences '):
        block = line[line.index('(') + 1:line.rindex(')')].split(', ').index('tenant_id')
    elif block is not None and line == '\\\\.\n':
        block = None
    elif block is not None and not gone and line.rstrip('\n').split('\t')[block] == '$TENANT_B':
        gone = True
        continue
    out.append(line)
assert gone, 'no evidence row of tenant B in the dump'
open(p, 'w', encoding='utf-8').writelines(out)
"
drill openrisk-drill-proof-c3 "$WORK/c3.tar.gz"
if [ "$RC" = 1 ] && grep -q "| public.evidences | $TENANT_B | " "$REPORT"; then
  pass "C3 deleted row: exit 1, report names public.evidences and tenant $TENANT_B"
else fail "C3 deleted row: exit $RC, report $(basename "${REPORT:-none}")"; fi

# --- C4: a broken audit chain in the dump ------------------------------------------
repack "$ARCHIVE" "$WORK/c4.tar.gz" "
import sys, os
p = os.path.join(sys.argv[1], 'database.sql')
out, cols, done = [], None, False
for line in open(p, encoding='utf-8'):
    if line.startswith('COPY public.audit_events '):
        cols = line[line.index('(') + 1:line.rindex(')')].split(', ')
    elif cols is not None and line == '\\\\.\n':
        cols = None
    elif cols is not None and not done:
        f = line.rstrip('\n').split('\t')
        if f[cols.index('tenant_id')] == '$TENANT_A':
            f[cols.index('summary')] = 'rewritten after the fact'
            line = '\t'.join(f) + '\n'
            done = True
    out.append(line)
assert done, 'no audit event of tenant A in the dump'
open(p, 'w', encoding='utf-8').writelines(out)
"
drill openrisk-drill-proof-c4 "$WORK/c4.tar.gz"
if [ "$RC" = 1 ] && grep -q "^| $TENANT_A | [0-9]* | hash_mismatch |" "$REPORT"; then
  pass "C4 broken audit chain: exit 1, report names tenant $TENANT_A"
else fail "C4 broken audit chain: exit $RC, report $(basename "${REPORT:-none}")"; fi

echo "----  $PASSED passed, $FAILED failed; reports in $OUT"
[ "$FAILED" -eq 0 ]
