#!/usr/bin/env bash

set -u

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO_ROOT=$(CDPATH= cd -- "$SCRIPT_DIR/../.." && pwd)
WORK_ROOT=$(CDPATH= cd -- "$REPO_ROOT/.." && pwd)

GO_BIN="$REPO_ROOT/bin/go"
OUT_BASE="$WORK_ROOT/.tmp/probe-sweep"
STAMP=$(date +%Y%m%d-%H%M%S)
OUT_DIR="$OUT_BASE/$STAMP"
BIN_DIR="$OUT_DIR/bin"
LOG_DIR="$OUT_DIR/logs"
SUMMARY="$OUT_DIR/summary.tsv"
REPORT="$OUT_DIR/REPORT.md"
REMOTE=""
LOADER=""
BUILD_ONLY=0
TIMEOUT_SECS=60

HOST_ONLY_PATTERN='^(phase6/probe_signals_sleep\.go|phase6/probe_tls_basic\.go|phase6/probe_tls_complex\.go|phase8/probe_fs_stress\.go|phase8/probe_http_realworld\.go|phase8/probe_net_ifaces\.go|phase8/probe_runtime_soak\.go|phase8/probe_unix_fdpass\.go)$'
COSMO_DISGUISED_PATTERN='^(phase5/probe_multicast_if\.go|phase6/probe_sysprocattr\.go)$'

usage() {
  cat <<'EOF'
Usage: testdata/probes/run-probes.sh [--build-only] [--remote user@host] [--loader remote-loader-path] [--timeout seconds]
EOF
}

while [ $# -gt 0 ]; do
  case "$1" in
    --build-only)
      BUILD_ONLY=1
      ;;
    --remote)
      shift
      [ $# -gt 0 ] || { echo "missing value for --remote" >&2; exit 2; }
      REMOTE=$1
      ;;
    --loader)
      shift
      [ $# -gt 0 ] || { echo "missing value for --loader" >&2; exit 2; }
      LOADER=$1
      ;;
    --timeout)
      shift
      [ $# -gt 0 ] || { echo "missing value for --timeout" >&2; exit 2; }
      TIMEOUT_SECS=$1
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "unknown argument: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
  shift
done

if [ -n "$REMOTE" ] && [ -z "$LOADER" ]; then
  echo "--loader is required with --remote" >&2
  exit 2
fi

if [ ! -x "$GO_BIN" ]; then
  echo "missing toolchain at $GO_BIN" >&2
  exit 1
fi

mkdir -p "$BIN_DIR" "$LOG_DIR" || exit 1
: >"$SUMMARY"

SSH_COMMON_OPTS=(
  -o BatchMode=yes
  -o ConnectTimeout=10
  -o ServerAliveInterval=5
  -o ServerAliveCountMax=6
)

write_row() {
  printf '%s\t%s\t%s\t%s\t%s\t%s\n' "$1" "$2" "$3" "$4" "$5" "$6" >>"$SUMMARY"
}

is_host_only() {
  printf '%s\n' "$1" | grep -Eq "$HOST_ONLY_PATTERN"
}

run_with_timeout() {
  local log=$1
  shift
  (
    "$@"
  ) >"$log" 2>&1 &
  local pid=$!
  local waited=0
  while kill -0 "$pid" 2>/dev/null; do
    if [ "$waited" -ge "$TIMEOUT_SECS" ]; then
      kill "$pid" 2>/dev/null || true
      wait "$pid" 2>/dev/null || true
      echo "TIMEOUT after ${TIMEOUT_SECS}s" >>"$log"
      return 124
    fi
    sleep 1
    waited=$((waited + 1))
  done
  wait "$pid"
  return $?
}

remote_setup() {
  [ -n "$REMOTE" ] || return 0
  REMOTE_HOME=$(ssh -n "${SSH_COMMON_OPTS[@]}" "$REMOTE" 'printf %s "$HOME"') || return 1
  REMOTE_ROOT="$REMOTE_HOME/probe-sweep-$STAMP"
  REMOTE_WRAPPER="$REMOTE_ROOT/remote_probe_runner.py"
  ssh -n "${SSH_COMMON_OPTS[@]}" "$REMOTE" "mkdir -p \"$REMOTE_ROOT\"" || return 1
  scp "${SSH_COMMON_OPTS[@]}" "$SCRIPT_DIR/remote_probe_runner.py" "$REMOTE:$REMOTE_WRAPPER" </dev/null >/dev/null || return 1
  return 0
}

remote_run_cosmo() {
  local probe=$1
  local bin=$2
  local log=$3
  local name remote_bin rc
  name=$(basename "$bin")
  remote_bin="$REMOTE_ROOT/$name"
  if ! scp "${SSH_COMMON_OPTS[@]}" "$bin" "$REMOTE:$remote_bin" </dev/null >/dev/null; then
    write_row "SCP_FAIL" "$probe" "cosmo" "amd64" "remote" "$log"
    return
  fi
  ssh -n "${SSH_COMMON_OPTS[@]}" "$REMOTE" "chmod +x \"$remote_bin\" \"$REMOTE_WRAPPER\" && loader_path=$LOADER && /usr/bin/python3 \"$REMOTE_WRAPPER\" \"\$loader_path\" \"$remote_bin\" \"$TIMEOUT_SECS\"" >"$log" 2>&1
  rc=$?
  case "$rc" in
    0) write_row "RUN_OK" "$probe" "cosmo" "amd64" "remote" "$log" ;;
    124) write_row "RUN_TIMEOUT" "$probe" "cosmo" "amd64" "remote" "$log" ;;
    *) write_row "RUN_FAIL" "$probe" "cosmo" "amd64" "remote" "$log" ;;
  esac
}

