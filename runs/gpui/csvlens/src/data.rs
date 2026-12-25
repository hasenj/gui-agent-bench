use std::cmp::Ordering;
use std::collections::BTreeSet;
use std::io::Read;
use std::path::{Path, PathBuf};

#[derive(Clone, Debug)]
pub struct CsvTable {
    pub path: Option<PathBuf>,
    pub file_name: String,
    pub headers: Vec<String>,
    pub rows: Vec<Vec<String>>,
    pub search_haystacks: Vec<String>,
    pub numeric_cols: Vec<bool>,
    pub parsed_nums: Vec<Vec<Option<f64>>>,
    pub filter_col: Option<usize>,
    pub filter_values: Vec<String>,
    pub default_col_widths: Vec<f32>,
}

impl CsvTable {
    pub fn empty() -> Self {
        Self {
            path: None,
            file_name: "No file loaded".to_string(),
            headers: Vec::new(),
            rows: Vec::new(),
            search_haystacks: Vec::new(),
            numeric_cols: Vec::new(),
            parsed_nums: Vec::new(),
            filter_col: None,
            filter_values: Vec::new(),
            default_col_widths: Vec::new(),
        }
    }

    pub fn from_path(path: &Path) -> Result<Self, String> {
        let file = std::fs::File::open(path)
            .map_err(|e| format!("Failed to open {}: {}", path.display(), e))?;
        let file_name = path
            .file_name()
            .map(|s| s.to_string_lossy().into_owned())
            .unwrap_or_else(|| path.display().to_string());
        let mut table = Self::from_reader(file, file_name)?;
        table.path = Some(path.to_path_buf());
        Ok(table)
    }

    pub fn from_reader<R: Read>(reader: R, file_name: String) -> Result<Self, String> {
        let mut rdr = csv::ReaderBuilder::new()
            .flexible(true)
            .has_headers(true)
            .from_reader(reader);

        let headers: Vec<String> = rdr
            .headers()
            .map_err(|e| format!("Failed to read CSV headers: {}", e))?
            .iter()
            .map(|h| h.trim().to_string())
            .collect();

        let col_count = headers.len();
        let mut rows: Vec<Vec<String>> = Vec::new();
        let mut search_haystacks: Vec<String> = Vec::new();

        for result in rdr.records() {
            let record = result.map_err(|e| format!("Failed to parse CSV row: {}", e))?;
            let mut row = Vec::with_capacity(col_count);
            let mut haystack = String::new();
            for col in 0..col_count {
                let cell = record.get(col).unwrap_or("").trim().to_string();
                if col > 0 {
                    haystack.push('\x1f');
                }
                haystack.push_str(&cell.to_ascii_lowercase());
                row.push(cell);
            }
            rows.push(row);
            search_haystacks.push(haystack);
        }

        let numeric_cols = detect_numeric_columns(col_count, &rows);
        let mut parsed_nums = vec![Vec::new(); col_count];
        for (col, is_num) in numeric_cols.iter().enumerate() {
            if *is_num {
                let mut col_vals = Vec::with_capacity(rows.len());
                for row in &rows {
                    col_vals.push(parse_numeric_cell(row.get(col).map(String::as_str).unwrap_or("")));
                }
                parsed_nums[col] = col_vals;
            }
        }

        let (filter_col, filter_values) = detect_categorical_column(&headers, &numeric_cols, &rows);
        let default_col_widths = compute_default_widths(&headers, &rows);

        Ok(Self {
            path: None,
            file_name,
            headers,
            rows,
            search_haystacks,
            numeric_cols,
            parsed_nums,
            filter_col,
            filter_values,
            default_col_widths,
        })
    }

    pub fn row_count(&self) -> usize {
        self.rows.len()
    }

    pub fn col_count(&self) -> usize {
        self.headers.len()
    }

    pub fn filter_col_name(&self) -> Option<&str> {
        self.filter_col
            .and_then(|idx| self.headers.get(idx))
            .map(String::as_str)
    }

    pub fn export_rows(&self, indices: &[usize], dest: &Path) -> Result<usize, String> {
        let mut wtr = csv::Writer::from_path(dest)
            .map_err(|e| format!("Failed to create {}: {}", dest.display(), e))?;
        wtr.write_record(&self.headers)
            .map_err(|e| format!("Failed to write CSV header: {}", e))?;
        for &row_idx in indices {
            if let Some(row) = self.rows.get(row_idx) {
                wtr.write_record(row)
                    .map_err(|e| format!("Failed to write CSV row: {}", e))?;
            }
        }
        wtr.flush()
            .map_err(|e| format!("Failed to flush CSV output: {}", e))?;
        Ok(indices.len())
    }
}

#[derive(Clone, Debug)]
pub struct TableViewState {
    pub table: CsvTable,
    pub search_query: String,
    pub active_filter: Option<String>,
    pub sort_col: Option<usize>,
    pub sort_asc: bool,
    pub visible_indices: Vec<usize>,
    pub selected_visible_row: Option<usize>,
}

