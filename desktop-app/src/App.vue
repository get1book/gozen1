<template>
  <n-config-provider :theme="darkTheme" :locale="zhCN">
    <n-message-provider>
      <n-dialog-provider>
        <div class="app-container">
          <n-layout has-sider class="main-layout">
            <n-layout-header bordered class="header">
              <div class="header-content">
                <div class="header-left">
                  <h1 class="title">⬇ Gozen Desktop</h1>
                  <n-space>
                    <n-tag type="info" size="small" round>Wayland Ready</n-tag>
                    <n-tag type="success" size="small" round>Tauri 2</n-tag>
                  </n-space>
                </div>
                <div class="header-right">
                  <n-button type="primary" @click="showNewDownload = true" size="large">
                    <template #icon>
                      <n-icon :component="AddCircleOutline" />
                    </template>
                    New Download
                  </n-button>
                  <n-button @click="toggleTheme" quaternary circle>
                    <template #icon>
                      <n-icon :component="moonIcon" />
                    </template>
                  </n-button>
                </div>
              </div>
            </n-layout-header>

            <n-layout-content class="content">
              <div class="content-wrapper">
                <!-- Stats Panel -->
                <StatsPanel :tasks="downloadTasks" />
                
                <!-- Filter & Search -->
                <n-card :bordered="false" class="filter-card">
                  <div class="filter-bar">
                    <n-input
                      v-model:value="searchQuery"
                      placeholder="Search downloads..."
                      clearable
                      style="width: 300px"
                    >
                      <template #prefix>
                        <n-icon :component="SearchOutline" />
                      </template>
                    </n-input>
                    <n-space>
                      <n-radio-group v-model:value="filterStatus">
                        <n-radio-button value="all">All</n-radio-button>
                        <n-radio-button value="downloading">Active</n-radio-button>
                        <n-radio-button value="completed">Completed</n-radio-button>
                        <n-radio-button value="failed">Failed</n-radio-button>
                      </n-radio-group>
                      <n-dropdown :options="bulkActions" @select="handleBulkAction">
                        <n-button>
                          Bulk Actions
                          <template #icon>
                            <n-icon :component="ChevronDownOutline" />
                          </template>
                        </n-button>
                      </n-dropdown>
                    </n-space>
                  </div>
                </n-card>

                <!-- Downloads List -->
                <n-card title="Downloads" :bordered="false" class="downloads-card">
                  <template #header-extra>
                    <n-space>
                      <n-text depth="3">{{ filteredTasks.length }} tasks</n-text>
                      <n-divider vertical />
                      <n-button text @click="refreshTasks">
                        <template #icon>
                          <n-icon :component="RefreshOutline" :class="{ spinning: isRefreshing }" />
                        </template>
                      </n-button>
                    </n-space>
                  </template>
                  
                  <n-empty
                    v-if="filteredTasks.length === 0"
                    description="No downloads yet. Click 'New Download' to get started!"
                    style="padding: 60px 0"
                  >
                    <template #icon>
                      <n-icon :component="CloudDownloadOutline" :size="64" />
                    </template>
                  </n-empty>
                  
                  <div v-else class="tasks-list">
                    <DownloadTaskItem
                      v-for="task in filteredTasks"
                      :key="task.id"
                      :task="task"
                      @update="handleTaskUpdate"
                      @delete="handleTaskDelete"
                    />
                  </div>
                </n-card>
              </div>
            </n-layout-content>

            <n-layout-footer bordered class="footer">
              <n-space justify="space-between" align="center">
                <div class="footer-stats">
                  <n-space>
                    <n-text depth="3">Total: {{ downloadTasks.length }}</n-text>
                    <n-divider vertical />
                    <n-tag :type="getStatsType('completed')" size="small">
                      ✓ {{ completedCount }}
                    </n-tag>
                    <n-tag :type="getStatsType('failed')" size="small">
                      ✗ {{ failedCount }}
                    </n-tag>
                    <n-tag :type="getStatsType('downloading')" size="small">
                      ⬇ {{ activeCount }}
                    </n-tag>
                  </n-space>
                </div>
                <div class="footer-info">
                  <n-text depth="3">Gozen Desktop v1.0.0 • Linux Wayland</n-text>
                </div>
              </n-space>
            </n-layout-footer>
          </n-layout>
          
          <!-- New Download Modal -->
          <NewDownloadModal
            v-if="showNewDownload"
            @start="handleNewDownload"
            @close="showNewDownload = false"
          />
        </div>
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>

