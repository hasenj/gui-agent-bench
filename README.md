# `gui-agent-bench` — Blind 6-Framework × 3-App Benchmark for AI Coding Agents

> **Disclosure:** This benchmark was commissioned by the author of [Shirei](https://github.com/hasenj/go-shirei) to evaluate how well AI coding agents build real desktop applications across six cross-platform GUI stacks using **public documentation only**. To keep the comparison verifiable and fair, every run executed in an isolated git worktree with **zero access to local framework checkouts** and **no disclosure of Shirei authorship**, and **all 18 complete implementations, unit tests, raw `BENCH_RESULT.json` metrics, dispatch timing logs (`harness_timing.json`), and headless screenshots are committed in this repository** for anyone to inspect, run, or challenge.

## What Was Tested

Three completely novel, non-trivial desktop applications (verified to have no pre-existing implementation in any of the six frameworks' official demos or examples):

1. **[`csvlens`](prompts/csvlens.md)** — High-throughput 50,000-row virtualized CSV inspector ([`fixtures/sample_50k.csv`](fixtures/sample_50k.csv), 4.76 MiB) with numeric-aware sorting, resizable/horizontally scrollable columns, live search, status filter chips, row detail inspector, file open/export, and Light/Dark themes.
2. **[`splittrip`](prompts/splittrip.md)** — Offline group expense splitter ("Kyoto Weekend", JPY) with local JSON persistence, participant management, add/edit/delete modal with equal & custom remainder-checked splits, diverging balance bars, exact minimum-transfer settlement algorithm, clipboard summary copy, and Light/Dark themes.
3. **[`regexlab`](prompts/regexlab.md)** — Live regular expression & replacement scratchpad with `i`/`m`/`s` flag toggles, 5 built-in presets (defaulting to HTTP Access Logs), split-pane editor + live inline full-match & color-coded capture-group highlighting, clickable Matches table, Replace tab with Copy Result, and Light/Dark themes.

### Frameworks Evaluated (18 Runs Total)

| Framework | Stack | Tested Version | Notes |
| --- | --- | --- | --- |
| **[Shirei](https://github.com/hasenj/go-shirei)** | Pure Go (zero CGo on desktop) | `v0.11.0` | Own GPU backends (Metal/D3D11/GLES/WebGL2), built-in headless `RenderToPNG` |
| **[Gio](https://gioui.org)** | Pure Go (zero CGo on desktop) | `v0.10.3` | Immediate-mode Go UI, offscreen `gioui.org/gpu/headless` |
| **[Fyne](https://fyne.io)** | Go + CGo (OpenGL) | `v2.8.5` | Retained widget toolkit, built-in software headless rendering |
| **[GPUI](https://www.gpui.rs)** | Rust (Zed's GPU framework) | `0.2.2`† | †`gpui 0.3.0` failed to compile on stable `rustc 1.99.1` (`E0658` unstable `std::mem::DropGuard`) in all 3 blind runs, requiring fallback to `0.2.2` |
| **[Tauri v2](https://v2.tauri.app)** | Rust backend + TypeScript/HTML/CSS | `v2.13.1` | System WebView (`WKWebView` on macOS) + Rust IPC |
| **[Electron](https://www.electronjs.org)** | Node + TypeScript/HTML/CSS | `45.8.2` | Bundled Chromium + Node runtime, packaged via `@electron/packager` |

### Environment & Isolation Rules

- **Machine:** Apple M2 · macOS 27.3.1 (`darwin/arm64`)
- **Toolchains:** `go1.26.6`, `rustc 1.99.1 (58cf8f9c3 2026-10-13)`, Node `v26.13.0`
- **Agent & Orchestration:** Independent Antigravity coding agent per `(framework, app)` pair launched via Orca CLI ([`scripts/dispatch-orca.sh`](scripts/dispatch-orca.sh), `--agent antigravity` using Orca's default session model/effort with no per-framework `--model` or `--effort` overrides; up to 4 workers running concurrently in isolated `new-child` git worktrees)
- **Complete Prompts:** Both the 3 shared app specifications ([`prompts/`](prompts/)) and all **18 verbatim framework-specific dispatch prompts** ([`prompts/dispatch/`](prompts/dispatch/)) are committed in full
- **Public docs only:** Go runs forced `GOWORK=off` and fetched published modules from `proxy.golang.org`
- **Fix cap:** Maximum 3 compile/visual/runtime fix iterations after initial implementation
- **Headless self-verification:** Recorded `headless_self_verified: true` only when the framework itself could render verifiable screenshots without stealing desktop focus or installing external browser/WebDriver harnesses

---

## Summary Results (3-App Averages across 18 Runs)

Run `./scripts/measure.sh` to regenerate this table directly from all 18 `BENCH_RESULT.json` files and [`harness_timing.json`](harness_timing.json).

| Framework | Compiled | Tests | Headless PNG | Avg Agent Time\* | Avg Cold Build | Avg Incr Build | Avg Binary / `.app` | Shared Disk† | Avg Per-Project Disk‡ | Avg Source LOC |
| --- | :---: | :---: | :---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| **Shirei `v0.11.0`** | **3/3** | **3/3** | **3/3 (L+D)** | **6m 49s** | 20.4 s | 2.6 s | 11.8 MiB | 248.6 MiB | 11.9 MiB | **1,541** |
| **Gio `v0.10.3`** | 3/3 | 3/3 | 3/3 (L+D) | 7m 39s | 19.9 s | 2.5 s | 11.3 MiB | **224.6 MiB** | **11.4 MiB** | 2,329 |
| **Fyne `v2.8.5`** | 3/3 | 3/3 | 3/3 (L+D) | 8m 34s | 49.3 s | 4.7 s | 30.7 MiB | 497.6 MiB | 30.8 MiB | 2,009 |
| **Electron `45.8.2`** | 3/3 | 3/3 | 3/3 *(2 L+D, 1 L)* | 9m 32s | **10.5 s** | **1.9 s** | 252.6 MiB | N/A | 589.9 MiB | 2,987 |
| **Tauri `v2.13.1`** | 3/3 | 3/3 | 0/3 | 13m 07s | 221.6 s | 69.9 s | 8.4 MiB | N/A | 1,105.4 MiB | 3,143 |
| **GPUI `0.2.2`§** | 3/3§ | 3/3 | 0/3 | 18m 19s | 288.1 s | 10.4 s | **6.0 MiB** | N/A | 2,150.5 MiB | 3,431 |

*\* **Avg Agent Time:** End-to-end wall-clock time from initial prompt dispatch through docs lookup, implementation, compilation, tests, self-driven fix/visual-polish iterations, and final report (`harness_timing.json`). Workers ran up to 4 concurrently on the same Apple M2 machine.*
*† **Shared Disk:** Isolated cold `GOMODCACHE` + `GOCACHE` measured on `csvlens` via `./scripts/measure.sh --go-caches` (`Shirei`: 114.5 mod + 134.1 cache; `Gio`: 120.2 mod + 104.4 cache; `Fyne`: 232.0 mod + 265.6 cache). Marked `N/A` for Cargo/npm stacks because their default build artifacts (`target/`) and installed packages (`node_modules/`) live per-project inside the project folder (global `~/.cargo/registry` and `~/.npm` download caches exist separately).*
*‡ **Per-Project Disk:** `du -sk runs/<fw>/<app>` immediately after the release build. GPUI's average combines release-only `target/` on `csvlens` (`1.26 GiB`) and `splittrip` (`1.22 GiB`) with release+debug `target/` on `regexlab` (`3.83 GiB`, after `cargo test`).*
*§ `gpui 0.3.0` failed to compile on stable `rustc 1.99.1` (`E0658` unstable `std::mem::DropGuard`) in all 3 blind runs, forcing fallback to `0.2.2`.*

---

## Per-App Breakdown & Visual Results

### 1. `csvlens` — 50,000-Row Virtualized CSV Viewer

| Framework | Version | Fix Iters | Agent Time | Cold Build | Incr Build | Binary / `.app` | Shared Disk | Per-Project Disk | Source LOC | Headless PNG | Tests |
| --- | --- | :---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: | :---: |
| **Shirei** | `v0.11.0` | 2 | **5m 32s** | **11.1 s** | **1.3 s** | 12.0 MiB | 248.6 MiB | 12.1 MiB | **1,333** | ✅ Light + Dark | ✅ |
| **Gio** | `v0.10.3` | 2 | 7m 29s | 31.3 s | 4.1 s | 11.1 MiB | 224.6 MiB | 11.2 MiB | 1,961 | ✅ Light + Dark | ✅ |
| **Fyne** | `v2.8.5` | 3 | 9m 21s | 66.0 s | 6.7 s | 30.8 MiB | 497.6 MiB | 30.9 MiB | 1,469 | ✅ Light + Dark | ✅ |
| **Electron** | `45.8.2` | 3 | 11m 54s | 20.7 s | 3.2 s | 252.5 MiB | N/A | 597.9 MiB | 2,340 | ⚠️ Light only *(dark repaint quirk)* | ✅ |
| **Tauri v2** | `2.13.1` | 1 | 14m 35s | 256.6 s | 110.7 s | 10.2 MiB | N/A | 1,109.8 MiB | 2,692 | ❌ No macOS headless WKWebView | ✅ |
| **GPUI** | `0.2.2` | 2 | 20m 45s | 349.9 s | 3.8 s | **5.9 MiB** | N/A | 1,286.2 MiB | 2,340 | ❌ No built-in headless PNG | ✅ |

| Shirei `v0.11.0` (Light) | Shirei `v0.11.0` (Dark) |
| :---: | :---: |
| ![Shirei csvlens light](screenshots/shirei/csvlens/light.png) | ![Shirei csvlens dark](screenshots/shirei/csvlens/dark.png) |

| Electron `45.8.2` | Gio `v0.10.3` | Fyne `v2.8.5` |
| :---: | :---: | :---: |
| ![Electron csvlens](screenshots/electron/csvlens/light.png) | ![Gio csvlens](screenshots/gio/csvlens/light.png) | ![Fyne csvlens](screenshots/fyne/csvlens/light.png) |

---

### 2. `splittrip` — Offline Group Expense Splitter

| Framework | Version | Fix Iters | Agent Time | Cold Build | Incr Build | Binary / `.app` | Shared Disk | Per-Project Disk | Source LOC | Headless PNG | Tests |
| --- | --- | :---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: | :---: |
| **Shirei** | `v0.11.0` | 2 | 7m 17s | 22.5 s | 4.4 s | 11.5 MiB | 248.6 MiB | 11.6 MiB | **1,749** | ✅ Light + Dark | ✅ |
| **Gio** | `v0.10.3` | 1 | 7m 20s | 13.2 s | 1.7 s | 11.5 MiB | 224.6 MiB | 11.6 MiB | 2,947 | ✅ Light + Dark | ✅ |
| **Fyne** | `v2.8.5` | 1 | **7m 10s** | 25.3 s | 3.4 s | 30.6 MiB | 497.6 MiB | 30.7 MiB | 2,706 | ✅ Light + Dark | ✅ |
| **Electron** | `45.8.2` | 1 | 9m 02s | **5.7 s** | **1.6 s** | 252.6 MiB | N/A | 585.1 MiB | 3,319 | ✅ Light + Dark | ✅ |
| **Tauri v2** | `2.13.1` | 0 | 15m 07s | 308.1 s | 52.5 s | 11.0 MiB | N/A | 1,169.5 MiB | 3,853 | ❌ No macOS headless WKWebView | ✅ |
| **GPUI** | `0.2.2` | 2 | 21m 16s | 407.6 s | 23.0 s | **4.4 MiB** | N/A | 1,245.9 MiB | 4,634 | ❌ No built-in headless PNG | ✅ |

| Shirei `v0.11.0` (Light) | Shirei `v0.11.0` (Dark) |
| :---: | :---: |
| ![Shirei splittrip light](screenshots/shirei/splittrip/light.png) | ![Shirei splittrip dark](screenshots/shirei/splittrip/dark.png) |

| Electron `45.8.2` | Gio `v0.10.3` | Fyne `v2.8.5` |
| :---: | :---: | :---: |
| ![Electron splittrip](screenshots/electron/splittrip/light.png) | ![Gio splittrip](screenshots/gio/splittrip/light.png) | ![Fyne splittrip](screenshots/fyne/splittrip/light.png) |

---

### 3. `regexlab` — Live Regex & Replacement Scratchpad

| Framework | Version | Fix Iters | Agent Time | Cold Build | Incr Build | Binary / `.app` | Shared Disk | Per-Project Disk | Source LOC | Headless PNG | Tests |
| --- | --- | :---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: | :---: |
| **Shirei** | `v0.11.0` | 3 | **7m 37s** | 27.6 s | 2.1 s | 11.8 MiB | 248.6 MiB | 11.9 MiB | **1,542** | ✅ Light + Dark | ✅ |
| **Electron** | `45.8.2` | 2 | 7m 39s | **5.1 s** | **1.0 s** | 252.6 MiB | N/A | 586.6 MiB | 3,302 | ✅ Light + Dark | ✅ |
| **Gio** | `v0.10.3` | 1 | 8m 07s | 15.2 s | 1.6 s | 11.4 MiB | 224.6 MiB | 11.5 MiB | 2,079 | ✅ Light + Dark | ✅ |
| **Fyne** | `v2.8.5` | 1 | 9m 10s | 56.7 s | 4.1 s | 30.7 MiB | 497.6 MiB | 30.8 MiB | 1,851 | ✅ Light + Dark | ✅ |
| **Tauri v2** | `2.13.1` | 1 | 9m 38s | 100.1 s | 46.5 s | **3.8 MiB** | N/A | 1,037.0 MiB | 2,883 | ❌ No macOS headless WKWebView | ✅ |
| **GPUI** | `0.2.2` | 2 | 12m 55s | 106.8 s | 4.5 s | 7.7 MiB | N/A | 3,919.5 MiB | 3,318 | ❌ No built-in headless PNG | ✅ |

| Shirei `v0.11.0` (Light) | Shirei `v0.11.0` (Dark) |
| :---: | :---: |
| ![Shirei regexlab light](screenshots/shirei/regexlab/light.png) | ![Shirei regexlab dark](screenshots/shirei/regexlab/dark.png) |

| Electron `45.8.2` | Gio `v0.10.3` | Fyne `v2.8.5` |
| :---: | :---: | :---: |
| ![Electron regexlab](screenshots/electron/regexlab/light.png) | ![Gio regexlab](screenshots/gio/regexlab/light.png) | ![Fyne regexlab](screenshots/fyne/regexlab/light.png) |

---

## Key Findings for AI Coding Agents

1. **End-to-end agent time tracks LOC + compile speed + self-verification together.**
   - Shirei averaged **6m 49s** from prompt to verified delivery — **12% faster than Gio (7m 39s)**, **26% faster than Fyne (8m 34s)**, **40% faster than Electron (9m 32s)**, **1.9× faster than Tauri v2 (13m 07s)**, and **2.7× faster than GPUI (18m 19s)**.
   - Even though Electron compiled faster than Go, writing ~2× the code (TypeScript + IPC + preload + ~1,000 lines of CSS + packaging scripts) still took the agent ~2.7 minutes longer per app on average.
2. **Closed-loop visual self-verification is a superpower for agents.**
   - Every Go framework (`shirei`, `gio`, `fyne`) let the agent render Light & Dark PNGs headlessly inside `go test`, visually inspect them, catch real clipping/alignment issues, and fix them autonomously without popping open windows or stealing focus.
   - Neither **GPUI `0.2.2`** (`TestWindow::draw` is a no-op) nor **Tauri v2** (no built-in macOS `WKWebView` screenshot API) could self-verify visually without external harnesses.
3. **Widget completeness directly controls LOC & token burn.**
   - Shirei averaged **1,541 LOC** across the three apps — **34% less code than Gio (2,329)**, **48% less than Electron (2,987)**, **51% less than Tauri (3,143)**, and **55% less than GPUI (3,431)**.
   - Stock `TableExt`, `SplitPaneExt`, `RichText`, `TextEditor`, `SegmentedControl`, `SelectExt`, `Badge`, `Modal`, `Toast`, `DrawCanvas`, Lucide icons, and built-in Warm/WarmDark themes meant the agent didn't have to hand-roll custom text inputs (~310–900 LOC in GPUI) or ~1,000+ lines of CSS per app.

## Where Shirei Lost & Honest Tradeoffs

- **Fastest rebuilds:** **Electron** (`10.5s` cold, `1.9s` incremental) and **Gio** (`19.9s` cold, `2.5s` incremental) slightly edged out Shirei (`20.4s` cold, `2.6s` incremental) on 3-app average build times.
- **Smallest shared Go cache:** **Gio**'s isolated `GOMODCACHE` + `GOCACHE` was `24 MiB` smaller than Shirei's (`224.6 MiB` vs `248.6 MiB`).
- **Smallest native binaries:** **GPUI** (`6.0 MiB` avg) and **Tauri v2** (`8.4 MiB` avg) produced smaller final binaries than Shirei (`11.8 MiB` avg) — though Tauri relies on the OS WebView and GPUI paid `1.2–3.8 GiB` in `target/` build artifacts.
- **Single-app agent time on `splittrip`:** **Fyne** finished 7 seconds faster than Shirei (`7m 10s` vs `7m 17s`).
- **Native OS save-file dialog:** The blind `csvlens` Shirei agent noted that Shirei didn't expose a native OS save-file sheet out of the box (it used Shirei's `Modal` + `DirectoryBrowse` instead), and `TableExt` required passing `OrderRows` to avoid re-sorting 50k rows per frame.
- **When NOT to pick Shirei:**
  - If you already have an HTML/CSS/React/JS web app and want to wrap it natively without a new codebase → pick **Tauri** or **Electron**.
  - If Web must be a first-class production target → pick a web stack (Shirei's WASM backend is secondary, ~10 MB initial download).
  - If your team is already committed to Rust → consider **GPUI** (once `0.3+` stabilizes on stable `rustc`) or **Tauri**.

---

## Community Submissions

Community-contributed runs on additional frameworks or agents live here rather than in the Apple M2 baseline table above, because different hardware, compiler versions, and agent dispatchers make wall-clock timings non-comparable across machines.

Every community submission includes explicit contributor attribution (`@github`), an affiliation/disclaimer (mirroring the Shirei disclosure at the top of this README), and the exact hardware/toolchain used. See [`CONTRIBUTING.md`](CONTRIBUTING.md) for the `runs/<framework>/SUBMISSION.json` format.

### MyGo native UI `v1.0.0-beta.16`

- **Contributor:** [`@veverkap`](https://github.com/veverkap)
- **Affiliation:** User of MyGo, not a maintainer.
- **Stack:** [MyGo](https://mygo.run/) with its native Go UI, no WebView or JavaScript frontend
- **Hardware and toolchain:** Apple M5 Max · macOS 27.3.1 · Go 1.27.4
- **Go version:** **Requires Go >= 1.27.3**, the minimum MyGo `v1.0.0-beta.16` needs, which is newer than the baseline's Go 1.26.6. The `csvlens` and `splittrip` `go.mod` files declared `go 1.27.4` when the runs were measured and now declare `go 1.27.3`.
- **Agent:** Antigravity with default settings, three concurrent runs in isolated T3 worktrees. Agent time runs from T3 request to completion.
- **Data:** [`SUBMISSION.json`](runs/mygo/SUBMISSION.json), [source and results](runs/mygo/), and dispatch prompts for [`csvlens`](prompts/dispatch/csvlens-mygo.txt), [`splittrip`](prompts/dispatch/splittrip-mygo.txt), [`regexlab`](prompts/dispatch/regexlab-mygo.txt)

| App | Fix Iters | Agent Time | Cold Build | Incr Build | Binary | Shared Disk | Per-Project Disk | Source LOC | Headless PNG | Tests |
| --- | :---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: | :---: |
| `csvlens` | 3 | 6m 53s | 5.9 s | 0.7 s | 16.0 MiB | 377.3 MiB | 16.1 MiB | 1,346 | ✅ Light + Dark | ✅ |
| `splittrip` | 3 | 8m 47s | 5.5 s | 0.7 s | 15.7 MiB | 377.3 MiB | 15.8 MiB | 2,488 | ✅ Light + Dark | ✅ |
| `regexlab` | 2 | 7m 28s | 5.2 s | 0.6 s | 15.7 MiB | 377.3 MiB | 15.7 MiB | 1,559 | ✅ Light + Dark | ✅ |
| **Average** | 2.7 | **7m 43s** | **5.5 s** | **0.6 s** | **15.8 MiB** | **377.3 MiB** | **15.9 MiB** | **1,798** | **3/3** | **3/3** |

Shared disk is the isolated `csvlens` module cache (142.1 MiB) plus build cache (235.2 MiB).

| App | Light | Dark |
| --- | :---: | :---: |
| `csvlens` | ![MyGo csvlens light](screenshots/mygo/csvlens/light.png) | ![MyGo csvlens dark](screenshots/mygo/csvlens/dark.png) |
| `splittrip` | ![MyGo splittrip light](screenshots/mygo/splittrip/light.png) | ![MyGo splittrip dark](screenshots/mygo/splittrip/dark.png) |
| `regexlab` | ![MyGo regexlab light](screenshots/mygo/regexlab/light.png) | ![MyGo regexlab dark](screenshots/mygo/regexlab/dark.png) |

### Wails FluidUI `v3.2.0`

- **Contributor:** [`@veverkap`](https://github.com/veverkap)
- **Affiliation:** Independent. The contributor has no affiliation with Wails.
- **Stack:** [Wails FluidUI](https://v3.wails.io/experimental/fluidui/), native Go UI with no WebView or JavaScript frontend
- **Hardware and toolchain:** Apple M5 Max · macOS 27.3.1 · Go 1.27.4
- **Go version:** The `go.mod` files declare `go 1.26.0`, the minimum Wails `v3.2.0` needs. They declared `go 1.27.4` when the runs were measured.
- **Agent:** Antigravity with default settings, three concurrent runs in isolated T3 worktrees. Agent time runs from T3 request to completion.
- **Data:** [`SUBMISSION.json`](runs/wails-fluidui/SUBMISSION.json), [source and results](runs/wails-fluidui/), and dispatch prompts for [`csvlens`](prompts/dispatch/csvlens-wails-fluidui.txt), [`splittrip`](prompts/dispatch/splittrip-wails-fluidui.txt), [`regexlab`](prompts/dispatch/regexlab-wails-fluidui.txt)

| App | Fix Iters | Agent Time | Cold Build | Incr Build | Binary | Shared Disk | Per-Project Disk | Source LOC | Headless PNG | Tests |
| --- | :---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: | :---: |
| `csvlens` | 3 | 9m 44s | 16.4 s | 3.1 s | 47.3 MiB | 642.2 MiB | 47.4 MiB | 1,929 | ✅ Light + Dark | ✅ |
| `splittrip` | 2 | 9m 32s | 14.7 s | 2.6 s | 49.6 MiB | 642.2 MiB | 49.7 MiB | 2,147 | ✅ Light + Dark | ✅ |
| `regexlab` | 2 | 9m 24s | 14.8 s | 2.2 s | 48.3 MiB | 642.2 MiB | 48.4 MiB | 1,638 | ✅ Light + Dark | ✅ |
| **Average** | 2.3 | **9m 33s** | **15.3 s** | **2.6 s** | **48.4 MiB** | **642.2 MiB** | **48.5 MiB** | **1,905** | **3/3** | **3/3** |

Shared disk is the isolated `csvlens` module cache (289.7 MiB) plus build cache (352.5 MiB).

| App | Light | Dark |
| --- | :---: | :---: |
| `csvlens` | ![Wails FluidUI csvlens light](screenshots/wails-fluidui/csvlens/light.png) | ![Wails FluidUI csvlens dark](screenshots/wails-fluidui/csvlens/dark.png) |
| `splittrip` | ![Wails FluidUI splittrip light](screenshots/wails-fluidui/splittrip/light.png) | ![Wails FluidUI splittrip dark](screenshots/wails-fluidui/splittrip/dark.png) |
| `regexlab` | ![Wails FluidUI regexlab light](screenshots/wails-fluidui/regexlab/light.png) | ![Wails FluidUI regexlab dark](screenshots/wails-fluidui/regexlab/dark.png) |

---

## Reproducing & Extending the Benchmark

- **All 18 verbatim baseline dispatch prompts:** [`prompts/dispatch/`](prompts/dispatch/) (plus [`prompts/dispatch/TEMPLATE.md`](prompts/dispatch/TEMPLATE.md) for adding new frameworks)
- **Orchestration & contribution guide:** [`scripts/dispatch-orca.sh`](scripts/dispatch-orca.sh) and [`CONTRIBUTING.md`](CONTRIBUTING.md)
- **Standardized measurement scripts:** [`scripts/measure.sh`](scripts/measure.sh) (baseline + auto-discovered community submissions + isolated Go caches) and [`scripts/measure-run.sh`](scripts/measure-run.sh) (standardized per-run LOC, schema check, and Go/Cargo cold+incremental build timing)

```sh
# Print aggregated summary across all BENCH_RESULT.json files (baseline + community submissions)
./scripts/measure.sh

# Also measure isolated cold GOMODCACHE + GOCACHE sizes for all Go frameworks
./scripts/measure.sh --go-caches

# Validate a run's BENCH_RESULT.json and standardized non-empty source LOC (add --build for Go/Cargo build timings)
./scripts/measure-run.sh shirei csvlens

# Run any individual Go app (always with GOWORK=off)
cd runs/shirei/splittrip && GOWORK=off go test -v ./... && GOWORK=off go run .
```

Every run directory (`runs/<framework>/<app>/`) contains its full source code, dependency lockfile (`go.sum`, `Cargo.lock`, or `package-lock.json`), unit tests, and exact `BENCH_RESULT.json` with detailed agent notes.
