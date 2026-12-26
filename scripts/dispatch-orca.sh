#!/usr/bin/env bash
set -euo pipefail

# Reference orchestration script showing how the 18 runs were dispatched via Orca CLI.
# Usage:
#   ./scripts/dispatch-orca.sh <app> <framework> [agent]
# Example:
#   ./scripts/dispatch-orca.sh csvlens shirei antigravity
#
# Notes on the original 18 runs:
# - All 18 workers were launched identically with `--agent antigravity` (default
#   session model/effort, no per-framework `--model` or `--effort` overrides).
# - Up to 4 workers ran concurrently in isolated `new-child` git worktrees.
# - Each completed branch was merged cleanly into `main`, and dispatch start/settle
#   timestamps were exported from Orca into `harness_timing.json`.

APP="${1:-}"
FW="${2:-}"
AGENT="${3:-antigravity}"

if [[ -z "$APP" || -z "$FW" ]]; then
  echo "Usage: $0 <csvlens|splittrip|regexlab> <framework> [agent]" >&2
  exit 2
fi

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SPEC="$ROOT/prompts/dispatch/${APP}-${FW}.txt"
if [[ ! -f "$SPEC" ]]; then
  echo "Dispatch prompt not found: $SPEC" >&2
  echo "Create it from prompts/dispatch/TEMPLATE.md first." >&2
  exit 1
fi

ORCA="${ORCA_CLI_COMMAND:-orca}"
"$ORCA" orchestration worker-start \
  --environment local \
  --worktree new-child \
  --repo gui-agent-bench \
  --name "${APP}-${FW}" \
  --agent "$AGENT" \
  --spec-file "$SPEC"
