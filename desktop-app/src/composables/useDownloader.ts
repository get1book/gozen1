import { invoke } from '@tauri-apps/api/core'

export interface DownloadOptions {
  url: string
  filename?: string
  outputDir?: string
  concurrency?: number
  speedLimit?: string
}

export async function startDownload(options: DownloadOptions): Promise<string> {
  return invoke('start_download', {
    url: options.url,
    filename: options.filename || '',
    outputDir: options.outputDir || '',
    concurrency: options.concurrency || 8,
    speedLimit: options.speedLimit || '0'
  })
}

export async function getAllTasks() {
  return invoke<any[]>('get_all_tasks')
}

export async function pauseTask(taskId: string): Promise<void> {
  return invoke('pause_task', { taskId })
}

export async function resumeTask(taskId: string): Promise<void> {
  return invoke('resume_task', { taskId })
}

export async function cancelTask(taskId: string): Promise<void> {
  return invoke('cancel_task', { taskId })
}
