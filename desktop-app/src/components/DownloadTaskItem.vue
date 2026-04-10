<template>
  <div class="task-item" @contextmenu.prevent="showContextMenu">
    <div class="task-main">
      <div class="task-icon">
        <n-icon :component="getFileIcon(task.status)" :size="28" />
      </div>
      <div class="task-info">
        <div class="task-header">
          <span class="task-filename" :title="task.filename">{{ task.filename }}</span>
          <n-tag :type="getStatusType(task.status)" size="small" round>
            {{ task.status }}
          </n-tag>
        </div>
        <div class="task-url" :title="task.url">{{ task.url }}</div>
        <div class="task-progress-container">
          <n-progress
            type="line"
            :percentage="task.progress"
            :status="getProgressStatus(task.status)"
            :height="8"
            :border-radius="4"
            :show-indicator="false"
          />
          <div class="task-stats">
            <span class="task-speed" v-if="task.status === 'downloading'">
              <n-icon :component="SpeedOutlined" /> {{ task.speed }}
            </span>
            <span class="task-size">
              {{ formatBytes(task.downloaded) }} / {{ formatBytes(task.total) }}
            </span>
            <span class="task-time" v-if="task.eta">
              ETA: {{ task.eta }}
            </span>
          </div>
        </div>
      </div>
      <div class="task-actions">
        <n-tooltip trigger="hover" v-if="task.status === 'paused' || task.status === 'queued'">
          <template #trigger>
            <n-button quaternary circle @click="handleResume">
              <n-icon :component="PlayCircleOutlined" />
            </n-button>
          </template>
          Resume
        </n-tooltip>
        <n-tooltip trigger="hover" v-if="task.status === 'downloading'">
          <template #trigger>
            <n-button quaternary circle @click="handlePause">
              <n-icon :component="PauseCircleOutlined" />
            </n-button>
          </template>
          Pause
        </n-tooltip>
        <n-tooltip trigger="hover">
          <template #trigger>
            <n-button quaternary circle @click="handleDetails">
              <n-icon :component="InfoCircleOutlined" />
            </n-button>
          </template>
          Details
        </n-tooltip>
        <n-tooltip trigger="hover">
          <template #trigger>
            <n-popconfirm @positive-click="handleDelete">
              <template #trigger>
                <n-button quaternary circle type="error">
                  <n-icon :component="DeleteOutlined" />
                </n-button>
              </template>
              Delete this task?
            </n-popconfirm>
          </template>
          Delete
        </n-tooltip>
      </div>
    </div>
    
    <!-- Context Menu -->
    <n-dropdown
      :show="showMenu"
      :options="menuOptions"
      :x="menuX"
      :y="menuY"
      @select="handleMenuSelect"
      @clickoutside="showMenu = false"
    />
    
    <!-- Details Modal -->
    <n-modal
      v-model:show="showDetails"
      preset="dialog"
      title="Download Details"
      :style="{ width: '600px' }"
    >
      <div class="details-content">
        <n-descriptions bordered :column="2">
          <n-descriptions-item label="Filename">{{ task.filename }}</n-descriptions-item>
          <n-descriptions-item label="Status">
            <n-tag :type="getStatusType(task.status)">{{ task.status }}</n-tag>
          </n-descriptions-item>
          <n-descriptions-item label="URL" :span="2">
            <n-ellipsis :tooltip="true">{{ task.url }}</n-ellipsis>
          </n-descriptions-item>
          <n-descriptions-item label="Output Directory">
            <n-ellipsis :tooltip="true">{{ task.output_dir || 'Default' }}</n-ellipsis>
          </n-descriptions-item>
          <n-descriptions-item label="Concurrency">{{ task.concurrency }} threads</n-descriptions-item>
          <n-descriptions-item label="Progress">{{ task.progress.toFixed(2) }}%</n-descriptions-item>
          <n-descriptions-item label="Downloaded">{{ formatBytes(task.downloaded) }}</n-descriptions-item>
          <n-descriptions-item label="Total Size">{{ formatBytes(task.total) }}</n-descriptions-item>
          <n-descriptions-item label="Speed" v-if="task.speed">{{ task.speed }}</n-descriptions-item>
          <n-descriptions-item label="ETA" v-if="task.eta">{{ task.eta }}</n-descriptions-item>
        </n-descriptions>
      </div>
      <template #action>
        <n-space justify="end">
          <n-button @click="showDetails = false">Close</n-button>
          <n-button type="primary" @click="openFileLocation" v-if="task.status === 'completed'">
            Open File Location
          </n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, h } from 'vue'
