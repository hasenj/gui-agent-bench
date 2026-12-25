pub mod regex_engine;

use regex_engine::{evaluate, EvaluateRequest, EvaluateResponse};

#[tauri::command]
fn evaluate_regex(request: EvaluateRequest) -> EvaluateResponse {
    evaluate(&request)
}

#[tauri::command]
fn copy_to_clipboard(text: String) -> Result<(), String> {
    #[cfg(target_os = "macos")]
    {
        use std::io::Write;
        use std::process::{Command, Stdio};

        let mut child = Command::new("pbcopy")
            .stdin(Stdio::piped())
            .spawn()
            .map_err(|e| format!("Failed to invoke pbcopy: {e}"))?;

        if let Some(mut stdin) = child.stdin.take() {
            stdin
                .write_all(text.as_bytes())
                .map_err(|e| format!("Failed writing to pbcopy: {e}"))?;
        }

        let status = child
            .wait()
            .map_err(|e| format!("Failed waiting on pbcopy: {e}"))?;
        if status.success() {
            Ok(())
        } else {
            Err(format!("pbcopy exited with status {status}"))
        }
    }

    #[cfg(not(target_os = "macos"))]
    {
        let _ = text;
        Err("Native clipboard fallback is only implemented on macOS".to_owned())
    }
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .invoke_handler(tauri::generate_handler![evaluate_regex, copy_to_clipboard])
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
