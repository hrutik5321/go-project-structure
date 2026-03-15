#!/usr/bin/env bash
# scripts/release.sh
#
# Production release script: build → test → migrate → deploy
# Usage:
#   ./scripts/release.sh                  # build binary + migrate + restart via compose
#   ./scripts/release.sh --skip-tests     # skip unit tests
#   ./scripts/release.sh --migrate-only   # only run migrations, skip build/deploy
#
set -euo pipefail

# ── Defaults ───────────────────────────────────────────────────────────────────
SKIP_TESTS=false
MIGRATE_ONLY=false
BINARY_NAME="server"

# ── Argument parsing ────────────────────────────────────────────────────────────
for arg in "$@"; do
  case "$arg" in
    --skip-tests)   SKIP_TESTS=true ;;
    --migrate-only) MIGRATE_ONLY=true ;;
    *)              echo "Unknown argument: $arg"; exit 1 ;;
  esac
done

# ── Helpers ─────────────────────────────────────────────────────────────────────
log()  { echo "[$(date '+%H:%M:%S')] $*"; }
fail() { echo "[$(date '+%H:%M:%S')] ERROR: $*" >&2; exit 1; }

step() {
  echo ""
  echo "╔══════════════════════════════════════════╗"
  printf  "║  %-40s  ║\n" "$*"
  echo "╚══════════════════════════════════════════╝"
}

# ── STEP 1: Build ────────────────────────────────────────────────────────────────
if [[ "$MIGRATE_ONLY" == "false" ]]; then
  step "1/4  Build"
  log "Running go build..."
  go build -o "bin/${BINARY_NAME}" ./cmd/server || fail "Build failed"
  log "Build succeeded → bin/${BINARY_NAME}"
fi

# ── STEP 2: Test ─────────────────────────────────────────────────────────────────
if [[ "$SKIP_TESTS" == "false" && "$MIGRATE_ONLY" == "false" ]]; then
  step "2/4  Test"
  log "Running tests..."
  go test ./... || fail "Tests failed — aborting release"
  log "All tests passed"
else
  log "⚠  Tests skipped"
fi

# ── STEP 3: Migrate ───────────────────────────────────────────────────────────────
step "3/4  Migrate"
log "Checking current migration version..."
go run ./cmd/migrate -command version || true

log "Applying pending migrations..."
go run ./cmd/migrate -command up || fail "Migration failed — aborting release, no deployment"
log "Migration completed successfully"

# ── STEP 4: Deploy ────────────────────────────────────────────────────────────────
if [[ "$MIGRATE_ONLY" == "false" ]]; then
  step "4/4  Deploy"
  if command -v docker &>/dev/null && docker compose version &>/dev/null 2>&1; then
    log "Restarting app via docker compose..."
    docker compose up -d --no-deps --build app || fail "docker compose deploy failed"
    log "App restarted. Waiting for health..."
    sleep 3
    docker compose ps app
  else
    log "Docker not available — skipping compose deploy"
    log "Start manually: bin/${BINARY_NAME}"
  fi
fi

echo ""
log "✓ Release complete"
