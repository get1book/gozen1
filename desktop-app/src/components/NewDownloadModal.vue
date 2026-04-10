<template>
  <n-modal
    v-model:show="showModal"
    preset="dialog"
    title="New Download"
    :style="{ width: '600px' }"
    :mask-closable="false"
    @positive-click="handleStart"
    positive-text="Start Download"
    negative-text="Cancel"
  >
    <n-form ref="formRef" :model="formData" :rules="formRules" label-placement="top">
      <n-form-item label="Download URL" path="url">
        <n-input
          v-model:value="formData.url"
          placeholder="https://example.com/file.zip"
          clearable
          @paste="handlePaste"
        >
          <template #prefix>
            <n-icon :component="LinkOutline" />
          </template>
        </n-input>
      </n-form-item>
      
      <n-form-item label="Filename (optional)" path="filename">
        <n-input
          v-model:value="formData.filename"
          placeholder="Leave empty to use original filename"
          clearable
        >
          <template #prefix>
            <n-icon :component="FileTrayFullOutline" />
          </template>
        </n-input>
      </n-form-item>
      
      <n-form-item label="Output Directory" path="outputDir">
        <n-input-group>
          <n-input
            v-model:value="formData.outputDir"
            placeholder="/home/user/Downloads"
            readonly
          />
          <n-button @click="selectDirectory">
            <template #icon>
              <n-icon :component="FolderOpenOutline" />
            </template>
            Browse
          </n-button>
        </n-input-group>
      </n-form-item>
      
      <n-form-item label="Concurrency (1-64 threads)" path="concurrency">
        <div class="slider-container">
          <n-slider
            v-model:value="formData.concurrency"
            :min="1"
            :max="64"
            :step="1"
            :marks="{
              1: '1',
              8: '8',
              16: '16',
              32: '32',
              64: '64'
            }"
            :tooltip="false"
          />
          <div class="slider-value">
            <n-tag :type="getConcurrencyType(formData.concurrency)" size="medium" round>
              {{ formData.concurrency }} threads
            </n-tag>
          </div>
        </div>
        <div class="slider-tips">
          <n-alert type="info" title="Recommended Settings" style="margin-top: 8px;">
            <template #icon>
              <n-icon :component="LightbulbOutline" />
            </template>
            <div>
              <div v-if="formData.concurrency <= 8">⚡ Low concurrency - Best for small files</div>
              <div v-else-if="formData.concurrency <= 16">🚀 Medium concurrency - Good for most downloads</div>
              <div v-else-if="formData.concurrency <= 32">🔥 High concurrency - Large files & fast connections</div>
              <div v-else>⚠️ Maximum concurrency - Use with caution on stable networks</div>
            </div>
          </n-alert>
        </div>
      </n-form-item>
      
      <n-form-item label="Speed Limit" path="speedLimit">
        <n-select
          v-model:value="formData.speedLimit"
          :options="speedLimitOptions"
          style="width: 100%"
        />
        <div class="speed-tips" v-if="formData.speedLimit !== '0'">
          <n-text depth="3">Current limit: {{ formData.speedLimit }}/s</n-text>
        </div>
      </n-form-item>
      
      <n-form-item label="Advanced Options">
        <n-space vertical>
          <n-checkbox v-model:checked="advancedOptions.autoStart">
            Start download immediately
          </n-checkbox>
          <n-checkbox v-model:checked="advancedOptions.notifyOnComplete">
            Notify when complete
          </n-checkbox>
          <n-checkbox v-model:checked="advancedOptions.addToQueue">
            Add to queue if another download is active
          </n-checkbox>
        </n-space>
      </n-form-item>
    </n-form>
    
    <template #action>
      <n-space justify="end">
        <n-button @click="showModal = false">Cancel</n-button>
        <n-button type="primary" @click="handleStart" :loading="isLoading">
          <template #icon>
            <n-icon :component="CloudDownloadOutline" />
          </template>
          Start Download
        </n-button>
      </n-space>
    </template>
  </n-modal>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { NIcon, NButton, NInput, NInputGroup, NForm, NFormItem, NSlider, NTag, NSelect, NCheckbox, NSpace, NAlert, NText, useMessage } from 'naive-ui'