impl TableViewState {
    pub fn new(table: CsvTable) -> Self {
        let total = table.row_count();
        let visible_indices: Vec<usize> = (0..total).collect();
        let selected_visible_row = if total > 0 { Some(0) } else { None };
        Self {
            table,
            search_query: String::new(),
            active_filter: None,
            sort_col: None,
            sort_asc: true,
            visible_indices,
            selected_visible_row,
        }
    }

    pub fn replace_table(&mut self, table: CsvTable) {
        self.table = table;
        self.search_query.clear();
        self.active_filter = None;
        self.sort_col = None;
        self.sort_asc = true;
        self.recompute();
        self.selected_visible_row = if self.visible_indices.is_empty() {
            None
        } else {
            Some(0)
        };
    }

    pub fn set_search(&mut self, query: String) {
        if self.search_query == query {
            return;
        }
        self.search_query = query;
        self.recompute();
    }

    pub fn set_filter(&mut self, filter: Option<String>) {
        if self.active_filter == filter {
            return;
        }
        self.active_filter = filter;
        self.recompute();
    }

    pub fn toggle_sort(&mut self, col: usize) {
        if col >= self.table.col_count() {
            return;
        }
        if self.sort_col == Some(col) {
            self.sort_asc = !self.sort_asc;
        } else {
            self.sort_col = Some(col);
            self.sort_asc = true;
        }
        self.recompute();
    }

    pub fn clear_sort(&mut self) {
        if self.sort_col.is_some() {
            self.sort_col = None;
            self.sort_asc = true;
            self.recompute();
        }
    }

    pub fn recompute(&mut self) {
        let prev_selected_data_row = self.selected_data_row_index();
        let needle = self.search_query.trim().to_ascii_lowercase();
        let has_needle = !needle.is_empty();
        let filter_col = self.table.filter_col;
        let active_filter = self.active_filter.as_deref();

        self.visible_indices.clear();
        self.visible_indices.reserve(self.table.rows.len());

        for idx in 0..self.table.rows.len() {
            if let (Some(col), Some(want)) = (filter_col, active_filter) {
                let cell = self.table.rows[idx]
                    .get(col)
                    .map(String::as_str)
                    .unwrap_or("");
                if cell != want {
                    continue;
                }
            }
            if has_needle && !self.table.search_haystacks[idx].contains(&needle) {
                continue;
            }
            self.visible_indices.push(idx);
        }

        if let Some(col) = self.sort_col {
            let asc = self.sort_asc;
            let is_numeric = self.table.numeric_cols.get(col).copied().unwrap_or(false);
            if is_numeric {
                let nums = &self.table.parsed_nums[col];
                self.visible_indices.sort_unstable_by(|&a, &b| {
                    let ord = match (nums[a], nums[b]) {
                        (Some(va), Some(vb)) => va.total_cmp(&vb),
                        (Some(_), None) => Ordering::Less,
                        (None, Some(_)) => Ordering::Greater,
                        (None, None) => Ordering::Equal,
                    };
                    let ord = if asc { ord } else { ord.reverse() };
                    ord.then_with(|| a.cmp(&b))
                });
            } else {
                let rows = &self.table.rows;
                self.visible_indices.sort_unstable_by(|&a, &b| {
                    let sa = rows[a].get(col).map(String::as_str).unwrap_or("");
                    let sb = rows[b].get(col).map(String::as_str).unwrap_or("");
                    let ord = sa.cmp(sb);
                    let ord = if asc { ord } else { ord.reverse() };
                    ord.then_with(|| a.cmp(&b))
                });
            }
        }

        if self.visible_indices.is_empty() {
            self.selected_visible_row = None;
        } else if let Some(prev_data_idx) = prev_selected_data_row {
            if let Some(pos) = self.visible_indices.iter().position(|&i| i == prev_data_idx) {
                self.selected_visible_row = Some(pos);
            } else {
                self.selected_visible_row = Some(0);
            }
        } else {
            self.selected_visible_row = Some(0);
        }
    }

    pub fn visible_count(&self) -> usize {
        self.visible_indices.len()
    }

    pub fn selected_data_row_index(&self) -> Option<usize> {
        self.selected_visible_row
            .and_then(|vis| self.visible_indices.get(vis).copied())
    }

    pub fn selected_row(&self) -> Option<(usize, &[String])> {
        let data_idx = self.selected_data_row_index()?;
        let row = self.table.rows.get(data_idx)?;
        Some((data_idx, row.as_slice()))
    }

    pub fn move_selection(&mut self, delta: isize) -> Option<usize> {
        let count = self.visible_indices.len();
        if count == 0 {
            self.selected_visible_row = None;
            return None;
        }
        let next = match self.selected_visible_row {
            Some(curr) => {
                let target = curr as isize + delta;
                target.clamp(0, (count - 1) as isize) as usize
            }
            None => 0,
        };
        self.selected_visible_row = Some(next);
        Some(next)
    }

