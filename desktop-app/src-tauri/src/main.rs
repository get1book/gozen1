#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

use serde::{Deserialize, Serialize};
use std::sync::Arc;
use tauri::{Manager, State};
use tokio::sync::Mutex;
use uuid::Uuid;

// Download task structures
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DownloadTask {
    pub id: String,
    pub url: String,
    pub filename: String,
    pub output_dir: String,
    pub concurrency: u32,
    pub speed_limit: String,
    pub status: String,
    pub progress: f64,
    pub downloaded: u64,
    pub total: u64,
}

#[derive(Debug, Default)]
pub struct DownloadState {
    pub tasks: Arc<Mutex<Vec<DownloadTask>>>,
}

#[tauri::command]
async fn start_download(
    state: State<'_, Arc<DownloadState>>,
    url: String,
    filename: String,
    output_dir: String,
    concurrency: u32,
    speed_limit: String,
) -> Result<String, String> {
    let task_id = Uuid::new_v4().to_string();
    
    let task = DownloadTask {
        id: task_id.clone(),
        url,
        filename: filename.unwrap_or_default(),
        output_dir: output_dir.unwrap_or_default(),
        concurrency,
        speed_limit,
        status: "queued".to_string(),
        progress: 0.0,
        downloaded: 0,
        total: 0,
    };

    let mut tasks = state.tasks.lock().await;
    tasks.push(task);
    
    Ok(task_id)
}

#[tauri::command]
async fn get_all_tasks(state: State<'_, Arc<DownloadState>>) -> Vec<DownloadTask> {
    let tasks = state.tasks.lock().await;
    tasks.clone()
}

#[tauri::command]
async fn pause_task(state: State<'_, Arc<DownloadState>>, task_id: String) -> Result<(), String> {
    let mut tasks = state.tasks.lock().await;
    for task in tasks.iter_mut() {
        if task.id == task_id {
            task.status = "paused".to_string();
            return Ok(());
        }
    }
    Err("Task not found".to_string())
}

#[tauri::command]
async fn resume_task(state: State<'_, Arc<DownloadState>>, task_id: String) -> Result<(), String> {
    let mut tasks = state.tasks.lock().await;
    for task in tasks.iter_mut() {
        if task.id == task_id {
            task.status = "downloading".to_string();
            return Ok(());
        }
    }
    Err("Task not found".to_string())
}

#[tauri::command]
async fn cancel_task(state: State<'_, Arc<DownloadState>>, task_id: String) -> Result<(), String> {
    let mut tasks = state.tasks.lock().await;
    for task in tasks.iter_mut() {
        if task.id == task_id {
            task.status = "cancelled".to_string();
            return Ok(());
        }
    }
    Err("Task not found".to_string())
}

fn main() {
    tauri::Builder::default()
        .plugin(tauri_plugin_shell::init())
        .plugin(tauri_plugin_dialog::init())
        .plugin(tauri_plugin_fs::init())
        .plugin(tauri_plugin_updater::Builder::new().build())
        .manage(Arc::new(DownloadState::default()))
        .invoke_handler(tauri::generate_handler![
            start_download,
            get_all_tasks,
            pause_task,
            resume_task,
            cancel_task
        ])
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
