#!/usr/bin/env bash
# Dynamic Go build: memory + parallelism sized from container limits.
# Env knobs (optional):
#   GOMEM_PERCENT    default: 90  (GOMEMLIMIT = % of container memory)
#   MEM_PER_JOB_MIB  default: (auto) ≈ GOMEMLIMIT / ceil(CPUs/2)
#   MAX_RETRIES      default: 4
#   TIME_BIN         default: /usr/bin/time

set -Eeuo pipefail
export LC_ALL=C

GOMEM_PERCENT="${GOMEM_PERCENT:-90}"
MAX_RETRIES="${MAX_RETRIES:-4}"
TIME_BIN="${TIME_BIN:-/usr/bin/time}"

log()  { printf '[dyn-build] %s\n' "$*"; }
warn() { printf '[dyn-build][WARN] %s\n' "$*" >&2; }

bytes_to_mib() { awk -v b="$1" 'BEGIN{printf "%.0f", b/1024/1024}'; }

detect_cgroup_version() {
  [[ -f /sys/fs/cgroup/cgroup.controllers ]] && echo v2 || echo v1
}

detect_memory_limit() {
  local ver="$1" lim src
  if [[ "$ver" == "v2" && -r /sys/fs/cgroup/memory.max ]]; then
    lim="$(< /sys/fs/cgroup/memory.max)"; src="/sys/fs/cgroup/memory.max"
  elif [[ "$ver" == "v1" && -r /sys/fs/cgroup/memory/memory.limit_in_bytes ]]; then
    lim="$(< /sys/fs/cgroup/memory/memory.limit_in_bytes)"; src="/sys/fs/cgroup/memory/memory.limit_in_bytes"
  fi
  if [[ -z "$lim" || "$lim" == "max" || "$lim" -ge 9223372036854771712 ]]; then
    lim="$(awk '/MemTotal/ {print $2*1024}' /proc/meminfo)"; src="/proc/meminfo:MemTotal (fallback)"
  fi
  printf '%s|%s\n' "$lim" "$src"
}

detect_effective_cpus() {
  local ver="$1" cpus eff quota period
  cpus="$(nproc 2>/dev/null || getconf _NPROCESSORS_ONLN || echo 1)"
  eff="$cpus"
  if [[ "$ver" == "v2" && -r /sys/fs/cgroup/cpu.max ]]; then
    read -r quota period < /sys/fs/cgroup/cpu.max || true
    if [[ -n "${quota:-}" && "$quota" != "max" && -n "${period:-}" && "$period" -gt 0 ]]; then
      eff=$(( (quota + period - 1) / period ))  # ceil(quota/period)
      (( eff < 1 )) && eff=1
      (( eff > cpus )) && eff="$cpus"
    fi
  fi
  printf '%s|%s\n' "$eff" "$cpus"
}

build_with_p() {
  local P="$1" gomem="$2"
  log "go build with -p $P, GOMAXPROCS=$P, GOMEMLIMIT=$gomem"
  GOMEMLIMIT="$gomem" GOMAXPROCS="$P" CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    "$TIME_BIN" -v go build -p "$P" -ldflags="-s -w" -mod=vendor -o main .
}

# --- main ---
command -v go >/dev/null
command -v awk >/dev/null
[[ -x "$TIME_BIN" ]] || { warn "time binary not found at $TIME_BIN; continuing without peak-RSS"; TIME_BIN=""; }

log "start (GOMEM_PERCENT=$GOMEM_PERCENT, MAX_RETRIES=$MAX_RETRIES)"

ver="$(detect_cgroup_version)"
IFS='|' read -r LIM_BYTES LIM_SRC < <(detect_memory_limit "$ver")
GOMEMLIMIT_BYTES=$(( LIM_BYTES * GOMEM_PERCENT / 100 ))
GOMEMLIMIT_MIB="$(bytes_to_mib "$GOMEMLIMIT_BYTES")"
IFS='|' read -r EFF_CPUS HOST_CPUS < <(detect_effective_cpus "$ver")

log "cgroup: $ver, mem source: $LIM_SRC"
log "Detected memory limit : $LIM_BYTES bytes ($((LIM_BYTES/1024/1024)) MiB)"
log "Using GOMEMLIMIT       : ${GOMEM_PERCENT}% → $GOMEMLIMIT_BYTES bytes ($GOMEMLIMIT_MIB MiB)"
log "CPUs (host/eff)        : $HOST_CPUS/$EFF_CPUS"

# Auto derive MEM_PER_JOB_MIB if not provided: target initial p ≈ ceil(CPUs/2)
if [[ -z "${MEM_PER_JOB_MIB:-}" || "$MEM_PER_JOB_MIB" -le 0 ]]; then
  local_ptarget=$(( (EFF_CPUS + 1) / 2 ))     # ceil(EFF_CPUS/2)
  (( local_ptarget < 1 )) && local_ptarget=1
  # ceil division in MiB
  MEM_PER_JOB_MIB=$(( (GOMEMLIMIT_MIB + local_ptarget - 1) / local_ptarget ))
  # clamp to a sane lower bound to avoid excessive fan-out on tiny containers
  (( MEM_PER_JOB_MIB < 256 )) && MEM_PER_JOB_MIB=256
  log "Auto MEM_PER_JOB_MIB   : $MEM_PER_JOB_MIB MiB (target p≈$local_ptarget)"
else
  log "Heuristic per-job mem  : $MEM_PER_JOB_MIB MiB (provided)"
fi

PER_JOB_BYTES=$(( MEM_PER_JOB_MIB * 1024 * 1024 ))
PINIT=$(( GOMEMLIMIT_BYTES / (PER_JOB_BYTES > 0 ? PER_JOB_BYTES : 1) ))
(( PINIT < 1 )) && PINIT=1
(( PINIT > EFF_CPUS )) && PINIT="$EFF_CPUS"
log "Initial parallel builds: -p $PINIT"

p="$PINIT"
if ! build_with_p "$p" "$GOMEMLIMIT_BYTES"; then
  warn "Build failed at -p $p; reducing parallelism and retrying..."
  i=0
  while (( i < MAX_RETRIES )) && (( p > 1 )); do
    p=$(( (p + 1) / 2 ))  # ceil halve
    if build_with_p "$p" "$GOMEMLIMIT_BYTES"; then
      break
    fi
    i=$(( i + 1 ))
  done
fi

[[ -x main ]] || { warn "binary not found after build"; exit 1; }
log "Build succeeded with parallelism: -p $p"