import { NIcon, NTag, NButton, useMessage, useDialog } from 'naive-ui'
import { 
  PlayCircleOutline as PlayCircleOutlined,
  PauseCircleOutline as PauseCircleOutlined,
  InformationCircleOutline as InfoCircleOutlined,
  TrashOutline as DeleteOutlined,
  FlashOutline as SpeedOutlined,
  FileTrayFullOutline,
  CheckmarkCircleOutline as CheckCircleOutline,
  CloseCircleOutline,
  TimeOutline
} from '@vicons/ionicons5'
import type { DownloadTask } from '../stores/download'
import { pauseTask, resumeTask, cancelTask } from '../composables/useDownloader'

interface Props {
  task: DownloadTask & { speed?: string; eta?: string; output_dir?: string }
}

const props = defineProps<Props>()
const emit = defineEmits(['update', 'delete'])

const message = useMessage()
const dialog = useDialog()

const showMenu = ref(false)
const menuX = ref(0)
const menuY = ref(0)
const showDetails = ref(false)

const menuOptions = computed(() => [
  {
    label: 'Resume',
    key: 'resume',
    icon: () => h(NIcon, null, { default: () => h(PlayCircleOutlined) }),
    show: props.task.status === 'paused' || props.task.status === 'queued'
  },
  {
    label: 'Pause',
    key: 'pause',
    icon: () => h(NIcon, null, { default: () => h(PauseCircleOutlined) }),
    show: props.task.status === 'downloading'
  },
  {
    label: 'Details',
    key: 'details',
    icon: () => h(NIcon, null, { default: () => h(InfoCircleOutlined) })
  },
  {
    label: 'Delete',
    key: 'delete',
    icon: () => h(NIcon, null, { default: () => h(DeleteOutlined) })
  }
])

const getFileIcon = (status: string) => {
  switch (status) {
    case 'completed':
      return CheckCircleOutline
    case 'failed':
      return CloseCircleOutline
    case 'downloading':
      return TimeOutline
    default:
      return FileTextOutline
  }
}

const getStatusType = (status: string) => {
  const typeMap: Record<string, any> = {
    queued: 'info',
    downloading: 'primary',
    completed: 'success',
    failed: 'error',
    paused: 'warning',
    cancelled: 'default'
  }
  return typeMap[status] || 'default'
}

const getProgressStatus = (status: string) => {
  if (status === 'failed') return 'error'
  if (status === 'completed') return 'success'
  return 'default'
}

const formatBytes = (bytes: number): string => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const showContextMenu = (e: MouseEvent) => {
  e.preventDefault()
  showMenu.value = true
  menuX.value = e.clientX
  menuY.value = e.clientY
}

const handleResume = async () => {
  try {
    await resumeTask(props.task.id)
    message.success('Task resumed')
    emit('update', props.task.id)
  } catch (error) {
    message.error(`Failed to resume: ${error}`)
  }
}

const handlePause = async () => {
  try {
    await pauseTask(props.task.id)
    message.info('Task paused')
    emit('update', props.task.id)
  } catch (error) {
    message.error(`Failed to pause: ${error}`)
  }
}

const handleDelete = async () => {
  try {
    await cancelTask(props.task.id)
    message.success('Task deleted')
    emit('delete', props.task.id)
  } catch (error) {
    message.error(`Failed to delete: ${error}`)
  }
}

const handleDetails = () => {
  showDetails.value = true
}

const handleMenuSelect = (key: string) => {
  showMenu.value = false
  switch (key) {
    case 'resume':
      handleResume()
      break
    case 'pause':
      handlePause()
      break
    case 'details':
      handleDetails()
      break
    case 'delete':
      handleDelete()
      break
  }
}

const openFileLocation = () => {
  message.info('Opening file location...')
  // TODO: Implement with Tauri shell plugin
}
</script>

<style scoped>
.task-item {
  background: var(--n-card-color);
  border-radius: 12px;
  padding: 16px;
  margin-bottom: 12px;
  transition: all 0.3s ease;
  border: 1px solid var(--n-border-color);
}

.task-item:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.task-main {
  display: flex;
  align-items: center;
  gap: 16px;
}

.task-icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  border-radius: 12px;
  background: var(--n-color-embedded);
}

.task-info {
  flex: 1;
  min-width: 0;
}

.task-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 8px;
}

.task-filename {
  font-weight: 600;
  font-size: 15px;
  color: var(--n-text-color);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.task-url {
  font-size: 13px;
  color: var(--n-text-color-3);
  margin-bottom: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.task-progress-container {
  margin-top: 8px;
}

.task-stats {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-top: 8px;
  font-size: 13px;
  color: var(--n-text-color-3);
}

.task-speed {
  display: flex;
  align-items: center;
  gap: 4px;
  color: var(--n-color-primary);
  font-weight: 500;
}

.task-actions {
  display: flex;
  gap: 8px;
  flex-shrink: 0;
}

.details-content {
  max-height: 400px;
  overflow-y: auto;
}

@media (max-width: 768px) {
  .task-main {
    flex-direction: column;
    align-items: flex-start;
  }
  
  .task-actions {
    width: 100%;
    justify-content: flex-end;
    margin-top: 12px;
  }
}
</style>
