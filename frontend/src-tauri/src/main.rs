// Hides the console window that Windows would otherwise open next to a release build.
#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

//! The desktop entry point. It only starts the app in the library.

/// Starts the desktop app.
fn main() {
    odyssey_lib::run();
}
