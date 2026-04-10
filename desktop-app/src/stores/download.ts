import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface DownloadTask {
  id: string
  url: string
  filename: string
  progress: number
  speed: string
  status: 'queued' | 'downloading' | 'completed' | 'failed' | 'paused'
  downloaded: number
  total: number
}

export const useDownloadStore = defineStore('download', () => {
  const tasks = ref<DownloadTask[]>([])
  const isInitialized = ref(false)

  function addTask(task: DownloadTask) {
    tasks.value.push(task)
  }

  function updateTask(id: string, updates: Partial<DownloadTask>) {
    const task = tasks.value.find(t => t.id === id)
    if (task) {
      Object.assign(task, updates)
    }
  }

  function removeTask(id: string) {
    const index = tasks.value.findIndex(t => t.id === id)
    if (index !== -1) {
      tasks.value.splice(index, 1)
    }
  }

  function getActiveTasks() {
    return tasks.value.filter(t => t.status === 'downloading' || t.status === 'queued')
  }

  function getCompletedTasks() {
    return tasks.value.filter(t => t.status === 'completed')
  }

  function getFailedTasks() {
    return tasks.value.filter(t => t.status === 'failed')
  }

  function getTotalProgress() {
    if (tasks.value.length === 0) return 0
    const total = tasks.value.reduce((sum, task) => sum + task.progress, 0)
    return total / tasks.value.length
  }

  return {
    tasks,
    isInitialized,
    addTask,
    updateTask,
    removeTask,
    getActiveTasks,
    getCompletedTasks,
    getFailedTasks,
    getTotalProgress
  }
})
