//! The Tauri shell that wraps the Odyssey web app for the desktop and mobile apps.

/// Opens the app window and runs until it is closed.
///
/// It lives in the library, not in `main.rs`, so desktop and mobile share one entry point.
#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .run(tauri::generate_context!())
        .expect("the Odyssey Tauri app failed to run");
}
