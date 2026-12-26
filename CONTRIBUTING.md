# Contributing a Community Submission

Community submissions adding new GUI frameworks (e.g., Wails, MyGo, Dioxus, Slint, Iced, egui, Flutter, Qt, SwiftUI) or reruns with other coding agents are welcome.

Because external runs happen on different hardware, OS/compiler versions, and agent dispatchers, **all community submissions are reported in a dedicated `Community Submissions` section** rather than mixed into the original Apple M2 baseline table.

## 1. Fair-Run Rules

1. **Isolated worktree / clean directory:** Run each `(framework, app)` build in a clean checkout with no access to local framework source trees outside normal package caches.
2. **Public docs only:** The agent may only consult public documentation, official repos, and downloaded package caches. For Go stacks, always set `GOWORK=off`.
3. **3-iteration fix cap:** After the initial implementation, allow at most **3 compile/visual/runtime fix iterations**.
4. **Honest headless verification:** Set `headless_self_verified: true` only if the framework itself renders verifiable screenshots headlessly without stealing desktop focus or installing external browser/WebDriver harnesses.
5. **Attribution & affiliation disclosure:** Just like the top-of-README disclosure for Shirei, every community submission must explicitly include:
   - Your **GitHub handle** (`@username`), and
   - An **affiliation / disclaimer** (e.g., `independent`, `user of <framework>`, or `maintainer/contributor of <framework>`).

## 2. Keeping PRs Conflict-Free

Do **not** edit `harness_timing.json` or `scripts/measure.sh` (those belong to the M2 baseline and auto-discover community submissions automatically).

Instead, commit your metadata in **`runs/<framework>/SUBMISSION.json`**:

```json
{
  "framework": "<framework-slug>",
  "display_name": "<Framework Display Name & Version>",
  "contributor": "@your-github-handle",
  "affiliation": "independent (or: maintainer/contributor of <framework>)",
  "environment": "Apple M5 Max · macOS 27.3.1 · Go 1.27.4",
  "agent": "Antigravity (default settings, 3 concurrent worktrees)",
  "shared_disk_mib": {
    "gomodcache_mib": 120.0,
    "gocache_mib": 100.0,
    "total_mib": 220.0,
    "label": "220.0 MiB (Go mod+build cache)"
  },
  "runs": {
    "csvlens": { "started_at_ms": 0, "settled_at_ms": 0, "agent_completion_sec": 420.0 },
    "splittrip": { "started_at_ms": 0, "settled_at_ms": 0, "agent_completion_sec": 450.0 },
    "regexlab": { "started_at_ms": 0, "settled_at_ms": 0, "agent_completion_sec": 460.0 }
  }
}
```

*(For non-Go stacks without a shared module/build cache, set `"shared_disk_mib": { "total_mib": null, "label": "N/A" }`.)*

## 3. Checklist Before Opening a PR

1. Commit your dispatch prompts under `prompts/dispatch/<app>-<framework>.txt` (starting from [`prompts/dispatch/TEMPLATE.md`](prompts/dispatch/TEMPLATE.md)).
2. Commit source code, lockfiles, tests, and `BENCH_RESULT.json` under `runs/<framework>/{csvlens,splittrip,regexlab}/`, plus `runs/<framework>/SUBMISSION.json` and any headless screenshots under `screenshots/<framework>/<app>/{light,dark}.png`.
   - For Go stacks, keep the `go` directive in `go.mod` at the minimum version the framework actually needs so reviewers can run `go test` cleanly.
3. Validate each app with:
   ```sh
   ./scripts/measure-run.sh <framework> <app>
   ```
   and run `./scripts/measure.sh` to confirm your framework appears cleanly in the **Community Submissions** output table.
4. Add a concise entry (summary row + subsection with attribution, affiliation disclaimer, hardware/toolchain note, and screenshots) under **`## Community Submissions`** in `README.md` — leave the original M2 baseline tables untouched.
5. Remove compiled binaries and untracked build artifacts (`target/`, `node_modules/`, `dist/`, `out/`).
