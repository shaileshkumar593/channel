#!/usr/bin/env bash
# step_timer.sh — Time any build step with ms precision; emit artifacts.
# Usage:
#   step_timer <name> -- <cmd...>
#   step_timer --summarize   # print sorted table to stdout
# Env:
#   METRICS_DIR (default: /artifacts/metrics)

set -Eeuo pipefail
umask 077

METRICS_DIR="${METRICS_DIR:-/artifacts/metrics}"
mkdir -p "${METRICS_DIR}"

# in scripts/step_timer.sh
ts_ms() {
  if date -u +%s%3N >/dev/null 2>&1; then
    date -u +%s%3N           # milliseconds, integer, no exponent
  else
    printf '%s000\n' "$(date -u +%s)"   # fallback: seconds → ms
  fi
}


sanitize() { printf '%s' "$1" | tr -c '[:alnum:]_-' '-' | tr -s '-'; }

summarize() {
  local tsv="${METRICS_DIR}/steps.tsv"
  [[ -s "$tsv" ]] || { echo "No steps recorded (${tsv} missing)"; exit 0; }
  # Columns: start_ms  elapsed_ms  exit  name
  echo "== Build Steps (ms) =="
  awk -F'\t' 'BEGIN{printf "%-28s %10s %6s %s\n","START (UTC)","ELAPSED","EXIT","NAME"}
  NR>1{
    cmd="date -u -d @"$1/1000" +\"%Y-%m-%dT%H:%M:%SZ\""; cmd | getline d; close(cmd);
    printf "%-28s %10d %6d %s\n", d, $2, $3, $4
  }' "$tsv" | sort
}

if [[ "${1:-}" == "--summarize" ]]; then
  summarize; exit 0
fi

[[ $# -ge 3 && "$2" == "--" ]] || { echo "Usage: step_timer <name> -- <cmd...>"; exit 2; }

name="$(sanitize "$1")"; shift 2
start="$(ts_ms)"
time_txt="${METRICS_DIR}/${name}.time.txt"
jsonl="${METRICS_DIR}/steps.jsonl"
tsv="${METRICS_DIR}/steps.tsv"

# Ensure headers for TSV once
if [[ ! -f "$tsv" ]]; then
  printf "start_ms\telapsed_ms\texit_code\tname\n" > "$tsv"
fi

# Prefer /usr/bin/time -v for resource stats if present
if command -v /usr/bin/time >/dev/null 2>&1; then
  set +e
  /usr/bin/time -v -- "$@" 2> "$time_txt"
  ec=$?
  set -e
else
  set +e
  "$@"
  ec=$?
  set -e
  : > "$time_txt"
fi

end="$(ts_ms)"
elapsed=$(( end - start ))

# JSONL
printf '{"name":"%s","start_ms":%s,"end_ms":%s,"elapsed_ms":%s,"exit_code":%s}\n' \
  "$name" "$start" "$end" "$elapsed" "$ec" >> "$jsonl"

# TSV
printf "%s\t%s\t%s\t%s\n" "$start" "$elapsed" "$ec" "$name" >> "$tsv"

# Emit quick line for build logs
printf '[step-timer] name=%s elapsed_ms=%s exit=%s\n' "$name" "$elapsed" "$ec"
exit "$ec"