<script setup lang="ts">
import { ref, reactive, computed, h, onMounted } from 'vue'
import { 
  NButton, NTag, NProgress, NText, NIcon, NEmpty, NSpace, NDivider,
  NInput, NRadioGroup, NRadioButton, NDropdown, NCard, useMessage,
  darkTheme, lightTheme, type GlobalTheme
} from 'naive-ui'
import {
  AddCircleOutline,
  MoonOutline,
  SunnyOutline,
  SearchOutline,
  ChevronDownOutline,
  RefreshOutline,
  CloudDownloadOutline,
  PlayCircleOutline,
  PauseCircleOutline,
  TrashOutline,
  CheckCircleOutline
} from '@vicons/ionicons5'
import { invoke } from '@tauri-apps/api/core'
import StatsPanel from './components/StatsPanel.vue'
import DownloadTaskItem from './components/DownloadTaskItem.vue'
import NewDownloadModal from './components/NewDownloadModal.vue'
import { startDownload, getAllTasks, pauseTask, resumeTask, cancelTask } from './composables/useDownloader'
import { useDownloadStore, type DownloadTask } from './stores/download'

const message = useMessage()
const store = useDownloadStore()

const showNewDownload = ref(false)
const searchQuery = ref('')
const filterStatus = ref<'all' | 'downloading' | 'completed' | 'failed'>('all')
const isRefreshing = ref(false)
const currentTheme = ref<GlobalTheme | null>(darkTheme)
const moonIcon = ref(MoonOutline)

const downloadTasks = computed(() => store.tasks)

const completedCount = computed(() => store.getCompletedTasks().length)
const failedCount = computed(() => store.getFailedTasks().length)
const activeCount = computed(() => store.getActiveTasks().length)

const filteredTasks = computed(() => {
  let tasks = downloadTasks.value
  
  // Apply status filter
  if (filterStatus.value !== 'all') {
    tasks = tasks.filter(t => t.status === filterStatus.value)
  }
  
  // Apply search filter
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    tasks = tasks.filter(t => 
      t.filename.toLowerCase().includes(query) ||
      t.url.toLowerCase().includes(query)
    )
  }
  
  return tasks
})

const bulkActions = [
  {
    label: 'Resume All Paused',
    key: 'resume-all',
    icon: () => h(NIcon, null, { default: () => h(PlayCircleOutline) })
  },
  {
    label: 'Pause All Active',
    key: 'pause-all',
    icon: () => h(NIcon, null, { default: () => h(PauseCircleOutline) })
  },
  {
    label: 'Delete Completed',
    key: 'delete-completed',
    icon: () => h(NIcon, null, { default: () => h(TrashOutline) })
  },
  {
    label: 'Retry Failed',
    key: 'retry-failed',
    icon: () => h(NIcon, null, { default: () => h(RefreshOutline) })
  }
]

const toggleTheme = () => {
  currentTheme.value = currentTheme.value === darkTheme ? lightTheme : darkTheme
  moonIcon.value = currentTheme.value === darkTheme ? MoonOutline : SunnyOutline
  message.success(`Switched to ${currentTheme.value === darkTheme ? 'Dark' : 'Light'} mode`)
}

const refreshTasks = async () => {
  isRefreshing.value = true
  try {
    const tasks = await getAllTasks()
    store.tasks = tasks
    message.success('Tasks refreshed')
  } catch (error) {
    message.error(`Failed to refresh: ${error}`)
  } finally {
    isRefreshing.value = false
  }
}