import {
  LinkOutline,
  FileTrayFullOutline,
  FolderOpenOutline,
  BulbOutline as LightbulbOutline,
  CloudDownloadOutline
} from '@vicons/ionicons5'
import { open } from '@tauri-apps/plugin-dialog'

interface FormData {
  url: string
  filename: string
  outputDir: string
  concurrency: number
  speedLimit: string
}

interface AdvancedOptions {
  autoStart: boolean
  notifyOnComplete: boolean
  addToQueue: boolean
}

interface Props {
  defaultUrl?: string
  defaultOutputDir?: string
}

const props = defineProps<Props>()
const emit = defineEmits(['start', 'close'])

const message = useMessage()

const showModal = ref(true)
const isLoading = ref(false)
const formRef = ref(null)

const formData = reactive<FormData>({
  url: props.defaultUrl || '',
  filename: '',
  outputDir: props.defaultOutputDir || '',
  concurrency: 16,
  speedLimit: '0'
})

const advancedOptions = reactive<AdvancedOptions>({
  autoStart: true,
  notifyOnComplete: true,
  addToQueue: false
})

const formRules = {
  url: {
    required: true,
    message: 'Please enter a URL',
    trigger: ['blur', 'input']
  }
}

const speedLimitOptions = [
  { label: '∞ Unlimited', value: '0' },
  { label: '🐢 500 KB/s', value: '500K' },
  { label: '🚶 1 MB/s', value: '1M' },
  { label: '🏃 5 MB/s', value: '5M' },
  { label: '🚗 10 MB/s', value: '10M' },
  { label: '✈️ 50 MB/s', value: '50M' },
  { label: '🚀 100 MB/s', value: '100M' }
]

const getConcurrencyType = (value: number) => {
  if (value <= 8) return 'success'
  if (value <= 16) return 'info'
  if (value <= 32) return 'warning'
  return 'error'
}

const handlePaste = async () => {
  // Auto-extract filename from URL
  setTimeout(() => {
    if (!formData.filename && formData.url) {
      try {
        const urlObj = new URL(formData.url)
        const pathname = urlObj.pathname
        const filename = pathname.substring(pathname.lastIndexOf('/') + 1)
        if (filename) {
          formData.filename = decodeURIComponent(filename)
        }
      } catch (e) {
        // Ignore invalid URLs
      }
    }
  }, 100)
}

const selectDirectory = async () => {
  try {
    const selected = await open({
      directory: true,
      multiple: false,
      title: 'Select Output Directory'
    })
    if (selected) {
      formData.outputDir = Array.isArray(selected) ? selected[0] : selected
    }
  } catch (error) {
    message.error('Failed to select directory')
  }
}

const handleStart = async () => {
  if (!formData.url) {
    message.error('Please enter a URL')
    return
  }
  
  // Validate URL format
  try {
    new URL(formData.url)
  } catch (e) {
    message.error('Invalid URL format')
    return
  }
  
  isLoading.value = true
  
  try {
    emit('start', {
      ...formData,
      advancedOptions
    })
    showModal.value = false
    emit('close')
  } catch (error) {
    message.error(`Failed to start download: ${error}`)
  } finally {
    isLoading.value = false
  }
}

watch(() => showModal.value, (newVal) => {
  if (!newVal) {
    emit('close')
  }
})
</script>

<style scoped>
.slider-container {
  width: 100%;
}

.slider-value {
  margin-top: 12px;
  display: flex;
  justify-content: center;
}

.slider-tips {
  margin-top: 12px;
}

.speed-tips {
  margin-top: 8px;
  font-size: 13px;
}

:deep(.n-form-item-feedback-wrapper) {
  min-height: 0;
}

:deep(.n-slider-mark) {
  font-size: 12px;
}
</style>
