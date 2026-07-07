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
DARWIN_AMD64_REMOTE=""
LINUX_AMD64_REMOTE=""
LINUX_ARM64_REMOTE=""
WINDOWS_AMD64_REMOTE=""
WINDOWS_AMD64_ROOT=""
BUILD_ONLY=0
TIMEOUT_SECS=60
ONLY_PATTERN=""
SKIP_LOCAL_COSMO=0

HOST_ONLY_PATTERN='^(phase6/probe_signals_sleep\.go|phase6/probe_tls_basic\.go|phase6/probe_tls_complex\.go|phase8/probe_fs_stress\.go|phase8/probe_http_realworld\.go|phase8/probe_net_ifaces\.go|phase8/probe_runtime_soak\.go|phase8/probe_unix_fdpass\.go)$'
COSMO_DISGUISED_PATTERN='^(phase5/probe_multicast_if\.go|phase6/probe_sysprocattr\.go)$'

usage() {
  cat <<'EOF'
Usage: testdata/probes/run-probes.sh [--build-only] [--darwin-amd64 user@host] [--linux-amd64 user@host] [--linux-arm64 user@host] [--windows-amd64 user@host] [--windows-root path] [--timeout seconds] [--only regex] [--skip-local-cosmo]
EOF
}

while [ $# -gt 0 ]; do
  case "$1" in
    --build-only)
      BUILD_ONLY=1
      ;;
    --darwin-amd64)
      shift
      [ $# -gt 0 ] || { echo "missing value for --darwin-amd64" >&2; exit 2; }
      DARWIN_AMD64_REMOTE=$1
      ;;
    --linux-amd64)
      shift
      [ $# -gt 0 ] || { echo "missing value for --linux-amd64" >&2; exit 2; }
      LINUX_AMD64_REMOTE=$1
      ;;
    --linux-arm64)
      shift
      [ $# -gt 0 ] || { echo "missing value for --linux-arm64" >&2; exit 2; }
      LINUX_ARM64_REMOTE=$1
      ;;
    --windows-amd64)
      shift
      [ $# -gt 0 ] || { echo "missing value for --windows-amd64" >&2; exit 2; }
      WINDOWS_AMD64_REMOTE=$1
      ;;
    --windows-root)
      shift
      [ $# -gt 0 ] || { echo "missing value for --windows-root" >&2; exit 2; }
      WINDOWS_AMD64_ROOT=$1
      ;;
    --timeout)
      shift
      [ $# -gt 0 ] || { echo "missing value for --timeout" >&2; exit 2; }
      TIMEOUT_SECS=$1
      ;;
    --only)
      shift
      [ $# -gt 0 ] || { echo "missing value for --only" >&2; exit 2; }
      ONLY_PATTERN=$1
      ;;
    --skip-local-cosmo)
      SKIP_LOCAL_COSMO=1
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
  local remote=$1
  local home_var=$2
  local root_var=$3
  local wrapper_var=$4
  local remote_home remote_root remote_wrapper
  [ -n "$remote" ] || return 0
  remote_home=$(ssh -n "${SSH_COMMON_OPTS[@]}" "$remote" 'printf %s "$HOME"') || return 1
  remote_root="$remote_home/probe-sweep-$STAMP"
  remote_wrapper="$remote_root/remote_probe_runner.py"
  ssh -n "${SSH_COMMON_OPTS[@]}" "$remote" "mkdir -p \"$remote_root\"" || return 1
  scp "${SSH_COMMON_OPTS[@]}" "$SCRIPT_DIR/remote_probe_runner.py" "$remote:$remote_wrapper" </dev/null >/dev/null || return 1
  printf -v "$home_var" '%s' "$remote_home"
  printf -v "$root_var" '%s' "$remote_root"
  printf -v "$wrapper_var" '%s' "$remote_wrapper"
  return 0
}

