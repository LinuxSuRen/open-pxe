<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Delete, Edit, Plus, Refresh, View } from '@element-plus/icons-vue'
import { deleteEntry, listEntries, previewScript, updateEntry } from '@/api/entries'
import type { Entry, EntryPayload } from '@/api/types'
import PageHeader from '@/components/PageHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import EntryDialog from '@/components/EntryDialog.vue'
import ViewToggle from '@/components/ViewToggle.vue'
import CopyButton from '@/components/CopyButton.vue'
import { useListView } from '@/utils/listView'
import { archLabel } from '@/utils/labels'

const route = useRoute()
const router = useRouter()
const entries = ref<Entry[]>([])
const loading = ref(true)
const error = ref('')
const dialogOpen = ref(false)
const editing = ref<Entry | null>(null)
const presetImageId = ref<number | null>(null)
const previewOpen = ref(false)
const previewArch = ref('any')
const previewText = ref('')
const previewLoading = ref(false)
const { view, setView } = useListView('entries')

const previewTitle = computed(() => `iPXE 菜单预览${previewArch.value === 'any' ? '' : ` · ${archLabel(previewArch.value)}`}`)

async function load() {
  loading.value = true
  try {
    entries.value = await listEntries()
    error.value = ''
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  await load()
  const imageId = Number(route.query.image)
  if (Number.isInteger(imageId) && imageId > 0) {
    presetImageId.value = imageId
    editing.value = null
    dialogOpen.value = true
    void router.replace({ name: 'entries' })
  }
})

function openCreate() {
  editing.value = null
  presetImageId.value = null
  dialogOpen.value = true
}

function openEdit(entry: Entry) {
  editing.value = entry
  presetImageId.value = null
  dialogOpen.value = true
}

function payloadFrom(entry: Entry, enabled = entry.enabled): EntryPayload {
  return {
    name: entry.name,
    kind: entry.kind,
    image_id: entry.imageId,
    kernel_url: entry.kernelUrl,
    initrd_url: entry.initrdUrl,
    cmdline: entry.cmdline,
    arch: entry.arch,
    autoinstall: entry.autoinstall,
    autoinstall_password: '',
    autoinstall_username: entry.autoinstallUsername,
    autoinstall_ssh_key: entry.autoinstallSshKey,
    autoinstall_hostname: entry.autoinstallHostname,
    autoinstall_mirror: entry.autoinstallMirror,
    enabled,
    is_default: entry.isDefault,
  }
}

