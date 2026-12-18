<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { Clock, Refresh, Tickets } from '@element-plus/icons-vue'
import { listEvents } from '@/api/events'
import { getLogs } from '@/api/system'
import type { BootEvent } from '@/api/types'
import PageHeader from '@/components/PageHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import ViewToggle from '@/components/ViewToggle.vue'
import { eventLabel, eventTagType } from '@/utils/labels'
import { formatTime, relativeTime } from '@/utils/format'
import { useListView } from '@/utils/listView'

const events = ref<BootEvent[]>([])
const loading = ref(true)
const error = ref('')
const autoRefresh = ref(true)
const filter = ref('all')
const { view, setView } = useListView('events')
const logsOpen = ref(false)
const logs = ref<string[]>([])
const logsLoading = ref(false)
let timer: number | undefined

const filtered = computed(() =>
  filter.value === 'all' ? events.value : events.value.filter((event) => event.event === filter.value),
)

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    events.value = await listEvents(200)
    error.value = ''
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

async function loadLogs() {
  logsLoading.value = true
  try {
    logs.value = await getLogs(300)
  } catch (err) {
    logs.value = [`读取日志失败：${(err as Error).message}`]
  } finally {
    logsLoading.value = false
  }
}

function toggleAutoRefresh() {
  if (timer) {
    window.clearInterval(timer)
    timer = undefined
  }
  if (autoRefresh.value) {
    timer = window.setInterval(() => load(true), 10000)
  }
}

onMounted(() => {
  void load()
  timer = window.setInterval(() => load(true), 10000)
})

onUnmounted(() => {
  if (timer) window.clearInterval(timer)
})
</script>

<template>
  <div class="page">
    <PageHeader title="启动记录" description="客户端从 DHCP 到内核、ISO 与自动安装配置的请求时间线，用于排障与审计。">
      <template #actions>
        <ViewToggle :model-value="view" @update:model-value="setView" />
        <el-switch v-model="autoRefresh" inline-prompt active-text="自动" inactive-text="手动" @change="toggleAutoRefresh" />
        <el-button :icon="Refresh" :loading="loading" @click="load()">刷新</el-button>
      </template>
    </PageHeader>

    <el-alert v-if="error" :title="error" type="error" show-icon :closable="false" class="page-alert" />

    <section class="card panel">
      <div class="event-toolbar">
        <el-select v-model="filter" size="small" class="filter">
          <el-option value="all" label="全部事件" />
          <el-option value="menu" label="进入菜单" />
          <el-option value="kernel" label="加载内核" />
          <el-option value="initrd" label="加载 initrd" />
          <el-option value="iso" label="下载 ISO" />
          <el-option value="autoinstall" label="自动安装配置" />
        </el-select>
        <span class="muted">{{ filtered.length }} 条记录</span>
      </div>

      <div v-if="filtered.length" v-show="view === 'table'" class="table-scroll">
        <el-table v-loading="loading" :data="filtered">
          <el-table-column label="时间" width="135">
            <template #default="{ row }">
              <el-tooltip :content="formatTime(row.createdAt)" placement="top">
                <span>{{ relativeTime(row.createdAt) }}</span>
              </el-tooltip>
            </template>
          </el-table-column>
          <el-table-column label="客户端 IP" width="145">
            <template #default="{ row }"><span class="mono">{{ row.ip || '—' }}</span></template>
          </el-table-column>
          <el-table-column label="MAC" width="165">
            <template #default="{ row }"><span class="mono">{{ row.mac || '—' }}</span></template>
          </el-table-column>
          <el-table-column label="架构" width="90">
            <template #default="{ row }"><span>{{ row.arch || '—' }}</span></template>
          </el-table-column>
          <el-table-column label="事件" width="130">
            <template #default="{ row }">
              <el-tag size="small" :type="eventTagType(row.event)" effect="light">{{ eventLabel(row.event) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="detail" label="详情" min-width="180" show-overflow-tooltip />
          <el-table-column label="时间" width="150">
            <template #default="{ row }"><span class="muted">{{ formatTime(row.createdAt) }}</span></template>
          </el-table-column>
        </el-table>
      </div>

      <div v-if="filtered.length" v-show="view === 'cards'" class="event-cards" v-loading="loading">
        <article v-for="event in filtered" :key="event.id" class="event-card">
          <div class="event-card__head">
            <el-tag size="small" :type="eventTagType(event.event)" effect="light">{{ eventLabel(event.event) }}</el-tag>
            <span class="muted">{{ relativeTime(event.createdAt) }}</span>
          </div>
          <strong>{{ event.detail || '—' }}</strong>
          <div class="event-card__meta mono">
            <span>{{ event.ip || '—' }}</span>
            <span>{{ event.mac || 'MAC 未知' }}</span>
            <span>{{ event.arch || '架构未知' }}</span>
          </div>
        </article>
      </div>

      <EmptyState
        v-if="!filtered.length && !loading"
        title="暂无启动记录"
        description="客户端通过 PXE 请求启动菜单、内核或自动安装配置后，会在这里留下记录。"
      >
        <template #icon><el-icon :size="22"><Tickets /></el-icon></template>
      </EmptyState>
    </section>

    <section class="card panel logs-panel">
      <div class="section-title">
        <h2>服务端日志</h2>
        <div class="log-actions">
          <el-button size="small" :icon="Refresh" :loading="logsLoading" @click="loadLogs">刷新日志</el-button>
          <el-button size="small" text @click="logsOpen = !logsOpen">{{ logsOpen ? '收起' : '展开' }}</el-button>
        </div>
      </div>
      <p class="log-hint">包含 DHCP、TFTP、HTTP 引导与镜像解析的关键事件，技术细节只保留在这里。</p>
      <div v-if="logsOpen">
        <pre v-loading="logsLoading" class="log-view">{{ logs.length ? logs.join('\n') : '暂无日志，点击右上角刷新。' }}</pre>
      </div>
      <div v-else class="log-collapsed">
        <el-icon :size="15"><Clock /></el-icon>
        <span>日志已收起，展开后查看最近 300 行。</span>
      </div>
    </section>
  </div>
</template>

<style scoped>
.page-alert {
  margin-bottom: 16px;
}

.panel {
  padding: 20px;
}

.event-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

.filter {
  width: 170px;
}

.event-cards {
  display: none;
  gap: 10px;
}

.event-card {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 14px;
  border: 1px solid var(--line);
  border-radius: 13px;
}

.event-card__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.event-card strong {
  font-size: 13px;
  font-weight: 550;
  word-break: break-word;
}

.event-card__meta {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  color: var(--text-muted);
  font-size: 10px;
}

.logs-panel {
  margin-top: 18px;
}

.log-actions {
  display: flex;
  align-items: center;
  gap: 4px;
}

.log-hint {
  margin: -4px 0 12px;
  color: var(--text-muted);
  font-size: 11.5px;
}

.log-view {
  max-height: 380px;
  margin: 0;
  padding: 14px;
  overflow: auto;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--ink-900);
  color: #cbd5e1;
  font-size: 11px;
  line-height: 1.75;
  white-space: pre-wrap;
  word-break: break-word;
}

.log-collapsed {
  display: flex;
  align-items: center;
  gap: 7px;
  color: var(--text-muted);
  font-size: 11.5px;
}

@media (max-width: 1024px) {
  .event-cards {
    display: flex;
    flex-direction: column;
  }
}
</style>