remote_run_direct() {
  local probe=$1
  local bin=$2
  local log=$3
  local hostos=$4
  local hostarch=$5
  local remote=$6
  local remote_root=$7
  local remote_wrapper=$8
  local name remote_bin rc
  name=$(basename "$bin")
  remote_bin="$remote_root/$name"
  if ! scp "${SSH_COMMON_OPTS[@]}" "$bin" "$remote:$remote_bin" </dev/null >/dev/null; then
    write_row "SCP_FAIL" "$probe" "$hostos" "$hostarch" "remote" "$log"
    return
  fi
  ssh -n "${SSH_COMMON_OPTS[@]}" "$remote" "chmod +x \"$remote_bin\" \"$remote_wrapper\" && /usr/bin/python3 \"$remote_wrapper\" --direct \"$remote_bin\" \"$TIMEOUT_SECS\"" >"$log" 2>&1
  rc=$?
  case "$rc" in
    0) write_row "RUN_OK" "$probe" "$hostos" "$hostarch" "remote" "$log" ;;
    124) write_row "RUN_TIMEOUT" "$probe" "$hostos" "$hostarch" "remote" "$log" ;;
    *) write_row "RUN_FAIL" "$probe" "$hostos" "$hostarch" "remote" "$log" ;;
  esac
}

windows_quote_ps_single() {
  printf "%s" "$1" | sed "s/'/''/g"
}

windows_powershell_encoded() {
  python3 -c 'import base64, sys; print(base64.b64encode(sys.argv[1].encode("utf-16le")).decode())' "$1"
}

windows_remote_setup() {
  local remote=$1
  local root=$2
  [ -n "$remote" ] || return 0
  [ -n "$root" ] || {
    echo "missing --windows-root for --windows-amd64" >&2
    return 1
  }
  local root_quoted
  root_quoted=$(windows_quote_ps_single "$root")
  local ps encoded
  ps="\$root='$root_quoted'; New-Item -ItemType Directory -Force -Path \$root,\$root\\src,\$root\\testdata,\$root\\logs | Out-Null"
  encoded=$(windows_powershell_encoded "$ps") || return 1
  ssh -n "${SSH_COMMON_OPTS[@]}" "$remote" "powershell -NoProfile -EncodedCommand $encoded" >/dev/null || return 1
}

windows_remote_run_direct() {
  local probe=$1
  local bin=$2
  local log=$3
  local remote=$4
  local remote_root=$5
  local name base_name remote_bin remote_bin_scp remote_cmd rc
  name=$(basename "$bin")
  base_name=${name%_windows_amd64.com}
  base_name=${base_name%.com}
  name="${base_name}-${STAMP}.com"
  remote_bin="$remote_root\\$name"
  remote_bin_scp=$(printf "%s" "$remote_bin" | sed 's|\\|/|g; s|^\([A-Za-z]\):|/\1:|')
  if ! scp "${SSH_COMMON_OPTS[@]}" "$bin" "$remote:$remote_bin_scp" </dev/null >/dev/null; then
    write_row "SCP_FAIL" "$probe" "windows" "amd64" "remote" "$log"
    return
  fi
  remote_cmd="cmd /c \"cd /d $remote_root && $name\""
  run_with_timeout "$log" ssh -n "${SSH_COMMON_OPTS[@]}" "$remote" "$remote_cmd"
  rc=$?
  case "$rc" in
    0) write_row "RUN_OK" "$probe" "windows" "amd64" "remote" "$log" ;;
    124) write_row "RUN_TIMEOUT" "$probe" "windows" "amd64" "remote" "$log" ;;
    *) write_row "RUN_FAIL" "$probe" "windows" "amd64" "remote" "$log" ;;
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
      function real_target(goos, goarch, mode) {
        if (mode == "local") {
          return "darwin/" goarch
        }
        if (mode == "remote") {
          return goos "/" goarch
        }
        return goos "/" goarch
      }
      {
        key=real_target($3, $4, $5)
        count[key ":" $1]++
      }
      END {
        for (k in count) printf "- %s %d\n", k, count[k] | "sort"
      }
    ' "$SUMMARY"
  } >"$REPORT"
  cat "$REPORT"
}

DARWIN_AMD64_REMOTE_HOME=""
DARWIN_AMD64_REMOTE_ROOT=""
DARWIN_AMD64_REMOTE_WRAPPER=""
LINUX_AMD64_REMOTE_HOME=""
LINUX_AMD64_REMOTE_ROOT=""
LINUX_AMD64_REMOTE_WRAPPER=""
LINUX_ARM64_REMOTE_HOME=""
LINUX_ARM64_REMOTE_ROOT=""
LINUX_ARM64_REMOTE_WRAPPER=""