async function toggleEnabled(entry: Entry) {
  try {
    await updateEntry(entry.id, payloadFrom(entry, !entry.enabled))
    entry.enabled = !entry.enabled
    ElMessage.success(entry.enabled ? '启动项已启用' : '启动项已隐藏')
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}

async function handleDelete(entry: Entry) {
  try {
    await ElMessageBox.confirm(`删除「${entry.name}」后，绑定该启动项的主机会回退到菜单。`, '删除启动项', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }
  try {
    await deleteEntry(entry.id)
    ElMessage.success('启动项已删除')
    await load()
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}

async function openPreview() {
  previewOpen.value = true
  await loadPreview()
}

async function loadPreview() {
  previewLoading.value = true
  try {
    previewText.value = await previewScript(previewArch.value)
  } catch (err) {
    previewText.value = `# 生成预览失败：${(err as Error).message}`
  } finally {
    previewLoading.value = false
  }
}
</script>

<template>
  <div class="page">
    <PageHeader title="启动菜单" description="发布给客户端的 iPXE 启动项。菜单按客户端架构过滤，默认项在超时后自动进入。">
      <template #actions>
        <ViewToggle :model-value="view" @update:model-value="setView" />
        <el-button :icon="View" @click="openPreview">预览脚本</el-button>
        <el-button :icon="Refresh" :loading="loading" @click="load">刷新</el-button>
        <el-button type="primary" :icon="Plus" @click="openCreate">新建启动项</el-button>
      </template>
    </PageHeader>

    <el-alert v-if="error" :title="error" type="error" show-icon :closable="false" class="page-alert" />

    <section class="card entries-card">
      <div v-if="entries.length" v-show="view === 'table'" class="table-scroll">
        <el-table v-loading="loading" :data="entries">
          <el-table-column label="启动项" min-width="250">
            <template #default="{ row }">
              <div class="entry-name">
                <strong>{{ row.name }}</strong>
                <span>
                  <template v-if="row.kind === 'image'">{{ row.imageName || '镜像启动' }}</template>
                  <template v-else>自定义内核</template>
                </span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="架构" width="95">
            <template #default="{ row }">
              <el-tag size="small" effect="plain">{{ archLabel(row.arch) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="模式" width="150">
            <template #default="{ row }">
              <el-tag v-if="row.autoinstall" size="small" type="success" effect="light">自动安装</el-tag>
              <el-tag v-else size="small" type="info" effect="plain">手动安装</el-tag>
              <el-tag v-if="row.isDefault" size="small" type="warning" effect="light" class="tag-gap">默认</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="100">
            <template #default="{ row }">
              <el-switch :model-value="row.enabled" size="small" @click.prevent="toggleEnabled(row)" />
            </template>
          </el-table-column>
          <el-table-column label="内核参数" min-width="180" show-overflow-tooltip>
            <template #default="{ row }"><span class="mono muted">{{ row.cmdline || '—' }}</span></template>
          </el-table-column>
          <el-table-column label="操作" width="170" fixed="right">
            <template #default="{ row }">
              <el-button text size="small" :icon="Edit" @click="openEdit(row)">编辑</el-button>
              <el-button text size="small" type="danger" :icon="Delete" @click="handleDelete(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <div v-if="entries.length" v-show="view === 'cards'" class="entry-cards" v-loading="loading">
        <article v-for="entry in entries" :key="entry.id" class="entry-card">
          <div class="entry-card__head">
            <div class="entry-name">
              <strong>{{ entry.name }}</strong>
              <span>{{ entry.kind === 'image' ? entry.imageName || '镜像启动' : '自定义内核' }}</span>
            </div>
            <el-tag size="small" effect="plain">{{ archLabel(entry.arch) }}</el-tag>
          </div>
          <div class="entry-card__tags">
            <el-tag v-if="entry.autoinstall" size="small" type="success" effect="light">自动安装</el-tag>
            <el-tag v-else size="small" type="info" effect="plain">手动安装</el-tag>
            <el-tag v-if="entry.isDefault" size="small" type="warning" effect="light">默认</el-tag>
            <el-tag v-if="!entry.enabled" size="small" type="info" effect="plain">已隐藏</el-tag>
          </div>
          <div class="entry-card__foot">
            <el-button size="small" @click="openEdit(entry)">编辑</el-button>
            <el-button size="small" text @click="toggleEnabled(entry)">{{ entry.enabled ? '隐藏' : '启用' }}</el-button>
            <el-button size="small" text type="danger" @click="handleDelete(entry)">删除</el-button>
          </div>
        </article>
      </div>

      <EmptyState
        v-if="!entries.length && !loading"
        title="还没有启动项"
        description="从已就绪的镜像创建启动项，或使用自定义内核地址接入其他系统。创建后 iPXE 菜单会立即更新。"
      >
        <template #actions>
          <el-button type="primary" :icon="Plus" @click="openCreate">新建启动项</el-button>
        </template>
      </EmptyState>
    </section>

    <EntryDialog
      v-model="dialogOpen"
      :entry="editing"
      :preset-image-id="presetImageId"
      @saved="load"
    />

    <el-dialog v-model="previewOpen" :title="previewTitle" width="760px">
      <div class="preview-toolbar">
        <el-select v-model="previewArch" size="small" @change="loadPreview">
          <el-option value="any" label="通用" />
          <el-option value="arm64" label="ARM64" />
          <el-option value="amd64" label="x86_64" />
        </el-select>
        <CopyButton :text="previewText" label="复制脚本" />
      </div>
      <pre v-loading="previewLoading" class="script-preview">{{ previewText }}</pre>
    </el-dialog>
  </div>
</template>

<style scoped>
.page-alert {
  margin-bottom: 16px;
}

.entries-card {
  overflow: hidden;
  padding: 6px 0;
}

.entry-name {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 3px;
}

.entry-name strong {
  font-size: 13.5px;
  font-weight: 600;
}

.entry-name span {
  overflow: hidden;
  color: var(--text-muted);
  font-size: 10.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tag-gap {
  margin-left: 5px;
}

.entry-cards {
  display: none;
  padding: 10px 14px 14px;
  gap: 10px;
}

.entry-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 16px;
  border: 1px solid var(--line);
  border-radius: 14px;
  background: var(--panel);
}

.entry-card__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}

.entry-card__tags {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.entry-card__foot {
  display: flex;
  gap: 4px;
  padding-top: 8px;
  border-top: 1px solid var(--line);
}

.preview-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 10px;
}

.script-preview {
  max-height: 60vh;
  margin: 0;
  padding: 16px;
  overflow: auto;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--ink-900);
  color: #e2e8f0;
  font-size: 12px;
  line-height: 1.7;
  white-space: pre-wrap;
  word-break: break-word;
}

@media (max-width: 1024px) {
  .entry-cards {
    display: flex;
  }
}
</style>