const handleNewDownload = async (data: any) => {
  try {
    await startDownload({
      url: data.url,
      filename: data.filename,
      outputDir: data.outputDir,
      concurrency: data.concurrency,
      speedLimit: data.speedLimit
    })
    message.success('Download started!')
    await refreshTasks()
  } catch (error) {
    message.error(`Failed to start download: ${error}`)
  }
}

const handleTaskUpdate = async (taskId: string) => {
  await refreshTasks()
}

const handleTaskDelete = async (taskId: string) => {
  store.removeTask(taskId)
}

const handleBulkAction = async (key: string) => {
  switch (key) {
    case 'resume-all':
      const paused = store.tasks.filter(t => t.status === 'paused')
      for (const task of paused) {
        try {
          await resumeTask(task.id)
        } catch (e) {}
      }
      message.success(`Resumed ${paused.length} tasks`)
      break
    case 'pause-all':
      const active = store.tasks.filter(t => t.status === 'downloading')
      for (const task of active) {
        try {
          await pauseTask(task.id)
        } catch (e) {}
      }
      message.success(`Paused ${active.length} tasks`)
      break
    case 'delete-completed':
      const completed = store.tasks.filter(t => t.status === 'completed')
      for (const task of completed) {
        try {
          await cancelTask(task.id)
        } catch (e) {}
      }
      message.success(`Deleted ${completed.length} completed tasks`)
      break
    case 'retry-failed':
      const failed = store.tasks.filter(t => t.status === 'failed')
      for (const task of failed) {
        try {
          await resumeTask(task.id)
        } catch (e) {}
      }
      message.success(`Retrying ${failed.length} failed tasks`)
      break
  }
  await refreshTasks()
}

const getStatsType = (key: string) => {
  const typeMap: Record<string, any> = {
    completed: 'success',
    failed: 'error',
    downloading: 'primary'
  }
  return typeMap[key] || 'default'
}

// Auto-refresh tasks every 2 seconds
onMounted(async () => {
  await refreshTasks()
  const interval = setInterval(async () => {
    await refreshTasks()
  }, 2000)
  
  return () => clearInterval(interval)
})
</script>

<style scoped>
.app-container {
  height: 100vh;
  display: flex;
  flex-direction: column;
}

.main-layout {
  height: 100%;
}

.header {
  height: 72px;
  display: flex;
  align-items: center;
  padding: 0 24px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.header-content {
  width: 100%;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.title {
  color: white;
  font-size: 26px;
  font-weight: bold;
  margin: 0;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.content {
  padding: 24px;
  background-color: var(--n-color);
}

.content-wrapper {
  max-width: 1600px;
  margin: 0 auto;
  width: 100%;
}

.filter-card {
  margin-bottom: 16px;
}

.filter-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.downloads-card {
  min-height: 500px;
}

.tasks-list {
  max-height: 600px;
  overflow-y: auto;
  padding-right: 8px;
}

.footer {
  height: 56px;
  display: flex;
  align-items: center;
  padding: 0 24px;
  background-color: var(--n-color);
}

.footer-stats {
  display: flex;
  align-items: center;
}

.footer-info {
  font-size: 13px;
}

.spinning {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

/* Custom scrollbar */
.tasks-list::-webkit-scrollbar {
  width: 6px;
}

.tasks-list::-webkit-scrollbar-track {
  background: var(--n-border-color);
  border-radius: 3px;
}

.tasks-list::-webkit-scrollbar-thumb {
  background: var(--n-color-primary);
  border-radius: 3px;
}

.tasks-list::-webkit-scrollbar-thumb:hover {
  background: var(--n-color-primary-hover);
}

@media (max-width: 768px) {
  .header {
    height: auto;
    padding: 16px;
  }
  
  .header-content {
    flex-direction: column;
    gap: 12px;
  }
  
  .filter-bar {
    flex-direction: column;
    gap: 12px;
  }
  
  .footer {
    height: auto;
    padding: 16px;
    flex-direction: column;
    gap: 8px;
  }
}
</style>
