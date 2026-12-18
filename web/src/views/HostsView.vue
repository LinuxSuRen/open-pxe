<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Delete, Edit, Link, Plus, Refresh, UserFilled } from '@element-plus/icons-vue'
import { deleteHost, listHosts, listLeases } from '@/api/hosts'
import type { Host, Lease } from '@/api/types'
import PageHeader from '@/components/PageHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import HostDialog from '@/components/HostDialog.vue'
import ViewToggle from '@/components/ViewToggle.vue'
import { formatTime, relativeTime } from '@/utils/format'
import { useListView } from '@/utils/listView'

const hosts = ref<Host[]>([])
const leases = ref<Lease[]>([])
const loading = ref(true)
const error = ref('')
const dialogOpen = ref(false)
const editing = ref<Host | null>(null)
const presetMac = ref('')
const presetName = ref('')
const { view, setView } = useListView('hosts')
let timer: number | undefined

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    const [hostList, leaseList] = await Promise.all([listHosts(), listLeases()])
    hosts.value = hostList
    leases.value = leaseList
    error.value = ''
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void load()
  timer = window.setInterval(() => load(true), 15000)
})

onUnmounted(() => {
  if (timer) window.clearInterval(timer)
})

function openCreate() {
  editing.value = null
  presetMac.value = ''
  presetName.value = ''
  dialogOpen.value = true
}

function openEdit(host: Host) {
  editing.value = host
  presetMac.value = ''
  presetName.value = ''
  dialogOpen.value = true
}

function bindLease(lease: Lease) {
  editing.value = null
  presetMac.value = lease.mac
  presetName.value = lease.hostname
  dialogOpen.value = true
}

