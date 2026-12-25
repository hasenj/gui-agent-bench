# gui-agent-bench

An inspectable, reproducible benchmark measuring what happens when an AI coding agent builds the exact same 3 real-world desktop utilities across 6 cross-platform GUI frameworks:

- **Shirei** (`v0.11.0`, Go)
- **Fyne** (Go)
- **Gio** (Go)
- **GPUI** (Rust)
- **Tauri v2** (Rust + TypeScript/HTML)
- **Electron** (Node + TypeScript/HTML)

## Benchmark Apps
1. [`prompts/csvlens.md`](prompts/csvlens.md) — Fast 50,000-row local CSV inspector (virtual table, sort/filter, detail pane, export)
2. [`prompts/splittrip.md`](prompts/splittrip.md) — Offline group expense splitter (forms, validation, balance bars, minimum-transfer settlement, JSON persistence)
3. [`prompts/regexlab.md`](prompts/regexlab.md) — Live regex & replacement scratchpad (split panes, live inline match highlighting, capture-groups table, presets)

## Fairness Protocol
- Every framework × app run uses a **fresh, isolated agent** with **public documentation only** (official websites, GitHub, `pkg.go.dev`, `crates.io`, `npmjs.com`).
- Every framework receives its idiomatic official docs URL and up to **3 autonomous fix iterations**.
- All verbatim prompts, generated source code (`runs/<framework>/<app>/`), screenshots (`screenshots/<framework>/<app>/`), and measurement scripts (`scripts/`) are published here for inspection and reproduction.
