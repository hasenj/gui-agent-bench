#!/usr/bin/env bash
set -euo pipefail

# Reproducible benchmark aggregation + isolated Go cache footprint script
# Run from the repository root: ./scripts/measure.sh [--go-caches]

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

python3 - <<'PY'
import json, glob, statistics

rows = [json.load(open(p)) for p in sorted(glob.glob("runs/*/*/BENCH_RESULT.json"))]
timing = json.load(open("harness_timing.json"))
fws = ["shirei", "gio", "fyne", "gpui", "tauri", "electron"]

def fmt_dur(sec):
    m = int(sec // 60)
    s = int(round(sec % 60))
    if s == 60:
        m += 1
        s = 0
    return f"{m}m {s:02d}s"

print(f"Loaded {len(rows)} benchmark result files.\n")
print("| Framework | Compiled | Tests | Headless PNG | Avg Agent Time | Avg Cold (s) | Avg Incr (s) | Avg Binary (MiB) | Shared Disk | Avg Per-Project Disk (MiB) | Avg LOC |")
print("| --- | :---: | :---: | :---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |")
for fw in fws:
    rs = [r for r in rows if r["framework"] == fw]
    comp = sum(1 for r in rs if r.get("compiled"))
    tests = sum(1 for r in rs if r.get("tests_passed"))
    hl = sum(1 for r in rs if r.get("headless_self_verified"))
    agent_sec = statistics.mean(float(timing["runs"][f"{fw}/{r['app']}"]["agent_completion_sec"]) for r in rs)
    cold = statistics.mean(float(r["cold_build_sec"]) for r in rs)
    incr = statistics.mean(float(r["incremental_build_sec"]) for r in rs)
    bin_mib = statistics.mean(float(r["binary_size_bytes"]) / 1048576.0 for r in rs)
    disk_mib = statistics.mean(float(r["project_disk_bytes"]) / 1048576.0 for r in rs)
    loc = statistics.mean(int(r["loc"]) for r in rs)
    sd = timing["shared_disk_mib"][fw]["total_mib"]
    sd_str = f"{sd:.1f} MiB" if sd is not None else "N/A"
    print(f"| {fw} | {comp}/{len(rs)} | {tests}/{len(rs)} | {hl}/{len(rs)} | {fmt_dur(agent_sec)} | {cold:.1f} | {incr:.1f} | {bin_mib:.1f} | {sd_str} | {disk_mib:.1f} | {loc:.0f} |")
PY

if [[ "${1:-}" == "--go-caches" ]]; then
  echo ""
  echo "Measuring isolated cold GOMODCACHE + GOCACHE on runs/<fw>/csvlens..."
  for fw in shirei gio fyne; do
    tmp="$(mktemp -d -t "go-cache-${fw}")"
    trap 'chmod -R u+w "$tmp" 2>/dev/null || true; rm -rf "$tmp"' RETURN
    (
      cd "$ROOT/runs/$fw/csvlens"
      GOWORK=off GOMODCACHE="$tmp/mod" GOCACHE="$tmp/cache" go build -o "$tmp/appbin" .
    )
    mod_k="$(du -sk "$tmp/mod" | awk '{print $1}')"
    cache_k="$(du -sk "$tmp/cache" | awk '{print $1}')"
    total_k="$((mod_k + cache_k))"
    awk -v fw="$fw" -v m="$mod_k" -v c="$cache_k" -v t="$total_k" \
      'BEGIN { printf "%-8s GOMODCACHE=%.1f MiB  GOCACHE=%.1f MiB  TOTAL=%.1f MiB\n", fw, m/1024, c/1024, t/1024 }'
    chmod -R u+w "$tmp" 2>/dev/null || true
    rm -rf "$tmp"
  done
fi
