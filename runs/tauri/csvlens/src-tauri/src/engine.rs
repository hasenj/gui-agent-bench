use std::cmp::Ordering;
use std::collections::BTreeSet;
use std::fs::File;
use std::io::{BufReader, Read};
use std::path::{Path, PathBuf};
use std::time::Instant;

use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum SortDirection {
    Asc,
    Desc,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct TableMeta {
    pub file_path: String,
    pub file_name: String,
    pub headers: Vec<String>,
    pub numeric_cols: Vec<bool>,
    pub total_rows: usize,
    pub filtered_rows: usize,
    pub filter_col: Option<usize>,
    pub filter_col_name: Option<String>,
    pub filter_values: Vec<String>,
    pub load_ms: u64,
    pub initial_rows: Vec<TableRow>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct QueryParams {
    pub search: String,
    pub filter_value: Option<String>,
    pub sort_col: Option<usize>,
    pub sort_dir: Option<SortDirection>,
    pub initial_limit: Option<usize>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct QueryResponse {
    pub total_rows: usize,
    pub filtered_rows: usize,
    pub elapsed_ms: u64,
    pub initial_rows: Vec<TableRow>,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct TableRow {
    pub filtered_index: usize,
    pub original_row: usize,
    pub cells: Vec<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct RowSlice {
    pub offset: usize,
    pub total_filtered: usize,
    pub rows: Vec<TableRow>,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct DetailField {
    pub column: String,
    pub value: String,
    pub is_numeric: bool,
}

#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct RowDetail {
    pub filtered_index: usize,
    pub original_row: usize,
    pub fields: Vec<DetailField>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct ExportResult {
    pub path: String,
    pub rows_written: usize,
}

pub struct CsvDataset {
    pub file_path: PathBuf,
    pub file_name: String,
    pub headers: Vec<String>,
    pub rows: Vec<Vec<String>>,
    pub row_haystacks: Vec<String>,
    pub numeric_cols: Vec<bool>,
    pub numeric_cache: Vec<Vec<Option<f64>>>,
    pub filter_col: Option<usize>,
    pub filter_col_name: Option<String>,
    pub filter_values: Vec<String>,
}

#[derive(Default)]
pub struct TableState {
    pub dataset: Option<CsvDataset>,
    pub filtered_indices: Vec<usize>,
    pub search: String,
    pub filter_value: Option<String>,
    pub sort_col: Option<usize>,
    pub sort_dir: Option<SortDirection>,
}

/// Parses a string cell as a finite f64, allowing optional surrounding whitespace,
/// leading currency symbol ('$'), and ASCII comma thousands separators.
pub fn parse_numeric(raw: &str) -> Option<f64> {
    let trimmed = raw.trim();
    if trimmed.is_empty() {
        return None;
    }
    let stripped = trimmed.strip_prefix('$').unwrap_or(trimmed).trim();
    if stripped.is_empty() {
        return None;
    }
    if stripped.contains(',') {
        let cleaned: String = stripped.chars().filter(|&c| c != ',').collect();
        cleaned.parse::<f64>().ok().filter(|v| v.is_finite())
    } else {
        stripped.parse::<f64>().ok().filter(|v| v.is_finite())
    }
}

fn cmp_ascii_case_insensitive(a: &str, b: &str) -> Ordering {
    let mut ai = a.bytes().map(|c| c.to_ascii_lowercase());
    let mut bi = b.bytes().map(|c| c.to_ascii_lowercase());
    loop {
        match (ai.next(), bi.next()) {
            (Some(ac), Some(bc)) => {
                if ac != bc {
                    return ac.cmp(&bc);
                }
            }
            (Some(_), None) => return Ordering::Greater,
            (None, Some(_)) => return Ordering::Less,
            (None, None) => return a.cmp(b),
        }
    }
}

impl CsvDataset {
    pub fn from_path(path: &Path) -> Result<Self, String> {
        let file =
            File::open(path).map_err(|e| format!("Failed to open {}: {}", path.display(), e))?;
        let reader = BufReader::with_capacity(256 * 1024, file);
        let canonical = path.canonicalize().unwrap_or_else(|_| path.to_path_buf());
        let file_name = canonical
            .file_name()
            .and_then(|n| n.to_str())
            .unwrap_or("untitled.csv")
            .to_string();
        Self::from_reader(reader, canonical, file_name)
    }

    pub fn from_reader<R: Read>(
        reader: R,
        file_path: PathBuf,
        file_name: String,
    ) -> Result<Self, String> {
        let mut rdr = csv::ReaderBuilder::new()
            .flexible(true)
            .has_headers(true)
            .from_reader(reader);

        let headers: Vec<String> = rdr
            .headers()
            .map_err(|e| format!("Failed to read CSV headers: {}", e))?
            .iter()
            .map(|h| h.trim_start_matches('\u{feff}').to_string())
            .collect();

        if headers.is_empty() {
            return Err("CSV file has no columns".to_string());
        }

        let col_count = headers.len();
        let mut rows: Vec<Vec<String>> = Vec::new();
        let mut row_haystacks: Vec<String> = Vec::new();
        let mut non_empty_counts = vec![0usize; col_count];
        let mut numeric_counts = vec![0usize; col_count];

        let mut record = csv::StringRecord::new();
        while rdr
            .read_record(&mut record)
            .map_err(|e| format!("Failed to parse CSV row {}: {}", rows.len() + 2, e))?
        {
            let mut cells = Vec::with_capacity(col_count);
            let mut haystack = String::new();
            for col in 0..col_count {
                let val = record.get(col).unwrap_or("");
                if !val.is_empty() {
                    non_empty_counts[col] += 1;
                    if parse_numeric(val).is_some() {
                        numeric_counts[col] += 1;
                    }
                }
                if col > 0 {
                    haystack.push('\u{001f}');
                }
                if val.is_ascii() {
                    for b in val.bytes() {
                        haystack.push(b.to_ascii_lowercase() as char);
                    }
                } else {
                    haystack.push_str(&val.to_lowercase());
                }
                cells.push(val.to_string());
            }
            rows.push(cells);
            row_haystacks.push(haystack);
        }

        let numeric_cols: Vec<bool> = (0..col_count)
            .map(|col| {
                let non_empty = non_empty_counts[col];
                non_empty > 0 && (numeric_counts[col] * 100 >= non_empty * 95)
            })
            .collect();

        let numeric_cache: Vec<Vec<Option<f64>>> = (0..col_count)
            .map(|col| {
                if numeric_cols[col] {
                    rows.iter().map(|r| parse_numeric(&r[col])).collect()
                } else {
                    Vec::new()
                }
            })
            .collect();

        let (filter_col, filter_col_name, filter_values) =
            detect_filter_column(&headers, &rows, &numeric_cols);

        Ok(Self {
            file_path,
            file_name,
            headers,
            rows,
            row_haystacks,
            numeric_cols,
            numeric_cache,
            filter_col,
            filter_col_name,
            filter_values,
        })
    }
}

fn detect_filter_column(
    headers: &[String],
    rows: &[Vec<String>],
    numeric_cols: &[bool],
) -> (Option<usize>, Option<String>, Vec<String>) {
    // Prefer an explicit "status" column (case-insensitive) when present.
    if let Some(idx) = headers.iter().position(|h| h.eq_ignore_ascii_case("status")) {
        let mut uniq = BTreeSet::new();
        for row in rows {
            let v = row[idx].trim();
            if !v.is_empty() {
                uniq.insert(v.to_string());
                if uniq.len() > 100 {
                    break;
                }
            }
        }
        if !uniq.is_empty() && uniq.len() <= 100 {
            return (
                Some(idx),
                Some(headers[idx].clone()),
                uniq.into_iter().collect(),
            );
        }
    }

    // Fallback: first non-numeric column with 2..=20 unique non-empty values.
    for (idx, header) in headers.iter().enumerate() {
        if numeric_cols[idx] {
            continue;
        }
        let mut uniq = BTreeSet::new();
        let mut too_many = false;
        for row in rows {
            let v = row[idx].trim();
            if !v.is_empty() {
                uniq.insert(v.to_string());
                if uniq.len() > 20 {
                    too_many = true;
                    break;
                }
            }
        }
        if !too_many && uniq.len() >= 2 {
            return (Some(idx), Some(header.clone()), uniq.into_iter().collect());
        }
    }

    (None, None, Vec::new())
}

impl TableState {
    pub fn load_path(&mut self, path: &Path, initial_limit: usize) -> Result<TableMeta, String> {
        let started = Instant::now();
        let dataset = CsvDataset::from_path(path)?;
        let load_ms = started.elapsed().as_millis() as u64;
        Ok(self.set_dataset(dataset, load_ms, initial_limit))
    }

    pub fn set_dataset(
        &mut self,
        dataset: CsvDataset,
        load_ms: u64,
        initial_limit: usize,
    ) -> TableMeta {
        let total_rows = dataset.rows.len();
        self.filtered_indices = (0..total_rows).collect();
        self.search.clear();
        self.filter_value = None;
        self.sort_col = None;
        self.sort_dir = None;

        let meta_headers = dataset.headers.clone();
        let meta_numeric = dataset.numeric_cols.clone();
        let meta_path = dataset.file_path.to_string_lossy().into_owned();
        let meta_name = dataset.file_name.clone();
        let filter_col = dataset.filter_col;
        let filter_col_name = dataset.filter_col_name.clone();
        let filter_values = dataset.filter_values.clone();

        self.dataset = Some(dataset);
        let initial_rows = self.slice_rows(0, initial_limit);

        TableMeta {
            file_path: meta_path,
            file_name: meta_name,
            headers: meta_headers,
            numeric_cols: meta_numeric,
            total_rows,
            filtered_rows: total_rows,
            filter_col,
            filter_col_name,
            filter_values,
            load_ms,
            initial_rows,
        }
    }

    pub fn apply_query(&mut self, params: QueryParams) -> Result<QueryResponse, String> {
        let started = Instant::now();
        let dataset = self
            .dataset
            .as_ref()
            .ok_or_else(|| "No CSV file loaded".to_string())?;

        let needle = params.search.trim().to_lowercase();
        let filter_val = params
            .filter_value
            .as_deref()
            .map(str::trim)
            .filter(|s| !s.is_empty() && !s.eq_ignore_ascii_case("all"));
        let filter_col = dataset.filter_col;

        let mut indices: Vec<usize> = Vec::with_capacity(dataset.rows.len());
        for row_idx in 0..dataset.rows.len() {
            if let (Some(fcol), Some(fval)) = (filter_col, filter_val) {
                if dataset.rows[row_idx][fcol].trim() != fval {
                    continue;
                }
            }
            if !needle.is_empty() && !dataset.row_haystacks[row_idx].contains(&needle) {
                continue;
            }
            indices.push(row_idx);
        }

        if let Some(col) = params.sort_col {
            if col < dataset.headers.len() {
                let dir = params.sort_dir.unwrap_or(SortDirection::Asc);
                let is_numeric = dataset.numeric_cols[col];

                if is_numeric {
                    let nums = &dataset.numeric_cache[col];
                    indices.sort_unstable_by(|&a, &b| {
                        let ord = match (nums[a], nums[b]) {
                            (Some(va), Some(vb)) => va.total_cmp(&vb),
                            (Some(_), None) => Ordering::Less,
                            (None, Some(_)) => Ordering::Greater,
                            (None, None) => Ordering::Equal,
                        };
                        let directed = match dir {
                            SortDirection::Asc => ord,
                            SortDirection::Desc => match (nums[a], nums[b]) {
                                (Some(_), None) => Ordering::Less,
                                (None, Some(_)) => Ordering::Greater,
                                _ => ord.reverse(),
                            },
                        };
                        directed.then_with(|| a.cmp(&b))
                    });
                } else {
                    let rows = &dataset.rows;
                    indices.sort_unstable_by(|&a, &b| {
                        let ord = cmp_ascii_case_insensitive(&rows[a][col], &rows[b][col]);
                        let directed = match dir {
                            SortDirection::Asc => ord,
                            SortDirection::Desc => ord.reverse(),
                        };
                        directed.then_with(|| a.cmp(&b))
                    });
                }
            }
        }

        let total_rows = dataset.rows.len();
        let filtered_rows = indices.len();
        self.filtered_indices = indices;
        self.search = params.search;
        self.filter_value = params.filter_value;
        self.sort_col = params.sort_col;
        self.sort_dir = params.sort_dir;

        let initial_limit = params.initial_limit.unwrap_or(80);
        let initial_rows = self.slice_rows(0, initial_limit);
        let elapsed_ms = started.elapsed().as_millis() as u64;

        Ok(QueryResponse {
            total_rows,
            filtered_rows,
            elapsed_ms,
            initial_rows,
        })
    }

    pub fn slice_rows(&self, offset: usize, limit: usize) -> Vec<TableRow> {
        let Some(dataset) = self.dataset.as_ref() else {
            return Vec::new();
        };
        if offset >= self.filtered_indices.len() || limit == 0 {
            return Vec::new();
        }
        let end = (offset + limit).min(self.filtered_indices.len());
        self.filtered_indices[offset..end]
            .iter()
            .enumerate()
            .map(|(i, &orig_idx)| TableRow {
                filtered_index: offset + i,
                original_row: orig_idx + 1,
                cells: dataset.rows[orig_idx].clone(),
            })
            .collect()
    }

    pub fn get_rows(&self, offset: usize, limit: usize) -> RowSlice {
        RowSlice {
            offset,
            total_filtered: self.filtered_indices.len(),
            rows: self.slice_rows(offset, limit),
        }
    }

    pub fn get_row_detail(&self, filtered_index: usize) -> Option<RowDetail> {
        let dataset = self.dataset.as_ref()?;
        let &orig_idx = self.filtered_indices.get(filtered_index)?;
        let row = &dataset.rows[orig_idx];
        let fields = dataset
            .headers
            .iter()
            .enumerate()
            .map(|(col, header)| DetailField {
                column: header.clone(),
                value: row.get(col).cloned().unwrap_or_default(),
                is_numeric: dataset.numeric_cols[col],
            })
            .collect();

        Some(RowDetail {
            filtered_index,
            original_row: orig_idx + 1,
            fields,
        })
    }

    pub fn export_filtered(&self, dest: &Path) -> Result<ExportResult, String> {
        let dataset = self
            .dataset
            .as_ref()
            .ok_or_else(|| "No CSV file loaded to export".to_string())?;

        let mut writer = csv::Writer::from_path(dest)
            .map_err(|e| format!("Failed to create export file {}: {}", dest.display(), e))?;

        writer
            .write_record(&dataset.headers)
            .map_err(|e| format!("Failed to write CSV header: {}", e))?;

        for &orig_idx in &self.filtered_indices {
            writer
                .write_record(&dataset.rows[orig_idx])
                .map_err(|e| format!("Failed to write CSV row: {}", e))?;
        }

        writer
            .flush()
            .map_err(|e| format!("Failed to flush CSV output: {}", e))?;

        Ok(ExportResult {
            path: dest.to_string_lossy().into_owned(),
            rows_written: self.filtered_indices.len(),
        })
    }
}

/// Resolves the startup CSV file: prefers an explicit CLI path argument, otherwise
/// searches standard relative paths and ancestor directories for `fixtures/sample_50k.csv`.
pub fn resolve_startup_csv(
    cli_args: &[String],
    cwd: &Path,
    exe_path: Option<&Path>,
) -> Option<PathBuf> {
    // 1. Explicit CLI argument (skip binary name at index 0 and flags like macOS -psn_*)
    for arg in cli_args.iter().skip(1) {
        if arg.starts_with('-') {
            continue;
        }
        let candidate = PathBuf::from(arg);
        if candidate.is_file() {
            return Some(candidate);
        }
        let joined = cwd.join(&candidate);
        if joined.is_file() {
            return Some(joined);
        }
    }

    // 2. Direct relative fixture paths per spec (`../../../fixtures/sample_50k.csv`, etc.)
    let relative_candidates = [
        "../../../fixtures/sample_50k.csv",
        "../../../../fixtures/sample_50k.csv",
        "fixtures/sample_50k.csv",
    ];
    for rel in relative_candidates {
        let p = cwd.join(rel);
        if p.is_file() {
            return Some(p);
        }
    }

    // 3. Walk up ancestors from CWD and executable location (covers macOS .app bundle launches)
    let mut roots: Vec<&Path> = vec![cwd];
    if let Some(exe) = exe_path {
        if let Some(parent) = exe.parent() {
            roots.push(parent);
        }
    }

    for root in roots {
        for ancestor in root.ancestors().take(10) {
            let candidate = ancestor.join("fixtures").join("sample_50k.csv");
            if candidate.is_file() {
                return Some(candidate);
            }
        }
    }

    None
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::io::Cursor;

    const SAMPLE_CSV: &str = "\
id,region,amount_usd,status,notes
INV-1,Tokyo,1200.50,Paid,Annual contract
INV-2,Osaka,95.25,Pending,Waiting approval
INV-3,New York,10500.00,Overdue,High priority, urgent
INV-4,Tokyo,450.00,Paid,Renewal
INV-5,Singapore,,Draft,Empty amount test
";

    fn load_sample_state() -> TableState {
        // Quote the note with a comma properly for CSV parsing
        let csv_data = SAMPLE_CSV.replace("High priority, urgent", "\"High priority, urgent\"");
        let dataset = CsvDataset::from_reader(
            Cursor::new(csv_data.as_bytes()),
            PathBuf::from("/tmp/sample.csv"),
            "sample.csv".to_string(),
        )
        .expect("should parse sample CSV");
        let mut state = TableState::default();
        state.set_dataset(dataset, 0, 50);
        state
    }

    #[test]
    fn parses_headers_numeric_detection_and_status_values() {
        let state = load_sample_state();
        let ds = state.dataset.as_ref().unwrap();
        assert_eq!(ds.headers, vec!["id", "region", "amount_usd", "status", "notes"]);
        assert_eq!(ds.numeric_cols, vec![false, false, true, false, false]);
        assert_eq!(ds.filter_col, Some(3));
        assert_eq!(ds.filter_col_name.as_deref(), Some("status"));
        assert_eq!(
            ds.filter_values,
            vec!["Draft", "Overdue", "Paid", "Pending"]
        );
    }

    #[test]
    fn sorts_numeric_column_numerically_not_lexicographically() {
        let mut state = load_sample_state();

        let res_asc = state
            .apply_query(QueryParams {
                search: String::new(),
                filter_value: None,
                sort_col: Some(2),
                sort_dir: Some(SortDirection::Asc),
                initial_limit: Some(10),
            })
            .unwrap();
        let ids_asc: Vec<&str> = res_asc
            .initial_rows
            .iter()
            .map(|r| r.cells[0].as_str())
            .collect();
        // 95.25 < 450.00 < 1200.50 < 10500.00, empty last
        assert_eq!(ids_asc, vec!["INV-2", "INV-4", "INV-1", "INV-3", "INV-5"]);

        let res_desc = state
            .apply_query(QueryParams {
                search: String::new(),
                filter_value: None,
                sort_col: Some(2),
                sort_dir: Some(SortDirection::Desc),
                initial_limit: Some(10),
            })
            .unwrap();
        let ids_desc: Vec<&str> = res_desc
            .initial_rows
            .iter()
            .map(|r| r.cells[0].as_str())
            .collect();
        // 10500.00 > 1200.50 > 450.00 > 95.25, empty still last
        assert_eq!(ids_desc, vec!["INV-3", "INV-1", "INV-4", "INV-2", "INV-5"]);
    }

    #[test]
    fn filters_by_search_and_status_simultaneously() {
        let mut state = load_sample_state();
        let res = state
            .apply_query(QueryParams {
                search: "TOKYO".to_string(),
                filter_value: Some("Paid".to_string()),
                sort_col: Some(2),
                sort_dir: Some(SortDirection::Desc),
                initial_limit: Some(10),
            })
            .unwrap();
        assert_eq!(res.total_rows, 5);
        assert_eq!(res.filtered_rows, 2);
        assert_eq!(res.initial_rows[0].cells[0], "INV-1");
        assert_eq!(res.initial_rows[1].cells[0], "INV-4");

        let detail = state.get_row_detail(1).expect("detail should exist");
        assert_eq!(detail.original_row, 4);
        assert_eq!(detail.fields[0].value, "INV-4");
        assert_eq!(detail.fields[2].is_numeric, true);
    }

    #[test]
    fn exports_filtered_and_sorted_csv_cleanly() {
        let mut state = load_sample_state();
        state
            .apply_query(QueryParams {
                search: String::new(),
                filter_value: Some("Overdue".to_string()),
                sort_col: None,
                sort_dir: None,
                initial_limit: Some(10),
            })
            .unwrap();

        let out_path = std::env::temp_dir().join(format!(
            "csvlens_export_test_{}.csv",
            std::process::id()
        ));
        let result = state.export_filtered(&out_path).unwrap();
        assert_eq!(result.rows_written, 1);

        let exported = std::fs::read_to_string(&out_path).unwrap();
        let _ = std::fs::remove_file(&out_path);
        assert!(exported.contains("id,region,amount_usd,status,notes"));
        assert!(exported.contains("\"High priority, urgent\""));
    }

    #[test]
    fn loads_and_queries_real_50k_fixture_fast() {
        let manifest_dir = PathBuf::from(env!("CARGO_MANIFEST_DIR"));
        let fixture = resolve_startup_csv(&[], &manifest_dir, None)
            .expect("should find fixtures/sample_50k.csv from workspace");
        let mut state = TableState::default();
        let meta = state.load_path(&fixture, 50).expect("should load 50k fixture");

        assert_eq!(meta.total_rows, 50_000);
        assert_eq!(meta.filtered_rows, 50_000);
        assert_eq!(meta.headers.len(), 8);
        assert_eq!(meta.filter_col_name.as_deref(), Some("status"));
        assert!(meta.numeric_cols[5], "amount_usd should be detected numeric");
        assert_eq!(meta.initial_rows.len(), 50);

        let q = state
            .apply_query(QueryParams {
                search: "osaka".to_string(),
                filter_value: Some("Paid".to_string()),
                sort_col: Some(5),
                sort_dir: Some(SortDirection::Desc),
                initial_limit: Some(25),
            })
            .unwrap();
        assert!(q.filtered_rows > 0 && q.filtered_rows < 50_000);
        assert_eq!(q.initial_rows.len(), 25);

        // Verify descending numeric order on amount_usd
        let amounts: Vec<f64> = q
            .initial_rows
            .iter()
            .map(|r| parse_numeric(&r.cells[5]).unwrap())
            .collect();
        for pair in amounts.windows(2) {
            assert!(pair[0] >= pair[1], "amounts should be sorted descending");
        }
    }
}
