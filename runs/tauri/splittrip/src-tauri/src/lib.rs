pub mod models;
pub mod seed;
pub mod settlement;
pub mod storage;

use models::{AppSnapshot, ExpenseInput, Participant, Theme, TripData};
use seed::seeded_trip;
use settlement::{
    build_snapshot, participant_expense_count, validate_and_build_expense,
    validate_participant_name,
};
use std::path::PathBuf;
use std::sync::Mutex;
use storage::{load_or_seed, save_atomic};
use tauri::{Manager, State};

pub struct AppState {
    pub data: Mutex<TripData>,
    pub path: PathBuf,
}

impl AppState {
    fn snapshot_from_locked(&self, data: &TripData) -> AppSnapshot {
        build_snapshot(data, &self.path.to_string_lossy())
    }
}

#[tauri::command]
fn get_snapshot(state: State<'_, AppState>) -> Result<AppSnapshot, String> {
    let data = state.data.lock().map_err(|_| "State lock poisoned.".to_string())?;
    Ok(state.snapshot_from_locked(&data))
}

#[tauri::command]
fn add_participant(name: String, state: State<'_, AppState>) -> Result<AppSnapshot, String> {
    let mut data = state.data.lock().map_err(|_| "State lock poisoned.".to_string())?;
    let clean_name = validate_participant_name(&name, &data.participants)?;
    let id = format!("p{}", data.next_id);
    data.next_id += 1;
    data.participants.push(Participant {
        id,
        name: clean_name,
    });
    save_atomic(&state.path, &data)?;
    Ok(state.snapshot_from_locked(&data))
}

#[tauri::command]
fn remove_participant(id: String, state: State<'_, AppState>) -> Result<AppSnapshot, String> {
    let mut data = state.data.lock().map_err(|_| "State lock poisoned.".to_string())?;
    let Some(pos) = data.participants.iter().position(|p| p.id == id) else {
        return Err("Participant not found.".to_string());
    };
    let count = participant_expense_count(&id, &data.expenses);
    if count > 0 {
        return Err(format!(
            "Cannot remove {} because they are part of {} {}.",
            data.participants[pos].name,
            count,
            if count == 1 { "expense" } else { "expenses" }
        ));
    }
    data.participants.remove(pos);
    save_atomic(&state.path, &data)?;
    Ok(state.snapshot_from_locked(&data))
}

#[tauri::command]
fn add_expense(input: ExpenseInput, state: State<'_, AppState>) -> Result<AppSnapshot, String> {
    let mut data = state.data.lock().map_err(|_| "State lock poisoned.".to_string())?;
    let id = format!("e{}", data.next_id);
    let expense = validate_and_build_expense(input, id, &data.participants, "Added")?;
    data.next_id += 1;
    data.expenses.push(expense);
    save_atomic(&state.path, &data)?;
    Ok(state.snapshot_from_locked(&data))
}

#[tauri::command]
fn update_expense(
    id: String,
    input: ExpenseInput,
    state: State<'_, AppState>,
) -> Result<AppSnapshot, String> {
    let mut data = state.data.lock().map_err(|_| "State lock poisoned.".to_string())?;
    let Some(pos) = data.expenses.iter().position(|e| e.id == id) else {
        return Err("Expense not found.".to_string());
    };
    let existing_date = data.expenses[pos].created_at.clone();
    let updated = validate_and_build_expense(input, id, &data.participants, &existing_date)?;
    data.expenses[pos] = updated;
    save_atomic(&state.path, &data)?;
    Ok(state.snapshot_from_locked(&data))
}

#[tauri::command]
fn delete_expense(id: String, state: State<'_, AppState>) -> Result<AppSnapshot, String> {
    let mut data = state.data.lock().map_err(|_| "State lock poisoned.".to_string())?;
    let before = data.expenses.len();
    data.expenses.retain(|e| e.id != id);
    if data.expenses.len() == before {
        return Err("Expense not found.".to_string());
    }
    save_atomic(&state.path, &data)?;
    Ok(state.snapshot_from_locked(&data))
}

#[tauri::command]
fn set_theme(theme: Theme, state: State<'_, AppState>) -> Result<AppSnapshot, String> {
    let mut data = state.data.lock().map_err(|_| "State lock poisoned.".to_string())?;
    data.theme = theme;
    save_atomic(&state.path, &data)?;
    Ok(state.snapshot_from_locked(&data))
}

#[tauri::command]
fn reset_sample(state: State<'_, AppState>) -> Result<AppSnapshot, String> {
    let mut data = state.data.lock().map_err(|_| "State lock poisoned.".to_string())?;
    let current_theme = data.theme;
    let mut fresh = seeded_trip();
    fresh.theme = current_theme;
    *data = fresh;
    save_atomic(&state.path, &data)?;
    Ok(state.snapshot_from_locked(&data))
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .plugin(tauri_plugin_clipboard_manager::init())
        .setup(|app| {
            let app_data_dir = app
                .path()
                .app_data_dir()
                .map_err(|e| format!("Failed to resolve app data dir: {}", e))?;
            let data_path = app_data_dir.join("splittrip-data.json");
            let trip_data = load_or_seed(&data_path)?;
            app.manage(AppState {
                data: Mutex::new(trip_data),
                path: data_path,
            });
            Ok(())
        })
        .invoke_handler(tauri::generate_handler![
            get_snapshot,
            add_participant,
            remove_participant,
            add_expense,
            update_expense,
            delete_expense,
            set_theme,
            reset_sample
        ])
        .run(tauri::generate_context!())
        .expect("error while running SplitTrip");
}
