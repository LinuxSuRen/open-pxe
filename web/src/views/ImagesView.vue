<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Delete,
  DocumentAdd,
  Files,
  Refresh,
  RefreshRight,
  Upload,
} from '@element-plus/icons-vue'
import { deleteImage, listImages, reparseImage } from '@/api/images'
import type { Image } from '@/api/types'
import PageHeader from '@/components/PageHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import ViewToggle from '@/components/ViewToggle.vue'
import ImageImportDialog from '@/components/ImageImportDialog.vue'
import { useListView } from '@/utils/listView'
import { formatBytes, formatTime } from '@/utils/format'
import { archLabel, distroLabel, imageStatusLabel } from '@/utils/labels'

const router = useRouter()
const images = ref<Image[]>([])
const loading = ref(true)
const error = ref('')
const importOpen = ref(false)
const reparsing = ref<number | null>(null)
const { view, setView } = useListView('images')
let timer: number | undefined

const processing = computed(() => images.value.some((img) => ['importing', 'parsing', 'pending'].includes(img.status)))

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    images.value = await listImages()
    error.value = ''
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void load()
  timer = window.setInterval(() => {
    if (processing.value) void load(true)
  }, 3000)
})

onUnmounted(() => {
  if (timer) window.clearInterval(timer)
})

function statusType(status: string) {
  switch (status) {
    case 'ready':
      return 'success'
    case 'failed':
      return 'danger'
    case 'parsing':
    case 'importing':
      return 'warning'
    default:
      return 'info'
  }
}

async function handleReparse(image: Image) {
  reparsing.value = image.id
  try {
    await reparseImage(image.id)
    ElMessage.success('已开始重新解析')
    await load(true)
  } catch (err) {
    ElMessage.error((err as Error).message)
  } finally {
    reparsing.value = null
  }
}