    pub fn select_visible_row(&mut self, visible_idx: usize) {
        if visible_idx < self.visible_indices.len() {
            self.selected_visible_row = Some(visible_idx);
        }
    }

    pub fn export_filtered(&self, dest: &Path) -> Result<usize, String> {
        self.table.export_rows(&self.visible_indices, dest)
    }
}

pub fn parse_numeric_cell(raw: &str) -> Option<f64> {
    let trimmed = raw.trim();
    if trimmed.is_empty() {
        return None;
    }
    let cleaned = trimmed.trim_start_matches('$').replace(',', "");
    cleaned.parse::<f64>().ok().filter(|v| v.is_finite())
}

fn detect_numeric_columns(col_count: usize, rows: &[Vec<String>]) -> Vec<bool> {
    let sample_limit = rows.len().min(500);
    let mut is_numeric = vec![false; col_count];
    for col in 0..col_count {
        let mut non_empty = 0usize;
        let mut numeric = 0usize;
        for row in rows.iter().take(sample_limit) {
            let cell = row.get(col).map(String::as_str).unwrap_or("").trim();
            if cell.is_empty() {
                continue;
            }
            non_empty += 1;
            if parse_numeric_cell(cell).is_some() {
                numeric += 1;
            }
        }
        if non_empty > 0 && numeric * 100 >= non_empty * 85 {
            is_numeric[col] = true;
        }
    }
    is_numeric
}

fn detect_categorical_column(
    headers: &[String],
    numeric_cols: &[bool],
    rows: &[Vec<String>],
) -> (Option<usize>, Vec<String>) {
    if rows.is_empty() {
        return (None, Vec::new());
    }

    // Prefer a column named "status" (case-insensitive)
    if let Some(status_idx) = headers
        .iter()
        .position(|h| h.eq_ignore_ascii_case("status"))
    {
        let vals = collect_unique_values(status_idx, rows, 32);
        if !vals.is_empty() {
            return (Some(status_idx), vals);
        }
    }

    // Otherwise fall back to first low-cardinality non-numeric column (2..=10 unique values)
    for (idx, &is_num) in numeric_cols.iter().enumerate() {
        if is_num {
            continue;
        }
        let vals = collect_unique_values(idx, rows, 11);
        if (2..=10).contains(&vals.len()) {
            return (Some(idx), vals);
        }
    }

    (None, Vec::new())
}

fn collect_unique_values(col: usize, rows: &[Vec<String>], limit: usize) -> Vec<String> {
    let mut set = BTreeSet::new();
    for row in rows {
        if let Some(cell) = row.get(col) {
            if !cell.is_empty() {
                set.insert(cell.clone());
                if set.len() > limit {
                    return Vec::new();
                }
            }
        }
    }
    set.into_iter().collect()
}

fn compute_default_widths(headers: &[String], rows: &[Vec<String>]) -> Vec<f32> {
    headers
        .iter()
        .enumerate()
        .map(|(col, header)| {
            let lower = header.to_ascii_lowercase();
            match lower.as_str() {
                "id" => return 112.0,
                "timestamp" => return 148.0,
                "region" => return 118.0,
                "category" => return 102.0,
                "product" => return 138.0,
                "amount_usd" => return 114.0,
                "status" => return 102.0,
                "notes" => return 210.0,
                _ => {}
            }
            let mut max_chars = header.chars().count();
            for row in rows.iter().take(200) {
                if let Some(cell) = row.get(col) {
                    max_chars = max_chars.max(cell.chars().count());
                }
            }
            let px_width = (max_chars as f32 * 8.2 + 28.0).clamp(96.0, 260.0);
            px_width
        })
        .collect()
}

pub fn format_number_with_commas(n: usize) -> String {
    let s = n.to_string();
    let bytes = s.as_bytes();
    let mut out = String::with_capacity(s.len() + s.len() / 3);
    for (i, &b) in bytes.iter().enumerate() {
        if i > 0 && (bytes.len() - i).is_multiple_of(3) {
            out.push(',');
        }
        out.push(b as char);
    }
    out
}

pub fn resolve_default_csv_path(cli_arg: Option<PathBuf>) -> Option<PathBuf> {
    if let Some(arg) = cli_arg {
        if arg.exists() {
            return Some(arg);
        }
    }

    let mut candidates = vec![
        PathBuf::from("../../../fixtures/sample_50k.csv"),
        PathBuf::from("fixtures/sample_50k.csv"),
    ];

    let manifest_fixture = PathBuf::from(env!("CARGO_MANIFEST_DIR"))
        .join("../../../fixtures/sample_50k.csv");
    candidates.push(manifest_fixture);

    if let Ok(exe) = std::env::current_exe() {
        for ancestor in exe.ancestors().take(6) {
            candidates.push(ancestor.join("fixtures/sample_50k.csv"));
        }
    }

    candidates
        .into_iter()
        .find(|p| p.exists())
        .map(|p| std::fs::canonicalize(&p).unwrap_or(p))
}
