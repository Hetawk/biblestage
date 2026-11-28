#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

mod sidecar;

use tauri::Manager;

fn main() {
    tauri::Builder::default()
        .plugin(tauri_plugin_process::init())
        .plugin(tauri_plugin_updater::Builder::new().build())
        .setup(|app| {
            let sidecar = sidecar::SidecarClient::launch(app.handle())
                .map_err(|error| std::io::Error::other(error))?;
            app.manage(sidecar);
            Ok(())
        })
        .invoke_handler(tauri::generate_handler![
            sidecar::list_bible_packages,
            sidecar::list_installed_bibles,
            sidecar::get_bible_index,
            sidecar::install_bible_package,
            sidecar::get_bible_chapter_verses,
            sidecar::get_bible_passage
        ])
        .run(tauri::generate_context!())
        .expect("failed to run BibleStage");
}
