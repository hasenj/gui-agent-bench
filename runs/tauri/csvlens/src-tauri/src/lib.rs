// Tauri v2 IPC command layer for csvlens.
pub mod engine;

use std::path::PathBuf;
use std::sync::RwLock;

use tauri::State;

use crate::engine::{
    resolve_startup_csv, ExportResult, QueryParams, QueryResponse, RowDetail, RowSlice, TableMeta,
    TableState,
};

struct AppState {
    table: RwLock<TableState>,
    startup_path: Option<PathBuf>,
}

const DEFAULT_INITIAL_SLICE: usize = 80;

#[tauri::command]
fn init_default_file(state: State<'_, AppState>) -> Result<Option<TableMeta>, String> {
    let Some(path) = state.startup_path.as_ref() else {
        return Ok(None);
    };
    let mut table = state
        .table
        .write()
        .map_err(|_| "Failed to acquire table write lock".to_string())?;
    let meta = table.load_path(path, DEFAULT_INITIAL_SLICE)?;
    Ok(Some(meta))
}

#[tauri::command]
fn open_csv(path: String, state: State<'_, AppState>) -> Result<TableMeta, String> {
    let mut table = state
        .table
        .write()
        .map_err(|_| "Failed to acquire table write lock".to_string())?;
    table.load_path(PathBuf::from(&path).as_path(), DEFAULT_INITIAL_SLICE)
}

#[tauri::command]
fn query_table(params: QueryParams, state: State<'_, AppState>) -> Result<QueryResponse, String> {
    let mut table = state
        .table
        .write()
        .map_err(|_| "Failed to acquire table write lock".to_string())?;
    table.apply_query(params)
}

#[tauri::command]
fn get_rows(offset: usize, limit: usize, state: State<'_, AppState>) -> Result<RowSlice, String> {
    let table = state
        .table
        .read()
        .map_err(|_| "Failed to acquire table read lock".to_string())?;
    Ok(table.get_rows(offset, limit))
}

#[tauri::command]
fn get_row_detail(
    filtered_index: usize,
    state: State<'_, AppState>,
) -> Result<Option<RowDetail>, String> {
    let table = state
        .table
        .read()
        .map_err(|_| "Failed to acquire table read lock".to_string())?;
    Ok(table.get_row_detail(filtered_index))
}

#[tauri::command]
fn export_filtered_csv(path: String, state: State<'_, AppState>) -> Result<ExportResult, String> {
    let table = state
        .table
        .read()
        .map_err(|_| "Failed to acquire table read lock".to_string())?;
    table.export_filtered(PathBuf::from(&path).as_path())
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    let args: Vec<String> = std::env::args().collect();
    let cwd = std::env::current_dir().unwrap_or_else(|_| PathBuf::from("."));
    let exe = std::env::current_exe().ok();
    let startup_path = resolve_startup_csv(&args, &cwd, exe.as_deref());

    tauri::Builder::default()
        .plugin(tauri_plugin_dialog::init())
        .manage(AppState {
            table: RwLock::new(TableState::default()),
            startup_path,
        })
        .invoke_handler(tauri::generate_handler![
            init_default_file,
            open_csv,
            query_table,
            get_rows,
            get_row_detail,
            export_filtered_csv
        ])
        .run(tauri::generate_context!())
        .expect("error while running csvlens tauri application");
}