async function handleDelete(host: Host) {
  try {
    await ElMessageBox.confirm(`解除「${host.name}」的绑定后，该机器下次启动会回到菜单。`, '删除主机', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }
  try {
    await deleteHost(host.id)
    ElMessage.success('主机绑定已删除')
    await load()
  } catch (err) {
    ElMessage.error((err as Error).message)
  }
}
</script>

<template>
  <div class="page">
    <PageHeader title="主机与租约" description="绑定 MAC 与启动项实现无人值守安装，并查看独立 DHCP 模式分配的地址。">
      <template #actions>
        <ViewToggle :model-value="view" @update:model-value="setView" />
        <el-button :icon="Refresh" :loading="loading" @click="load()">刷新</el-button>
        <el-button type="primary" :icon="Plus" @click="openCreate">绑定主机</el-button>
      </template>
    </PageHeader>

    <el-alert v-if="error" :title="error" type="error" show-icon :closable="false" class="page-alert" />

    <section class="card panel">
      <div class="section-title">
        <h2>已绑定主机</h2>
        <span class="muted count">{{ hosts.length }} 台</span>
      </div>

      <div v-if="hosts.length" v-show="view === 'table'" class="table-scroll">
        <el-table v-loading="loading" :data="hosts">
          <el-table-column label="主机" min-width="200">
            <template #default="{ row }">
              <div class="host-cell">
                <span class="host-avatar"><el-icon :size="15"><UserFilled /></el-icon></span>
                <div>
                  <strong>{{ row.name }}</strong>
                  <span v-if="row.note">{{ row.note }}</span>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="MAC" width="170">
            <template #default="{ row }"><span class="mono">{{ row.mac }}</span></template>
          </el-table-column>
          <el-table-column label="启动项" min-width="180">
            <template #default="{ row }">
              <el-tag v-if="row.entryName" size="small" effect="light">{{ row.entryName }}</el-tag>
              <span v-else class="muted">显示菜单</span>
            </template>
          </el-table-column>
          <el-table-column label="保留 IP" width="140">
            <template #default="{ row }"><span class="mono">{{ row.ip || '自动分配' }}</span></template>
          </el-table-column>
          <el-table-column label="状态" width="90">
            <template #default="{ row }">
              <el-tag size="small" :type="row.enabled ? 'success' : 'info'" effect="plain">
                {{ row.enabled ? '启用' : '停用' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="150" fixed="right">
            <template #default="{ row }">
              <el-button text size="small" :icon="Edit" @click="openEdit(row)">编辑</el-button>
              <el-button text size="small" type="danger" :icon="Delete" @click="handleDelete(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <div v-if="hosts.length" v-show="view === 'cards'" class="host-cards" v-loading="loading">
        <article v-for="host in hosts" :key="host.id" class="host-card">
          <div class="host-card__head">
            <div class="host-cell">
              <span class="host-avatar"><el-icon :size="15"><UserFilled /></el-icon></span>
              <div>
                <strong>{{ host.name }}</strong>
                <span class="mono">{{ host.mac }}</span>
              </div>
            </div>
            <el-tag size="small" :type="host.enabled ? 'success' : 'info'" effect="plain">
              {{ host.enabled ? '启用' : '停用' }}
            </el-tag>
          </div>
          <div class="host-card__meta">
            <span>启动项：{{ host.entryName || '显示菜单' }}</span>
            <span>保留 IP：{{ host.ip || '自动分配' }}</span>
          </div>
          <div class="host-card__foot">
            <el-button size="small" @click="openEdit(host)">编辑</el-button>
            <el-button size="small" text type="danger" @click="handleDelete(host)">删除</el-button>
          </div>
        </article>
      </div>

      <EmptyState
        v-if="!hosts.length && !loading"
        title="还没有绑定主机"
        description="绑定 MAC 后，目标机器开机时会跳过启动菜单，直接进入指定的安装项。"
      >
        <template #actions>
          <el-button type="primary" :icon="Plus" @click="openCreate">绑定一台主机</el-button>
        </template>
      </EmptyState>
    </section>

    <section class="card panel leases-panel">
      <div class="section-title">
        <h2>DHCP 租约</h2>
        <span class="muted count">{{ leases.length }} 个活跃租约</span>
      </div>
      <p class="lease-note">代理 DHCP 模式下地址由现有 DHCP 服务分配，这里可能为空；独立 DHCP 模式会记录 OpenPXE 分配的地址。</p>
      <div v-if="leases.length" class="table-scroll">
        <el-table :data="leases" size="small">
          <el-table-column label="IP 地址" width="150">
            <template #default="{ row }"><span class="mono">{{ row.ip }}</span></template>
          </el-table-column>
          <el-table-column label="MAC" width="170">
            <template #default="{ row }"><span class="mono">{{ row.mac }}</span></template>
          </el-table-column>
          <el-table-column prop="hostname" label="主机名" min-width="140">
            <template #default="{ row }">{{ row.hostname || '—' }}</template>
          </el-table-column>
          <el-table-column label="到期时间" width="150">
            <template #default="{ row }">
              <el-tooltip :content="formatTime(row.expiresAt)" placement="top">
                <span>{{ relativeTime(row.expiresAt) }}到期</span>
              </el-tooltip>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="110">
            <template #default="{ row }">
              <el-button text size="small" :icon="Link" @click="bindLease(row)">绑定</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <EmptyState v-else title="暂无活跃租约" description="客户端获取地址后会显示在这里，可直接点击绑定。" />
    </section>

    <HostDialog
      v-model="dialogOpen"
      :host="editing"
      :preset-mac="presetMac"
      :preset-name="presetName"
      @saved="load()"
    />
  </div>
</template>

<style scoped>
.page-alert {
  margin-bottom: 16px;
}

.panel {
  padding: 20px;
}

.count {
  font-family: var(--font-mono);
  font-size: 11px;
}

.host-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.host-avatar {
  display: grid;
  width: 32px;
  height: 32px;
  flex: 0 0 auto;
  place-items: center;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: #faf7f1;
  color: var(--accent);
}

.host-cell > div {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 2px;
}

.host-cell strong {
  font-size: 13.5px;
  font-weight: 600;
}

.host-cell span {
  overflow: hidden;
  color: var(--text-muted);
  font-size: 10.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.host-cards {
  display: none;
  gap: 10px;
}

.host-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 16px;
  border: 1px solid var(--line);
  border-radius: 14px;
}

.host-card__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}

.host-card__meta {
  display: flex;
  flex-direction: column;
  gap: 4px;
  color: var(--text-muted);
  font-size: 11.5px;
}

.host-card__foot {
  display: flex;
  gap: 4px;
  padding-top: 8px;
  border-top: 1px solid var(--line);
}

.leases-panel {
  margin-top: 18px;
}

.lease-note {
  margin: -4px 0 14px;
  color: var(--text-muted);
  font-size: 11.5px;
  line-height: 1.6;
}

@media (max-width: 1024px) {
  .host-cards {
    display: flex;
    flex-direction: column;
  }
}
</style>
