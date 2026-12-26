#!/usr/bin/env bash
set -euo pipefail

# Standardized measurement harness for an individual runs/<framework>/<app> implementation.
# Measures non-empty source LOC (excluding lockfiles/build outputs), validates BENCH_RESULT.json,
# and optionally times a clean cold build + 1-line-comment incremental rebuild + binary & disk size.
#
# Usage:
#   ./scripts/measure-run.sh <framework> <app> [--build]
#
# Examples:
#   ./scripts/measure-run.sh shirei csvlens          # LOC + BENCH_RESULT.json validation
#   ./scripts/measure-run.sh shirei csvlens --build  # Full cold/incr build + binary + disk timing

FW="${1:-}"
APP="${2:-}"
DO_BUILD="${3:-}"

if [[ -z "$FW" || -z "$APP" ]]; then
  echo "Usage: $0 <framework> <app> [--build]" >&2
  exit 2
fi

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DIR="$ROOT/runs/$FW/$APP"
if [[ ! -d "$DIR" ]]; then
  echo "Directory not found: $DIR" >&2
  exit 1
fi

python3 - "$DIR" "$FW" "$APP" <<'PY'
import json, os, sys

run_dir, fw, app = sys.argv[1], sys.argv[2], sys.argv[3]
skip_dirs = {"node_modules", "target", "dist", "out", "build", ".git", "icons"}
src_exts = {".go", ".rs", ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs", ".css", ".html", ".svelte", ".vue", ".dart", ".swift", ".py"}

loc = 0
files = 0
for root, dirs, names in os.walk(run_dir):
    dirs[:] = [d for d in dirs if d not in skip_dirs]
    for name in sorted(names):
        ext = os.path.splitext(name)[1].lower()
        if ext not in src_exts:
            continue
        p = os.path.join(root, name)
        files += 1
        with open(p, "r", errors="replace") as f:
            loc += sum(1 for line in f if line.strip())

print(f"Run: {fw}/{app}")
print(f"Standardized non-empty source LOC: {loc} (across {files} source files)")

bench_path = os.path.join(run_dir, "BENCH_RESULT.json")
if os.path.exists(bench_path):
    data = json.load(open(bench_path))
    required = [
        "framework", "version", "app", "compiled", "iterations",
        "cold_build_sec", "incremental_build_sec", "binary_size_bytes",
        "project_disk_bytes", "loc", "headless_self_verified",
        "tests_passed", "screenshots", "notes"
    ]
    missing = [k for k in required if k not in data]
    if missing:
        print("BENCH_RESULT.json MISSING KEYS:", missing)
        sys.exit(1)
    print(f"BENCH_RESULT.json valid (reported loc={data['loc']}, cold={data['cold_build_sec']}s, incr={data['incremental_build_sec']}s)")
else:
    print("Note: BENCH_RESULT.json does not exist yet.")
PY

if [[ "$DO_BUILD" != "--build" ]]; then
  exit 0
fi

# Standardized build timing for Go and Cargo projects
if [[ -f "$DIR/go.mod" ]]; then
  tmp="$(mktemp -d -t "bench-go-${FW}-${APP}")"
  trap 'chmod -R u+w "$tmp" 2>/dev/null || true; rm -rf "$tmp"' EXIT
  outbin="$DIR/$APP"
  rm -f "$outbin"

  echo "Running standardized Go cold build (fresh GOCACHE)..."
  t0="$(python3 -c 'import time; print(time.perf_counter())')"
  (cd "$DIR" && GOWORK=off GOCACHE="$tmp/cache" go build -o "$outbin" .)
  t1="$(python3 -c 'import time; print(time.perf_counter())')"

  bin_bytes="$(stat -f%z "$outbin" 2>/dev/null || stat -c%s "$outbin")"
  disk_bytes="$(( $(du -sk "$DIR" | awk '{print $1}') * 1024 ))"

  # Incremental build: touch a temporary comment in main.go and restore cleanly
  cp "$DIR/main.go" "$tmp/main.go.bak"
  printf '\n// bench-incr-touch\n' >> "$DIR/main.go"
  t2="$(python3 -c 'import time; print(time.perf_counter())')"
  (cd "$DIR" && GOWORK=off GOCACHE="$tmp/cache" go build -o "$outbin" .)
  t3="$(python3 -c 'import time; print(time.perf_counter())')"
  mv "$tmp/main.go.bak" "$DIR/main.go"
  rm -f "$outbin"

  python3 - "$t0" "$t1" "$t2" "$t3" "$bin_bytes" "$disk_bytes" <<'PY'
import sys
t0, t1, t2, t3, bb, db = map(float, sys.argv[1:])
print(f"cold_build_sec:        {t1 - t0:.3f}")
print(f"incremental_build_sec: {t3 - t2:.3f}")
print(f"binary_size_bytes:     {int(bb)} ({bb/1048576:.2f} MiB)")
print(f"project_disk_bytes:    {int(db)} ({db/1048576:.2f} MiB)")
PY

elif [[ -f "$DIR/Cargo.toml" ]]; then
  echo "Running standardized Cargo release build (fresh target/)..."
  rm -rf "$DIR/target"
  t0="$(python3 -c 'import time; print(time.perf_counter())')"
  (cd "$DIR" && cargo build --release)
  t1="$(python3 -c 'import time; print(time.perf_counter())')"
  disk_bytes="$(( $(du -sk "$DIR" | awk '{print $1}') * 1024 ))"

  main_rs="$DIR/src/main.rs"
  tmp="$(mktemp -d -t "bench-rs-${FW}-${APP}")"
  trap 'rm -rf "$tmp"' EXIT
  cp "$main_rs" "$tmp/main.rs.bak"
  printf '\n// bench-incr-touch\n' >> "$main_rs"
  t2="$(python3 -c 'import time; print(time.perf_counter())')"
  (cd "$DIR" && cargo build --release)
  t3="$(python3 -c 'import time; print(time.perf_counter())')"
  mv "$tmp/main.rs.bak" "$main_rs"

  python3 - "$t0" "$t1" "$t2" "$t3" "$disk_bytes" <<'PY'
import sys
t0, t1, t2, t3, db = map(float, sys.argv[1:])
print(f"cold_build_sec:        {t1 - t0:.3f}")
print(f"incremental_build_sec: {t3 - t2:.3f}")
print(f"project_disk_bytes:    {int(db)} ({db/1048576:.2f} MiB)")
PY
else
  echo "For Node/Tauri/other toolchains, run the stack's native release build command, time cold & 1-line incremental rebuilds, measure du -sk immediately after build, and validate with './scripts/measure-run.sh $FW $APP'."
fi