remote_setup "$DARWIN_AMD64_REMOTE" DARWIN_AMD64_REMOTE_HOME DARWIN_AMD64_REMOTE_ROOT DARWIN_AMD64_REMOTE_WRAPPER || {
  if [ -n "$DARWIN_AMD64_REMOTE" ]; then
    echo "darwin/amd64 remote setup failed" >&2
    exit 1
  fi
}
remote_setup "$LINUX_AMD64_REMOTE" LINUX_AMD64_REMOTE_HOME LINUX_AMD64_REMOTE_ROOT LINUX_AMD64_REMOTE_WRAPPER || {
  if [ -n "$LINUX_AMD64_REMOTE" ]; then
    echo "linux/amd64 remote setup failed" >&2
    exit 1
  fi
}
remote_setup "$LINUX_ARM64_REMOTE" LINUX_ARM64_REMOTE_HOME LINUX_ARM64_REMOTE_ROOT LINUX_ARM64_REMOTE_WRAPPER || {
  if [ -n "$LINUX_ARM64_REMOTE" ]; then
    echo "linux/arm64 remote setup failed" >&2
    exit 1
  fi
}
windows_remote_setup "$WINDOWS_AMD64_REMOTE" "$WINDOWS_AMD64_ROOT" || {
  if [ -n "$WINDOWS_AMD64_REMOTE" ]; then
    echo "windows/amd64 remote setup failed" >&2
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

  if [ -n "$ONLY_PATTERN" ] && ! printf '%s\n' "$probe" | grep -Eq "$ONLY_PATTERN"; then
    continue
  fi

  base=$(basename "$probe" .go)

  if is_host_only "$probe"; then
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
  if [ "$SKIP_LOCAL_COSMO" -eq 0 ] || [ -n "$WINDOWS_AMD64_REMOTE" ]; then
    build_probe "$probe" cosmo amd64,arm64 "$fat_bin" "$fat_build_log" "" "$helper_arg"
    if [ $? -eq 0 ]; then
      write_row "BUILD_OK" "$probe" "cosmo" "amd64,arm64" "build" "$fat_bin"
      if [ "$BUILD_ONLY" -eq 0 ]; then
        if [ "$SKIP_LOCAL_COSMO" -eq 0 ]; then
          run_local_cosmo "$probe" "$fat_bin" "$LOG_DIR/${base}_cosmo_arm64.run.log"
          if [ -n "$DARWIN_AMD64_REMOTE" ]; then
            remote_run_direct "$probe" "$fat_bin" "$LOG_DIR/${base}_darwin_amd64.run.log" "darwin" "amd64" "$DARWIN_AMD64_REMOTE" "$DARWIN_AMD64_REMOTE_ROOT" "$DARWIN_AMD64_REMOTE_WRAPPER"
          fi
          if [ -n "$LINUX_AMD64_REMOTE" ]; then
            remote_run_direct "$probe" "$fat_bin" "$LOG_DIR/${base}_linux_amd64.run.log" "linux" "amd64" "$LINUX_AMD64_REMOTE" "$LINUX_AMD64_REMOTE_ROOT" "$LINUX_AMD64_REMOTE_WRAPPER"
          fi
          if [ -n "$LINUX_ARM64_REMOTE" ]; then
            remote_run_direct "$probe" "$fat_bin" "$LOG_DIR/${base}_linux_arm64.run.log" "linux" "arm64" "$LINUX_ARM64_REMOTE" "$LINUX_ARM64_REMOTE_ROOT" "$LINUX_ARM64_REMOTE_WRAPPER"
          fi
        fi
        if [ -n "$WINDOWS_AMD64_REMOTE" ]; then
          windows_remote_run_direct "$probe" "$fat_bin" "$LOG_DIR/${base}_windows_amd64.run.log" "$WINDOWS_AMD64_REMOTE" "$WINDOWS_AMD64_ROOT"
        fi
      fi
    else
      write_row "BUILD_FAIL" "$probe" "cosmo" "amd64,arm64" "build" "$fat_build_log"
    fi
  fi
done

print_report
