# `gui-agent-bench` — Blind 6-Framework × 3-App Benchmark for AI Coding Agents

> **Disclosure:** This benchmark was commissioned by the author of [Shirei](https://github.com/hasenj/go-shirei) to evaluate how well AI coding agents build real desktop applications across six cross-platform GUI stacks using **public documentation only**. To keep the comparison verifiable and fair, every run executed in an isolated git worktree with **zero access to local framework checkouts** and **no disclosure of Shirei authorship**, and **all 18 complete implementations, unit tests, raw `BENCH_RESULT.json` metrics, and headless screenshots are committed in this repository** for anyone to inspect, run, or challenge.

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
- **Agent:** Independent Antigravity coding agent per `(framework, app)` pair in a fresh git worktree
- **Public docs only:** Go runs forced `GOWORK=off` and fetched published modules from `proxy.golang.org`
- **Fix cap:** Maximum 3 compile/visual/runtime fix iterations after initial implementation
- **Headless self-verification:** Recorded `headless_self_verified: true` only when the framework itself could render verifiable screenshots without stealing desktop focus or installing external browser/WebDriver harnesses

---

## Summary Results (3-App Averages across 18 Runs)

Run `./scripts/measure.sh` to regenerate this table directly from all 18 `BENCH_RESULT.json` files.

| Framework | Compiled | Tests Pass | Headless PNG | Avg Cold Build | Avg Incr Build | Avg Binary / `.app` | Avg Source LOC |
| --- | :---: | :---: | :---: | ---: | ---: | ---: | ---: |
| **Shirei `v0.11.0`** | **3/3** | **3/3** | **3/3 (L+D)** | 20.4 s | 2.6 s | 11.8 MiB | **1,541** |
| **Gio `v0.10.3`** | 3/3 | 3/3 | 3/3 (L+D) | 19.9 s | 2.5 s | 11.3 MiB | 2,329 |
| **Fyne `v2.8.5`** | 3/3 | 3/3 | 3/3 (L+D) | 49.3 s | 4.7 s | 30.7 MiB | 2,009 |
| **Electron `45.8.2`** | 3/3 | 3/3 | 3/3 *(2 L+D, 1 L)* | **10.5 s** | **1.9 s** | 252.6 MiB | 2,987 |
| **Tauri `v2.13.1`** | 3/3 | 3/3 | 0/3 | 221.6 s | 69.9 s | 8.4 MiB | 3,143 |
| **GPUI `0.2.2`†** | 3/3† | 3/3 | 0/3 | 288.1 s | 10.4 s | **6.0 MiB** | 3,431 |

---

## Honest Two-Part Disk Footprint Breakdown

A naive `du -sk` of a project folder mixes two very different behaviors: Go stores downloaded modules (`GOMODCACHE`) and compiled objects (`GOCACHE`) in **global shared caches**, whereas Cargo (`target/`) and npm (`node_modules/`) materialize build artifacts and dependencies **inside each project directory** by default.

To make the disk comparison apples-to-apples, we measured **both**:
1. **Isolated cold dependency + build cache footprint** (run `./scripts/measure.sh --go-caches` to verify the Go numbers on fresh temp `GOMODCACHE` + `GOCACHE`), and
2. **Per-project incremental disk footprint** (what each additional personal app adds to disk on the same machine under default toolchain settings).

| Framework | Isolated Cold Deps + Build Artifacts | Shared Across Projects by Default? | Per-Project Disk After Build (Avg of 3 Apps) |
| --- | --- | :---: | ---: |
| **Gio `v0.10.3`** | **224.6 MiB** (`120.2` mod + `104.4` cache) | Yes (`GOMODCACHE`/`GOCACHE`) | **11.4 MiB** |
| **Shirei `v0.11.0`** | **248.6 MiB** (`114.5` mod + `134.1` cache) | Yes (`GOMODCACHE`/`GOCACHE`) | **11.9 MiB** |
| **Fyne `v2.8.5`** | **497.6 MiB** (`232.0` mod + `265.6` cache) | Yes (`GOMODCACHE`/`GOCACHE`) | **30.8 MiB** |
| **Electron `45.8.2`** | **~590 MiB** (`node_modules/` + `.app`) + npm cache | No *(unless using pnpm)* | **589.9 MiB** |
| **Tauri `v2.13.1`** | **~1.11 GiB** (`node_modules/` + `src-tauri/target/`) + Cargo/npm cache | No *(unless `CARGO_TARGET_DIR`)* | **1,105.4 MiB** |
| **GPUI `0.2.2`** | **~1.26 GiB** (`target/release`; **~3.7–3.8 GiB** with debug tests) + Cargo cache | No *(unless `CARGO_TARGET_DIR`)* | **2,150.5 MiB**\* |

*\*GPUI per-project average combines release-only `target/` on `csvlens` (`1.26 GiB`) and `splittrip` (`1.22 GiB`) with release+debug `target/` on `regexlab` (`3.83 GiB`, after `cargo test`).*

---

## Per-App Breakdown & Visual Results

### 1. `csvlens` — 50,000-Row Virtualized CSV Viewer

| Framework | Version | Fix Iters | Cold Build | Incr Build | Binary / `.app` | Per-Project Disk | Source LOC | Headless PNG | Tests |
| --- | --- | :---: | ---: | ---: | ---: | ---: | ---: | :---: | :---: |
| **Shirei** | `v0.11.0` | 2 | **11.1 s** | **1.3 s** | 12.0 MiB | 12.1 MiB | **1,333** | ✅ Light + Dark | ✅ |
| **Gio** | `v0.10.3` | 2 | 31.3 s | 4.1 s | 11.1 MiB | 11.2 MiB | 1,961 | ✅ Light + Dark | ✅ |
| **Fyne** | `v2.8.5` | 3 | 66.0 s | 6.7 s | 30.8 MiB | 30.9 MiB | 1,469 | ✅ Light + Dark | ✅ |
| **GPUI** | `0.2.2` | 2 | 349.9 s | 3.8 s | **5.9 MiB** | 1,286.2 MiB | 2,340 | ❌ No built-in headless PNG | ✅ |
| **Tauri v2** | `2.13.1` | 1 | 256.6 s | 110.7 s | 10.2 MiB | 1,109.8 MiB | 2,692 | ❌ No macOS headless WKWebView | ✅ |
| **Electron** | `45.8.2` | 3 | 20.7 s | 3.2 s | 252.5 MiB | 597.9 MiB | 2,340 | ⚠️ Light only *(dark repaint quirk)* | ✅ |

| Shirei `v0.11.0` (Light) | Shirei `v0.11.0` (Dark) |
| :---: | :---: |
| ![Shirei csvlens light](screenshots/shirei/csvlens/light.png) | ![Shirei csvlens dark](screenshots/shirei/csvlens/dark.png) |

| Electron `45.8.2` | Gio `v0.10.3` | Fyne `v2.8.5` |
| :---: | :---: | :---: |
| ![Electron csvlens](screenshots/electron/csvlens/light.png) | ![Gio csvlens](screenshots/gio/csvlens/light.png) | ![Fyne csvlens](screenshots/fyne/csvlens/light.png) |

---

### 2. `splittrip` — Offline Group Expense Splitter

| Framework | Version | Fix Iters | Cold Build | Incr Build | Binary / `.app` | Per-Project Disk | Source LOC | Headless PNG | Tests |
| --- | --- | :---: | ---: | ---: | ---: | ---: | ---: | :---: | :---: |
| **Shirei** | `v0.11.0` | 2 | 22.5 s | 4.4 s | 11.5 MiB | 11.6 MiB | **1,749** | ✅ Light + Dark | ✅ |
| **Gio** | `v0.10.3` | 1 | 13.2 s | 1.7 s | 11.5 MiB | 11.6 MiB | 2,947 | ✅ Light + Dark | ✅ |
| **Fyne** | `v2.8.5` | 1 | 25.3 s | 3.4 s | 30.6 MiB | 30.7 MiB | 2,706 | ✅ Light + Dark | ✅ |
| **GPUI** | `0.2.2` | 2 | 407.6 s | 23.0 s | **4.4 MiB** | 1,245.9 MiB | 4,634 | ❌ No built-in headless PNG | ✅ |
| **Tauri v2** | `2.13.1` | 0 | 308.1 s | 52.5 s | 11.0 MiB | 1,169.5 MiB | 3,853 | ❌ No macOS headless WKWebView | ✅ |
| **Electron** | `45.8.2` | 1 | **5.7 s** | **1.6 s** | 252.6 MiB | 585.1 MiB | 3,319 | ✅ Light + Dark | ✅ |

| Shirei `v0.11.0` (Light) | Shirei `v0.11.0` (Dark) |
| :---: | :---: |
| ![Shirei splittrip light](screenshots/shirei/splittrip/light.png) | ![Shirei splittrip dark](screenshots/shirei/splittrip/dark.png) |

| Electron `45.8.2` | Gio `v0.10.3` | Fyne `v2.8.5` |
| :---: | :---: | :---: |
| ![Electron splittrip](screenshots/electron/splittrip/light.png) | ![Gio splittrip](screenshots/gio/splittrip/light.png) | ![Fyne splittrip](screenshots/fyne/splittrip/light.png) |

---

### 3. `regexlab` — Live Regex & Replacement Scratchpad

| Framework | Version | Fix Iters | Cold Build | Incr Build | Binary / `.app` | Per-Project Disk | Source LOC | Headless PNG | Tests |
| --- | --- | :---: | ---: | ---: | ---: | ---: | ---: | :---: | :---: |
| **Shirei** | `v0.11.0` | 3 | 27.6 s | 2.1 s | 11.8 MiB | 11.9 MiB | **1,542** | ✅ Light + Dark | ✅ |
| **Gio** | `v0.10.3` | 1 | 15.2 s | 1.6 s | 11.4 MiB | 11.5 MiB | 2,079 | ✅ Light + Dark | ✅ |
| **Fyne** | `v2.8.5` | 1 | 56.7 s | 4.1 s | 30.7 MiB | 30.8 MiB | 1,851 | ✅ Light + Dark | ✅ |
| **GPUI** | `0.2.2` | 2 | 106.8 s | 4.5 s | 7.7 MiB | 3,919.5 MiB | 3,318 | ❌ No built-in headless PNG | ✅ |
| **Tauri v2** | `2.13.1` | 1 | 100.1 s | 46.5 s | **3.8 MiB** | 1,037.0 MiB | 2,883 | ❌ No macOS headless WKWebView | ✅ |
| **Electron** | `45.8.2` | 2 | **5.1 s** | **1.0 s** | 252.6 MiB | 586.6 MiB | 3,302 | ✅ Light + Dark | ✅ |

| Shirei `v0.11.0` (Light) | Shirei `v0.11.0` (Dark) |
| :---: | :---: |
| ![Shirei regexlab light](screenshots/shirei/regexlab/light.png) | ![Shirei regexlab dark](screenshots/shirei/regexlab/dark.png) |

| Electron `45.8.2` | Gio `v0.10.3` | Fyne `v2.8.5` |
| :---: | :---: | :---: |
| ![Electron regexlab](screenshots/electron/regexlab/light.png) | ![Gio regexlab](screenshots/gio/regexlab/light.png) | ![Fyne regexlab](screenshots/fyne/regexlab/light.png) |

---

## Key Findings for AI Coding Agents

1. **Closed-loop visual self-verification is a superpower for agents.**
   - Every Go framework (`shirei`, `gio`, `fyne`) let the agent render Light & Dark PNGs headlessly inside `go test`, visually inspect them, catch real clipping/alignment issues, and fix them autonomously without popping open windows or stealing focus.
   - Neither **GPUI `0.2.2`** (`TestWindow::draw` is a no-op) nor **Tauri v2** (no built-in macOS `WKWebView` screenshot API) could self-verify visually without external harnesses. Agents flew blind on layout polish.
2. **Widget completeness directly controls LOC & token burn.**
   - Shirei averaged **1,541 LOC** across the three apps — **34% less code than Gio (2,329)**, **48% less than Electron (2,987)**, **51% less than Tauri (3,143)**, and **55% less than GPUI (3,431)**.
   - Why? Stock `TableExt`, `SplitPaneExt`, `RichText`, `TextEditor`, `SegmentedControl`, `SelectExt`, `Badge`, `Modal`, `Toast`, `DrawCanvas`, Lucide icons, and built-in Warm/WarmDark themes meant the agent didn't have to hand-roll custom text inputs (~310–900 LOC in GPUI) or ~1,000+ lines of CSS per app.
3. **Iteration speed changes how thoroughly an agent polishes UI.**
   - Go (`2.5–2.6s` incremental) and Electron (`1.9s` incremental) let an agent iterate 2–3 times on visual polish in seconds.
   - Tauri v2's `46–111s` incremental release rebuilds and GPUI's `107–408s` cold builds made every layout tweak expensive.

## Where Shirei Lost & Honest Tradeoffs

- **Fastest rebuilds:** **Electron** (`10.5s` cold, `1.9s` incremental) and **Gio** (`19.9s` cold, `2.5s` incremental) slightly edged out Shirei (`20.4s` cold, `2.6s` incremental) on 3-app average build times.
- **Smallest cold cache:** **Gio**'s isolated `GOMODCACHE` + `GOCACHE` was `24 MiB` smaller than Shirei's (`224.6 MiB` vs `248.6 MiB`).
- **Smallest native binaries:** **GPUI** (`6.0 MiB` avg) and **Tauri v2** (`8.4 MiB` avg) produced smaller final binaries than Shirei (`11.8 MiB` avg) — though Tauri relies on the OS WebView and GPUI paid `1.2–3.8 GiB` in `target/` build artifacts.
- **Native OS save-file dialog:** The blind `csvlens` Shirei agent noted that Shirei didn't expose a native OS save-file sheet out of the box (it used Shirei's `Modal` + `DirectoryBrowse` instead), and `TableExt` required passing `OrderRows` to avoid re-sorting 50k rows per frame.
- **When NOT to pick Shirei:**
  - If you already have an HTML/CSS/React/JS web app and want to wrap it natively without a new codebase → pick **Tauri** or **Electron**.
  - If Web must be a first-class production target → pick a web stack (Shirei's WASM backend is secondary, ~10 MB initial download).
  - If your team is already committed to Rust → consider **GPUI** (once `0.3+` stabilizes on stable `rustc`) or **Tauri**.

---

## Reproducing the Benchmark

```sh
# Print aggregated summary across all 18 BENCH_RESULT.json files
./scripts/measure.sh

# Also measure isolated cold GOMODCACHE + GOCACHE sizes for Shirei, Gio, and Fyne
./scripts/measure.sh --go-caches

# Run any individual Go app (always with GOWORK=off)
cd runs/shirei/splittrip && GOWORK=off go test -v ./... && GOWORK=off go run .
```

Every run directory (`runs/<framework>/<app>/`) contains its full source code, dependency lockfile (`go.sum`, `Cargo.lock`, or `package-lock.json`), unit tests, and exact `BENCH_RESULT.json` with detailed agent notes.
