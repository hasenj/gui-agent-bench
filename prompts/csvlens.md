# App Spec 1: `csvlens` — Fast Local CSV Inspector

Build a native desktop application named **`csvlens`** that opens and inspects large local CSV files cleanly and responsively.

## Functional Requirements
1. **Default & File Loading:**
   - Accept an optional CSV file path via CLI argument (or load `../../../fixtures/sample_50k.csv` automatically on launch if present so the app starts immediately with 50,000 realistic rows).
   - Provide an **Open CSV...** button (file picker dialog) to load any other local `.csv` file.
2. **Virtualized Table View:**
   - Render all 50,000 rows smoothly using virtualization (must not hang or freeze on launch or scrolling).
   - Display column headers with **click-to-sort** (ascending / descending toggle, numeric-aware sort for numeric columns like `amount_usd`).
   - Support **resizable columns** (or horizontal scrolling when columns exceed viewport width).
   - Support **row selection** (click or keyboard up/down).
3. **Search & Filter Toolbar:**
   - Live **search box** filtering rows across all columns (case-insensitive substring match) with instant row count readout (`Showing X of 50,000 rows`).
   - A **status filter dropdown / segmented filter** (`All`, plus unique values from a categorical column such as `status` when present).
   - **Export Filtered CSV...** button that writes the currently filtered & sorted rows to a chosen `.csv` file.
4. **Row Detail Inspector Pane:**
   - Selecting a row shows a clean side or bottom detail pane listing every `column: value` pair for that row (easy to read even for long fields).
5. **Visual Polish & Theme:**
   - Clean, modern desktop typography and spacing.
   - **Light / Dark mode toggle** button in the toolbar (both modes cleanly legible).
6. **Build & Verification:**
   - Must compile cleanly into a native macOS desktop app/binary from the project directory.
   - If the framework supports headless screenshot capture or automated UI testing without external browser stacks, capture light & dark screenshots of the loaded 50,000-row table and verify layout & interactions.
