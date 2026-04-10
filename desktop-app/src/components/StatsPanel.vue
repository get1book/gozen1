<template>
  <div class="stats-panel">
    <n-grid :cols="4" :x-gap="16" :y-gap="16">
      <n-grid-item>
        <n-card :bordered="false" class="stat-card">
          <div class="stat-icon total">
            <n-icon :component="CloudDownloadOutline" />
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ totalTasks }}</div>
            <div class="stat-label">Total Tasks</div>
          </div>
        </n-card>
      </n-grid-item>
      
      <n-grid-item>
        <n-card :bordered="false" class="stat-card">
          <div class="stat-icon downloading">
            <n-icon :component="TimeOutline" />
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ activeTasks }}</div>
            <div class="stat-label">Active</div>
          </div>
        </n-card>
      </n-grid-item>
      
      <n-grid-item>
        <n-card :bordered="false" class="stat-card">
          <div class="stat-icon completed">
            <n-icon :component="CheckCircleOutline" />
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ completedTasks }}</div>
            <div class="stat-label">Completed</div>
          </div>
        </n-card>
      </n-grid-item>
      
      <n-grid-item>
        <n-card :bordered="false" class="stat-card">
          <div class="stat-icon speed">
            <n-icon :component="SpeedOutline" />
          </div>
          <div class="stat-content">
            <div class="stat-value">{{ totalSpeed }}</div>
            <div class="stat-label">Total Speed</div>
          </div>
        </n-card>
      </n-grid-item>
    </n-grid>
    
    <!-- Speed Chart -->
    <n-card title="Download Speed History" :bordered="false" class="chart-card">
      <div class="chart-container">
        <canvas ref="speedChartRef" height="200"></canvas>
      </div>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { NIcon, NCard, NGrid, NGridItem } from 'naive-ui'
import {
  CloudDownloadOutline,
  TimeOutline,
  CheckmarkCircleOutline as CheckCircleOutline,
  FlashOutline as SpeedOutline
} from '@vicons/ionicons5'
import type { DownloadTask } from '../stores/download'

interface Props {
  tasks: DownloadTask[]
}

const props = defineProps<Props>()

const speedChartRef = ref<HTMLCanvasElement | null>(null)
const speedHistory = ref<number[]>([])
const maxHistoryLength = 60

const totalTasks = computed(() => props.tasks.length)
const activeTasks = computed(() => 
  props.tasks.filter(t => t.status === 'downloading' || t.status === 'queued').length
)
const completedTasks = computed(() => 
  props.tasks.filter(t => t.status === 'completed').length
)

const totalSpeed = computed(() => {
  const active = props.tasks.filter(t => t.status === 'downloading')
  const totalBytes = active.reduce((sum, t) => {
    const speedStr = t.speed || '0 MB/s'
    const match = speedStr.match(/([\d.]+)\s*(KB|MB|GB)/)
    if (!match) return sum
    
    const value = parseFloat(match[1])
    const unit = match[2]
    
    if (unit === 'GB') return sum + value * 1024 * 1024
    if (unit === 'MB') return sum + value * 1024
    if (unit === 'KB') return sum + value
    return sum + value / 1024
  }, 0)
  
  if (totalBytes >= 1024 * 1024) {
    return `${(totalBytes / (1024 * 1024)).toFixed(1)} MB/s`
  } else if (totalBytes >= 1024) {
    return `${(totalBytes / 1024).toFixed(1)} KB/s`
  }
  return `${totalBytes.toFixed(0)} B/s`
})

// Simple chart rendering
const renderChart = () => {
  if (!speedChartRef.value) return
  
  const canvas = speedChartRef.value
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  
  const width = canvas.width = canvas.offsetWidth
  const height = canvas.height = canvas.offsetHeight
  
  ctx.clearRect(0, 0, width, height)
  
  if (speedHistory.value.length < 2) return
  
  const maxValue = Math.max(...speedHistory.value, 1)
  const stepX = width / (maxHistoryLength - 1)
  
  // Draw grid
  ctx.strokeStyle = 'rgba(128, 128, 128, 0.2)'
  ctx.lineWidth = 1
  for (let i = 0; i <= 4; i++) {
    const y = (height / 4) * i
    ctx.beginPath()
    ctx.moveTo(0, y)
    ctx.lineTo(width, y)
    ctx.stroke()
  }
  
  // Draw line
  ctx.strokeStyle = '#18a058'
  ctx.lineWidth = 2
  ctx.beginPath()
  
  speedHistory.value.forEach((value, index) => {
    const x = index * stepX
    const y = height - (value / maxValue) * height * 0.8
    
    if (index === 0) {
      ctx.moveTo(x, y)
    } else {
      ctx.lineTo(x, y)
    }
  })
  
  ctx.stroke()
  
  // Fill area under line
  ctx.lineTo((speedHistory.value.length - 1) * stepX, height)
  ctx.lineTo(0, height)
  ctx.closePath()
  ctx.fillStyle = 'rgba(24, 160, 88, 0.1)'
  ctx.fill()
}

// Update speed history periodically
onMounted(() => {
  const interval = setInterval(() => {
    const currentSpeed = parseFloat(totalSpeed.value) || 0
    speedHistory.value.push(currentSpeed)
    
    if (speedHistory.value.length > maxHistoryLength) {
      speedHistory.value.shift()
    }
    
    renderChart()
  }, 1000)
  
  return () => clearInterval(interval)
})

watch(() => props.tasks.length, () => {
  renderChart()
})
</script>

<style scoped>
.stats-panel {
  margin-bottom: 24px;
}

.stat-card {
  display: flex;
  align-items: center;
  gap: 16px;
  transition: all 0.3s ease;
  cursor: pointer;
}

.stat-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.2);
}

.stat-icon {
  width: 56px;
  height: 56px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28px;
}

.stat-icon.total {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
}

.stat-icon.downloading {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
  color: white;
}

.stat-icon.completed {
  background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
  color: white;
}

.stat-icon.speed {
  background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%);
  color: white;
}

.stat-content {
  flex: 1;
}

.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: var(--n-text-color);
  line-height: 1.2;
}

.stat-label {
  font-size: 13px;
  color: var(--n-text-color-3);
  margin-top: 4px;
}

.chart-card {
  margin-top: 16px;
}

.chart-container {
  position: relative;
  width: 100%;
  height: 200px;
}

canvas {
  width: 100% !important;
  height: 100% !important;
}

@media (max-width: 768px) {
  .stat-value {
    font-size: 24px;
  }
  
  .stat-icon {
    width: 48px;
    height: 48px;
    font-size: 24px;
  }
}
</style>
