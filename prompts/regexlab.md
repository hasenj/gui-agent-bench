# App Spec 3: `regexlab` — Live Regex & Replacement Scratchpad

Build a native desktop application named **`regexlab`** — a responsive split-pane desktop workbench for testing regular expressions and replacements on real-world text and log lines.

## Functional Requirements
1. **Pattern & Flags Bar:**
   - Monospace regex pattern input with live syntax validation (invalid regex displays a clear inline error banner without crashing).
   - Interactive flag toggles: **`i`** (case-insensitive), **`m`** (multiline), **`s`** (dot matches newline).
   - **Preset selector** with at least 5 useful built-in presets (e.g., `HTTP Access Logs`, `ISO Dates & Times`, `Email Addresses`, `URLs`, `Key=Value Pairs`) that populate both pattern and realistic sample text on click.
   - Start loaded with the `HTTP Access Logs` preset (multi-line realistic server logs + named/numbered capture groups) so the app is immediately useful on launch.
2. **Split-Pane Live Workspace:**
   - **Left/Top pane:** Multiline editable sample text input + a live **Highlighted Preview** rendering the sample text with distinct inline highlight spans for full matches and capture groups (updating on every keystroke).
   - **Right/Bottom pane:** Tabbed inspector with:
     - **Matches tab:** Structured table/list of every match (index, span `[start:end]`, full match text, and all capture groups `$1`, `$2`, ...). Clicking a match highlights/selects it.
     - **Replace tab:** Replacement template input (supporting `$1`, `$2`, etc.) + live replaced output preview + **Copy Result** button.
3. **Summary Status Bar:**
   - Live match count, capture group count, and execution time in microseconds/milliseconds.
4. **Visual Polish & Theme:**
   - Crisp developer-tool aesthetic with monospace code/log typography and high-contrast match highlights.
   - **Light / Dark mode toggle** in the toolbar.
5. **Build & Verification:**
   - Must compile cleanly into a native macOS desktop app/binary.
   - Capture light & dark screenshots if supported and verify live match counting + replace output.