remote_run_host() {
  local probe=$1
  local bin=$2
  local log=$3
  local arch=$4
  local name remote_bin rc
  name=$(basename "$bin")
  remote_bin="$REMOTE_ROOT/$name"
  if ! scp "${SSH_COMMON_OPTS[@]}" "$bin" "$REMOTE:$remote_bin" </dev/null >/dev/null; then
    write_row "SCP_FAIL" "$probe" "darwin" "$arch" "remote" "$log"
    return
  fi
  ssh -n "${SSH_COMMON_OPTS[@]}" "$REMOTE" "chmod +x \"$remote_bin\" \"$REMOTE_WRAPPER\" && /usr/bin/python3 \"$REMOTE_WRAPPER\" --direct \"$remote_bin\" \"$TIMEOUT_SECS\"" >"$log" 2>&1
  rc=$?
  case "$rc" in
    0) write_row "RUN_OK" "$probe" "darwin" "$arch" "remote" "$log" ;;
    124) write_row "RUN_TIMEOUT" "$probe" "darwin" "$arch" "remote" "$log" ;;
    *) write_row "RUN_FAIL" "$probe" "darwin" "$arch" "remote" "$log" ;;
  esac
}

build_probe() {
  local probe_rel=$1
  local goos=$2
  local goarch=$3
  local out_bin=$4
  local build_log=$5
  local dep_target=${6-}
  local helper_arg=${7-}

  (
    cd "$REPO_ROOT" || exit 1
    if [ -n "$dep_target" ]; then
      export MACOSX_DEPLOYMENT_TARGET="$dep_target"
    fi
    local probe_arg="./testdata/probes/$probe_rel"
    local helper_build_arg=""
    if [ -n "$helper_arg" ]; then
      helper_build_arg="./testdata/probes/phase10/$(basename "$helper_arg")"
    fi
    env \
      GOROOT="$REPO_ROOT" \
      GOOS="$goos" \
      GOARCH="$goarch" \
      GOCACHE="$WORK_ROOT/.tmp/gocache-probes" \
      GOMODCACHE="$WORK_ROOT/.tmp/gomodcache-probes" \
      GODEBUG=goindex=0 \
      "$GO_BIN" build -o "$out_bin" "$probe_arg" ${helper_build_arg:+"$helper_build_arg"}
  ) >"$build_log" 2>&1
}

run_local_cosmo() {
  local probe=$1
  local bin=$2
  local log=$3
  local rc
  run_with_timeout "$log" /bin/sh "$bin"
  rc=$?
  case "$rc" in
    0) write_row "RUN_OK" "$probe" "cosmo" "arm64" "local" "$log" ;;
    124) write_row "RUN_TIMEOUT" "$probe" "cosmo" "arm64" "local" "$log" ;;
    *) write_row "RUN_FAIL" "$probe" "cosmo" "arm64" "local" "$log" ;;
  esac
}

