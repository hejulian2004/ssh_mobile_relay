#!/usr/bin/env bash
# Runs the 90% Go line coverage gate and 90% internal/telemetry sub-gate.
# Uses externally supplied MySQL/Redis DSNs (e.g. GitHub Actions service
# containers) and excludes generated protobuf/catalog code plus cmd/{relay,admin}/main.go.
set -euo pipefail

REPO_ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
MINIMUM="${BACKEND_COVERAGE_MINIMUM:-90}"
TELEMETRY_MINIMUM="${BACKEND_TELEMETRY_COVERAGE_MINIMUM:-$MINIMUM}"
RUN_DIR="$(mktemp -d "${TMPDIR:-/tmp}/ssh-mobile-relay-coverage.XXXXXX")"
RAW_PROFILE="$RUN_DIR/relay.raw.out"
FILTERED_PROFILE="$RUN_DIR/relay.filtered.out"
SUMMARY_FILE="$RUN_DIR/relay.summary.txt"
TELEMETRY_PROFILE="$RUN_DIR/telemetry.filtered.out"
TELEMETRY_SUMMARY_FILE="$RUN_DIR/telemetry.summary.txt"

cleanup() {
  rm -rf "$RUN_DIR"
}
trap cleanup EXIT

if ! command -v go >/dev/null 2>&1; then
  echo "Go is required for backend coverage." >&2
  exit 69
fi

COVERPKG="$(cd "$REPO_ROOT" && go list ./internal/... ./cmd/... | paste -sd, -)"
if [[ -z "$COVERPKG" ]]; then
  echo "Unable to enumerate Relay production packages." >&2
  exit 69
fi

(
  cd "$REPO_ROOT"
  go test ./... -count=1 -covermode=atomic -coverpkg="$COVERPKG" -coverprofile="$RAW_PROFILE"
)

{
  sed -n '1p' "$RAW_PROFILE"
  sed -n '2,$p' "$RAW_PROFILE" | grep -vE '\.pb\.go:|/cmd/(relay|admin|agent-gateway|sandbox-orchestrator|relay-v2-descriptor-check)/main\.go:|/internal/telemetry/generated/'
} > "$FILTERED_PROFILE"

{
  sed -n '1p' "$RAW_PROFILE"
  sed -n '2,$p' "$RAW_PROFILE" | grep -E '/internal/telemetry/' | grep -vE '/internal/telemetry/generated/'
} > "$TELEMETRY_PROFILE"

if ! grep -qE '/internal/telemetry/[^/]+\.go:' "$TELEMETRY_PROFILE"; then
  echo "Telemetry coverage profile is empty." >&2
  exit 65
fi

(cd "$REPO_ROOT" && go tool cover -func="$FILTERED_PROFILE") | tee "$SUMMARY_FILE"
total="$(awk '$1 == "total:" {gsub(/%/, "", $NF); print $NF}' "$SUMMARY_FILE")"
printf 'Filtered backend line coverage: %s%%\n' "$total"
if ! awk -v value="$total" -v minimum="$MINIMUM" 'BEGIN { exit !(value + 0 >= minimum + 0) }'; then
  echo "Backend coverage is below ${MINIMUM}%." >&2
  exit 1
fi

(cd "$REPO_ROOT" && go tool cover -func="$TELEMETRY_PROFILE") | tee "$TELEMETRY_SUMMARY_FILE"
telemetry_total="$(awk '$1 == "total:" {gsub(/%/, "", $NF); print $NF}' "$TELEMETRY_SUMMARY_FILE")"
printf 'Filtered telemetry line coverage: %s%%\n' "$telemetry_total"
if ! awk -v value="$telemetry_total" -v minimum="$TELEMETRY_MINIMUM" 'BEGIN { exit !(value + 0 >= minimum + 0) }'; then
  echo "Telemetry coverage is below ${TELEMETRY_MINIMUM}%." >&2
  exit 1
fi

printf 'Backend coverage gate passed: total %s%%, telemetry %s%% (minimum %s%%).\n' \
  "$total" "$telemetry_total" "$MINIMUM"