async function handleDelete(image: Image) {
  try {
    await ElMessageBox.confirm(
      `删除后无法恢复，已提取的内核文件也会被清理。确定删除「${image.name}」？`,
      '删除镜像',
      { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' },
    )
  } catch {
    return
  }
  try {
    await deleteImage(image.id)
    ElMessage.success('镜像已删除')
    await load()
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}

function createEntry(image: Image) {
  void router.push({ name: 'entries', query: { image: String(image.id) } })
}
</script>

<template>
  <div class="page">
    <PageHeader title="装机镜像" description="导入系统 ISO，OpenPXE 会自动识别发行版并提取 PXE 引导所需的文件。">
      <template #actions>
        <ViewToggle :model-value="view" @update:model-value="setView" />
        <el-button :icon="Refresh" :loading="loading" @click="load()">刷新</el-button>
        <el-button type="primary" :icon="Upload" @click="importOpen = true">导入镜像</el-button>
      </template>
    </PageHeader>

    <el-alert v-if="error" :title="error" type="error" show-icon :closable="false" class="page-alert" />

    <section class="card images-card">
      <div v-if="images.length" class="table-scroll" v-show="view === 'table'">
        <el-table v-loading="loading" :data="images" size="default">
          <el-table-column label="镜像" min-width="280">
            <template #default="{ row }">
              <div class="image-cell">
                <div class="image-badge" :class="`image-badge--${row.distro}`">
                  {{ (row.distro || 'iso').slice(0, 3).toUpperCase() }}
                </div>
                <div class="image-cell__copy">
                  <strong>{{ distroLabel(row.distro, row.version) }}</strong>
                  <span class="mono">{{ row.isoName }}</span>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="架构" width="100">
            <template #default="{ row }">
              <el-tag size="small" effect="plain">{{ archLabel(row.arch) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="大小" width="110">
            <template #default="{ row }"><span class="mono">{{ formatBytes(row.isoSize) }}</span></template>
          </el-table-column>
          <el-table-column label="状态" width="150">
            <template #default="{ row }">
              <el-tooltip v-if="row.error" :content="row.error" placement="top">
                <el-tag size="small" :type="statusType(row.status)" effect="light">
                  {{ imageStatusLabel(row.status) }}
                </el-tag>
              </el-tooltip>
              <el-tag v-else size="small" :type="statusType(row.status)" effect="light">
                <el-icon v-if="row.status === 'parsing' || row.status === 'importing'" class="is-loading">
                  <RefreshRight />
                </el-icon>
                {{ imageStatusLabel(row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="导入时间" width="145">
            <template #default="{ row }"><span class="muted">{{ formatTime(row.createdAt) }}</span></template>
          </el-table-column>
          <el-table-column label="操作" width="210" fixed="right">
            <template #default="{ row }">
              <el-button
                text
                size="small"
                :icon="DocumentAdd"
                :disabled="row.status !== 'ready'"
                @click="createEntry(row)"
              >创建启动项</el-button>
              <el-button
                v-if="row.status === 'failed' || row.status === 'ready'"
                text
                size="small"
                :icon="Refresh"
                :loading="reparsing === row.id"
                @click="handleReparse(row)"
              >重解析</el-button>
              <el-button text size="small" type="danger" :icon="Delete" @click="handleDelete(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <div v-if="images.length" v-show="view === 'cards'" class="image-cards" v-loading="loading">
        <article v-for="image in images" :key="image.id" class="image-card">
          <div class="image-card__head">
            <div class="image-badge" :class="`image-badge--${image.distro}`">
              {{ (image.distro || 'iso').slice(0, 3).toUpperCase() }}
            </div>
            <div class="image-card__title">
              <strong>{{ distroLabel(image.distro, image.version) }}</strong>
              <span>{{ archLabel(image.arch) }} · {{ formatBytes(image.isoSize) }}</span>
            </div>
            <el-tag size="small" :type="statusType(image.status)" effect="light">
              {{ imageStatusLabel(image.status) }}
            </el-tag>
          </div>
          <p class="mono image-card__name">{{ image.isoName }}</p>
          <el-alert v-if="image.error" :title="image.error" type="error" :closable="false" show-icon />
          <div class="image-card__foot">
            <span>{{ formatTime(image.createdAt) }}</span>
            <div>
              <el-button size="small" :disabled="image.status !== 'ready'" @click="createEntry(image)">创建启动项</el-button>
              <el-dropdown trigger="click">
                <el-button size="small" text>更多</el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item :disabled="image.status !== 'failed' && image.status !== 'ready'" @click="handleReparse(image)">
                      重新解析
                    </el-dropdown-item>
                    <el-dropdown-item divided @click="handleDelete(image)">删除镜像</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
          </div>
        </article>
      </div>

      <EmptyState
        v-if="!images.length && !loading"
        title="还没有导入镜像"
        description="上传 ISO、从镜像站下载，或直接读取服务器上的 ISO 文件。导入后会自动提取内核与 initrd。"
      >
        <template #icon><el-icon :size="22"><Files /></el-icon></template>
        <template #actions>
          <el-button type="primary" :icon="Upload" @click="importOpen = true">导入第一个镜像</el-button>
        </template>
      </EmptyState>

      <div v-if="!images.length && loading" class="loading-block">
        <el-icon class="is-loading" :size="24"><Refresh /></el-icon>
      </div>
    </section>

    <ImageImportDialog v-model="importOpen" @imported="load()" />
  </div>
</template>

<style scoped>
.page-alert {
  margin-bottom: 16px;
}

.images-card {
  overflow: hidden;
  padding: 6px 0;
}

.image-cell {
  display: flex;
  align-items: center;
  gap: 11px;
}

.image-badge {
  display: grid;
  width: 38px;
  height: 38px;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 9px;
  background: var(--ink-900);
  color: #fff;
  font-family: var(--font-mono);
  font-size: 10px;
  letter-spacing: 0.04em;
}

.image-badge--ubuntu {
  background: #772953;
}

.image-badge--debian {
  background: #a80030;
}

.image-badge--rocky,
.image-badge--almalinux {
  background: #0b6b3a;
}

.image-badge--centos {
  background: #7a1b1b;
}

.image-cell__copy {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 3px;
}

.image-cell__copy strong {
  font-size: 13.5px;
  font-weight: 600;
}

.image-cell__copy span {
  overflow: hidden;
  color: var(--text-muted);
  font-size: 10.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.image-cards {
  display: none;
  padding: 10px 14px 14px;
  gap: 10px;
}

.image-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 16px;
  border: 1px solid var(--line);
  border-radius: 14px;
  background: var(--panel);
}

.image-card__head {
  display: flex;
  align-items: center;
  gap: 10px;
}

.image-card__title {
  display: flex;
  min-width: 0;
  flex: 1;
  flex-direction: column;
  gap: 2px;
}

.image-card__title strong {
  font-size: 14px;
}

.image-card__title span {
  color: var(--text-muted);
  font-size: 11px;
}

.image-card__name {
  overflow: hidden;
  margin: 0;
  color: var(--text-muted);
  font-size: 10.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.image-card__foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-top: 8px;
  border-top: 1px solid var(--line);
  color: var(--text-muted);
  font-size: 10.5px;
}

.loading-block {
  display: grid;
  padding: 64px;
  place-items: center;
  color: var(--text-muted);
}

@media (max-width: 1024px) {
  .image-cards {
    display: flex;
  }
}
</style>
