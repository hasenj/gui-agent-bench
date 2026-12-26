# Contributing a New Framework or Rerun

Pull requests adding new GUI frameworks (e.g., Wails, Dioxus, Slint, Iced, egui, Flutter, Qt, SwiftUI) or rerunning existing frameworks with different coding agents (Claude Code, Codex, Cursor, Antigravity, etc.) are very welcome.

## 1. Fair-Run Rules

1. **Isolated worktree / clean directory:** Run each `(framework, app)` build in a clean checkout with no access to local framework source trees outside normal package caches.
2. **Public docs only:** The agent may only consult public documentation, official repos, and downloaded package caches. For Go stacks, always set `GOWORK=off`.
3. **3-iteration fix cap:** After the initial implementation, allow at most **3 compile/visual/runtime fix iterations**.
4. **Honest headless verification:** Set `headless_self_verified: true` only if the framework itself renders verifiable screenshots headlessly without stealing desktop focus or installing external browser/WebDriver harnesses.

## 2. How to Run a New Framework

1. Create a dispatch prompt from [`prompts/dispatch/TEMPLATE.md`](prompts/dispatch/TEMPLATE.md) (or inspect the 18 verbatim prompts in [`prompts/dispatch/`](prompts/dispatch/) used in the original study).
2. Launch your coding agent on the 3 app specs in [`prompts/`](prompts/):
   - `prompts/csvlens.md` (with `fixtures/sample_50k.csv`)
   - `prompts/splittrip.md`
   - `prompts/regexlab.md`
   - If you use Orca, see [`scripts/dispatch-orca.sh`](scripts/dispatch-orca.sh) for the exact command used in our 18 runs.
3. Record start and finish timestamps for end-to-end wall-clock **Agent Time to Completion** in [`harness_timing.json`](harness_timing.json).
4. Validate metrics and standardized LOC with:
   ```sh
   ./scripts/measure-run.sh <framework> <app>
   # Or run standardized Go/Cargo cold+incremental timing:
   ./scripts/measure-run.sh <framework> <app> --build
   ```
5. Remove compiled binaries (`runs/<framework>/<app>/<app>`, `target/`, `node_modules/`, `dist/`, `out/`), keep source files, lockfiles, tests, `BENCH_RESULT.json`, and any screenshots under `screenshots/<framework>/<app>/`, and run `./scripts/measure.sh` to verify aggregation.