run_local_host() {
  local probe=$1
  local bin=$2
  local log=$3
  local rc
  run_with_timeout "$log" "$bin"
  rc=$?
  case "$rc" in
    0) write_row "RUN_OK" "$probe" "darwin" "arm64" "local" "$log" ;;
    124) write_row "RUN_TIMEOUT" "$probe" "darwin" "arm64" "local" "$log" ;;
    *) write_row "RUN_FAIL" "$probe" "darwin" "arm64" "local" "$log" ;;
  esac
}

print_report() {
  {
    echo "# Probe Sweep"
    echo
    echo "- output: $OUT_DIR"
    echo "- summary: $SUMMARY"
    echo
    echo "## Totals"
    awk -F '\t' '{count[$1]++} END {for (k in count) printf "- %s %d\n", k, count[k] | "sort"}' "$SUMMARY"
    echo
    echo "## By Target"
    awk -F '\t' '
      {
        key=$3 "/" $4
        count[key ":" $1]++
      }
      END {
        for (k in count) printf "- %s %d\n", k, count[k] | "sort"
      }
    ' "$SUMMARY"
  } >"$REPORT"
  cat "$REPORT"
}

remote_setup || {
  if [ -n "$REMOTE" ]; then
    echo "remote setup failed" >&2
    exit 1
  fi
}

PROBES=$(cd "$SCRIPT_DIR" && find phase* -name 'probe_*.go' | sort)

for probe in $PROBES; do
  case "$probe" in
    phase10/helpers_cosmo.go|phase10/helpers_darwin.go)
      continue
      ;;
  esac

  base=$(basename "$probe" .go)

  if is_host_only "$probe"; then
    local_bin="$BIN_DIR/${base}_darwin_arm64"
    local_build_log="$LOG_DIR/${base}_darwin_arm64.build.log"
    build_probe "$probe" darwin arm64 "$local_bin" "$local_build_log"
    if [ $? -eq 0 ]; then
      write_row "BUILD_OK" "$probe" "darwin" "arm64" "build" "$local_bin"
      if [ "$BUILD_ONLY" -eq 0 ]; then
        run_local_host "$probe" "$local_bin" "$LOG_DIR/${base}_darwin_arm64.run.log"
      fi
    else
      write_row "BUILD_FAIL" "$probe" "darwin" "arm64" "build" "$local_build_log"
    fi

    amd_bin="$BIN_DIR/${base}_darwin_amd64"
    amd_build_log="$LOG_DIR/${base}_darwin_amd64.build.log"
    build_probe "$probe" darwin amd64 "$amd_bin" "$amd_build_log" "11.0"
    if [ $? -eq 0 ]; then
      write_row "BUILD_OK" "$probe" "darwin" "amd64" "build" "$amd_bin"
      if [ "$BUILD_ONLY" -eq 0 ] && [ -n "$REMOTE" ]; then
        remote_run_host "$probe" "$amd_bin" "$LOG_DIR/${base}_darwin_amd64.run.log" amd64
      fi
    else
      write_row "BUILD_FAIL" "$probe" "darwin" "amd64" "build" "$amd_build_log"
    fi
    continue
  fi

  fat_bin="$BIN_DIR/${base}.com"
  fat_build_log="$LOG_DIR/${base}.build.log"
  helper_arg=""
  case "$probe" in
    phase10/probe_hostfs_syscalls.go)
      helper_arg="$SCRIPT_DIR/phase10/helpers_cosmo.go"
      ;;
  esac
  build_probe "$probe" cosmo amd64,arm64 "$fat_bin" "$fat_build_log" "" "$helper_arg"
  if [ $? -eq 0 ]; then
    write_row "BUILD_OK" "$probe" "cosmo" "amd64,arm64" "build" "$fat_bin"
    if [ "$BUILD_ONLY" -eq 0 ]; then
      run_local_cosmo "$probe" "$fat_bin" "$LOG_DIR/${base}_cosmo_arm64.run.log"
      if [ -n "$REMOTE" ]; then
        remote_run_cosmo "$probe" "$fat_bin" "$LOG_DIR/${base}_cosmo_amd64.run.log"
      fi
    fi
  else
    write_row "BUILD_FAIL" "$probe" "cosmo" "amd64,arm64" "build" "$fat_build_log"
  fi
done

print_report
