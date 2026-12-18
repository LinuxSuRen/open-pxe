<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Link, UploadFilled } from '@element-plus/icons-vue'
import { importImagePath, importImageURL, uploadImage } from '@/api/images'
import { formatBytes } from '@/utils/format'

const props = defineProps<{
  modelValue: boolean
}>()

const emit = defineEmits<{
  (event: 'update:modelValue', value: boolean): void
  (event: 'imported'): void
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (value: boolean) => emit('update:modelValue', value),
})

const tab = ref<'upload' | 'url' | 'path'>('upload')
const file = ref<File | null>(null)
const url = ref('')
const path = ref('')
const loading = ref(false)
const percent = ref(0)
const error = ref('')

const canSubmit = computed(() => {
  if (tab.value === 'upload') return !!file.value
  if (tab.value === 'url') return url.value.trim().length > 0
  return path.value.trim().length > 0
})

watch(visible, (open) => {
  if (open) {
    tab.value = 'upload'
    file.value = null
    url.value = ''
    path.value = ''
    percent.value = 0
    error.value = ''
  }
})

function handleFileChange(uploadFile: { raw?: File }) {
  if (uploadFile.raw) {
    file.value = uploadFile.raw
  }
}

async function submit() {
  error.value = ''
  if (!canSubmit.value) {
    error.value = '请先选择文件或填写地址'
    return
  }
  loading.value = true
  percent.value = 0
  try {
    if (tab.value === 'upload' && file.value) {
      await uploadImage(file.value, (value) => {
        percent.value = value
      })
      ElMessage.success('镜像已上传，正在解析')
    } else if (tab.value === 'url') {
      await importImageURL(url.value.trim())
      ElMessage.success('已开始下载镜像')
    } else {
      await importImagePath(path.value.trim())
      ElMessage.success('已开始解析镜像')
    }
    emit('imported')
    visible.value = false
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <el-dialog v-model="visible" title="导入装机镜像" width="580px" :close-on-click-modal="!loading" :close-on-press-escape="!loading">
    <el-tabs v-model="tab" class="import-tabs">
      <el-tab-pane label="上传 ISO" name="upload">
        <el-upload
          drag
          :auto-upload="false"
          :show-file-list="false"
          accept=".iso,application/x-iso9660-image"
          :disabled="loading"
          :on-change="handleFileChange"
        >
          <el-icon class="import-icon"><UploadFilled /></el-icon>
          <div class="upload-title">{{ file ? file.name : '拖拽 ISO 到此处，或点击选择文件' }}</div>
          <div class="upload-hint">
            {{ file ? formatBytes(file.size) : '支持 Ubuntu、Debian、Rocky 等可 PXE 安装的系统 ISO，最大 32GB' }}
          </div>
        </el-upload>
        <el-progress v-if="loading && tab === 'upload'" class="import-progress" :percentage="percent" :stroke-width="8" />
      </el-tab-pane>

      <el-tab-pane label="URL 下载" name="url">
        <el-input v-model="url" size="large" placeholder="https://mirrors.example.com/ubuntu-24.04-live-server-arm64.iso">
          <template #prefix><el-icon><Link /></el-icon></template>
        </el-input>
        <p class="pane-hint">服务器会直接下载到数据目录，适合镜像已经在公网或内网镜像站的情况。</p>
      </el-tab-pane>

      <el-tab-pane label="服务器路径" name="path">
        <el-input v-model="path" size="large" placeholder="/data/isos/ubuntu-24.04-live-server-arm64.iso" />
        <p class="pane-hint">直接读取服务器本地文件，不复制、不占用额外磁盘；适合已提前下载好的大镜像。</p>
      </el-tab-pane>
    </el-tabs>

    <el-alert v-if="error" :title="error" type="error" show-icon :closable="false" class="import-alert" />

    <template #footer>
      <el-button :disabled="loading" @click="visible = false">取消</el-button>
      <el-button type="primary" :loading="loading" :disabled="!canSubmit" @click="submit">
        {{ tab === 'upload' ? '上传并解析' : '开始导入' }}
      </el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.import-tabs :deep(.el-tabs__header) {
  margin-bottom: 20px;
}

.import-icon {
  margin-bottom: 10px;
  color: var(--accent);
  font-size: 34px;
}

.upload-title {
  color: var(--text);
  font-size: 13.5px;
  font-weight: 550;
  line-height: 1.5;
  word-break: break-all;
}

.upload-hint {
  margin-top: 6px;
  color: var(--text-muted);
  font-size: 11.5px;
  line-height: 1.6;
}

.import-progress {
  margin-top: 16px;
}

.pane-hint {
  margin: 10px 2px 0;
  color: var(--text-muted);
  font-size: 11.5px;
  line-height: 1.65;
}

.import-alert {
  margin-top: 16px;
}
</style>
