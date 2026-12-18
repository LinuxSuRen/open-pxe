<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  ArrowRight,
  CircleCheck,
  Clock,
  Connection,
  Files,
  Monitor,
  Refresh,
  Setting,
  Upload,
} from '@element-plus/icons-vue'
import { getOverview } from '@/api/system'
import type { Overview } from '@/api/types'
import PageHeader from '@/components/PageHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import CopyButton from '@/components/CopyButton.vue'
import { eventLabel, eventTagType, modeLabel } from '@/utils/labels'
import { formatTime, formatUptime, relativeTime } from '@/utils/format'

const router = useRouter()
const data = ref<Overview | null>(null)
const loading = ref(true)
const error = ref('')
let timer: number | undefined

const running = computed(() => !!data.value?.status.dhcp.running && !!data.value?.status.tftp.running)
const statusTone = computed(() => (running.value ? 'ready' : data.value?.status.dhcp.error ? 'error' : 'idle'))
const statusTitle = computed(() => {
  if (running.value) return '网络装机服务正在运行'
  if (data.value?.status.dhcp.error) return 'PXE 服务启动异常'
  if (data.value?.setupComplete) return 'PXE 服务尚未启动'
  return '先完成装机网络配置'
})
const statusHint = computed(() => {
  if (running.value) return '把客户端设为网络启动，在同一二层网络内即可进入 iPXE 菜单。'
  if (!data.value?.setupComplete) return '选择有线网卡与 DHCP 模式，保存后服务会自动启动。'
  return '打开系统设置，检查错误信息后重新保存并应用。'
})

const steps = computed(() => [
  {
    index: '01',
    title: '导入系统镜像',
    desc: '上传 ISO 或从 URL 下载，自动提取内核与 initrd。',
    done: (data.value?.counts.images ?? 0) > 0,
    to: 'images',
  },
  {
    index: '02',
    title: '配置启动菜单',
    desc: '发布手动安装或自动安装启动项，设置默认项。',
    done: (data.value?.counts.entries ?? 0) > 0,
    to: 'entries',
  },
  {
    index: '03',
    title: '客户端网络启动',
    desc: '绑定主机 MAC 后可跳过菜单，直接无人值守安装。',
    done: running.value && (data.value?.counts.entries ?? 0) > 0,
    to: 'hosts',
  },
])

const statCards = computed(() => [
  { label: '装机镜像', value: data.value?.counts.images ?? 0, suffix: '个', icon: Files, to: 'images' },
  { label: '启动项', value: data.value?.counts.entries ?? 0, suffix: '条', icon: Connection, to: 'entries' },
  { label: '绑定主机', value: data.value?.counts.hosts ?? 0, suffix: '台', icon: Monitor, to: 'hosts' },
  { label: '活跃租约', value: data.value?.counts.leases ?? 0, suffix: '个', icon: Clock, to: 'hosts' },
])

async function refresh(silent = false) {
  if (!silent) loading.value = true
  try {
    data.value = await getOverview()
    error.value = ''
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void refresh()
  timer = window.setInterval(() => refresh(true), 10000)
})

onUnmounted(() => {
  if (timer) window.clearInterval(timer)
})
</script>

<template>
  <div class="page">
    <PageHeader title="总览" description="装机网络的运行状态、最近启动记录与下一步操作。">
      <template #actions>
        <el-button :icon="Refresh" :loading="loading" @click="refresh()">刷新</el-button>
        <el-button type="primary" :icon="Upload" @click="router.push({ name: 'images' })">导入镜像</el-button>
      </template>
    </PageHeader>

    <el-alert
      v-if="error"
      class="overview__alert"
      :title="error"
      type="error"
      show-icon
      :closable="false"
    />

    <section class="hero" :class="`hero--${statusTone}`">
      <div class="hero__main">
        <div class="hero__eyebrow">
          <span class="signal" />
          OPENPXE / PXE CONTROL PLANE
        </div>
        <h1>{{ statusTitle }}</h1>
        <p>{{ statusHint }}</p>
        <div class="hero__meta">
          <div>
            <span>装机网卡</span>
            <strong>{{ data?.status.settings.interface || '未配置' }}</strong>
          </div>
          <div>
            <span>服务地址</span>
            <strong class="mono">{{ data?.status.baseUrl || '未配置' }}</strong>
          </div>
          <div>
            <span>DHCP 模式</span>
            <strong>{{ modeLabel(data?.status.settings.dhcpMode ?? 'proxy') }}</strong>
          </div>
          <div>
            <span>运行时长</span>
            <strong>{{ formatUptime(data?.status.uptimeSec ?? 0) }}</strong>
          </div>
        </div>
        <div class="hero__actions">
          <el-button type="primary" @click="router.push({ name: data?.setupComplete ? 'entries' : 'settings' })">
            {{ data?.setupComplete ? '管理启动菜单' : '配置装机网络' }}
            <el-icon class="el-icon--right"><ArrowRight /></el-icon>
          </el-button>
          <CopyButton v-if="data?.status.baseUrl" :text="data.status.baseUrl" label="复制服务地址" />
        </div>
      </div>
      <div class="hero__steps">
        <div class="hero__steps-title">
          <span>QUICK START</span>
          <span>{{ steps.filter((s) => s.done).length }} / 3</span>
        </div>
        <button
          v-for="step in steps"
          :key="step.index"
          type="button"
          class="step"
          :class="{ 'step--done': step.done }"
          @click="router.push({ name: step.to })"
        >
          <span class="step__index">{{ step.index }}</span>
          <span class="step__copy">
            <strong>{{ step.title }}</strong>
            <small>{{ step.desc }}</small>
          </span>
          <el-icon class="step__check"><CircleCheck v-if="step.done" /><ArrowRight v-else /></el-icon>
        </button>
      </div>
    </section>

    <section class="stats">
      <router-link v-for="card in statCards" :key="card.label" :to="{ name: card.to }" class="stat">
        <el-icon class="stat__icon" :size="18"><component :is="card.icon" /></el-icon>
        <span class="stat__label">{{ card.label }}</span>
        <span class="stat__value">{{ card.value }}<small>{{ card.suffix }}</small></span>
      </router-link>
    </section>

    <div class="overview-grid">
      <section class="card panel">
        <div class="section-title">
          <h2>最近启动</h2>
          <router-link :to="{ name: 'events' }" class="more-link">查看全部 <ArrowRight /></router-link>
        </div>
        <div v-if="(data?.recentEvents ?? []).length" class="table-scroll">
          <el-table :data="data?.recentEvents ?? []" size="small">
            <el-table-column label="时间" width="128">
              <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
            </el-table-column>
            <el-table-column prop="ip" label="客户端 IP" width="140">
              <template #default="{ row }"><span class="mono">{{ row.ip || '—' }}</span></template>
            </el-table-column>
            <el-table-column prop="mac" label="MAC" width="160">
              <template #default="{ row }"><span class="mono">{{ row.mac || '—' }}</span></template>
            </el-table-column>
            <el-table-column label="事件" width="120">
              <template #default="{ row }">
                <el-tag size="small" :type="eventTagType(row.event)" effect="light">
                  {{ eventLabel(row.event) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="detail" label="详情" min-width="160" show-overflow-tooltip />
          </el-table>
        </div>
        <EmptyState
          v-else
          title="还没有客户端启动"
          description="客户端完成 DHCP 并请求 iPXE 菜单后，这里会出现启动时间线。"
        />
      </section>

      <section class="card panel">
        <div class="section-title">
          <h2>DHCP 租约</h2>
          <router-link :to="{ name: 'hosts' }" class="more-link">主机管理 <ArrowRight /></router-link>
        </div>
        <div v-if="(data?.recentLeases ?? []).length" class="lease-list">
          <div v-for="lease in (data?.recentLeases ?? [])" :key="lease.mac" class="lease">
            <div>
              <strong class="mono">{{ lease.ip }}</strong>
              <span class="mono lease__mac">{{ lease.mac }}</span>
            </div>
            <span class="lease__time">{{ relativeTime(lease.expiresAt) }}到期</span>
          </div>
        </div>
        <EmptyState
          v-else
          title="暂无活跃租约"
          description="独立 DHCP 模式下，客户端获取地址后会显示在这里。"
        />
      </section>
    </div>

    <section class="card panel service-panel">
      <div class="section-title">
        <h2>服务状态</h2>
        <router-link :to="{ name: 'settings' }" class="more-link">系统设置 <Setting /></router-link>
      </div>
      <div class="service-grid">
        <div class="service">
          <span class="service__name">DHCP</span>
          <span class="service__state" :class="{ 'is-on': data?.status.dhcp.running }">
            {{ data?.status.dhcp.running ? '运行中' : '未启动' }}
          </span>
          <span class="service__addr mono">{{ data?.status.dhcp.address || '0.0.0.0:67' }}</span>
          <small v-if="data?.status.dhcp.error" class="service__error">{{ data.status.dhcp.error }}</small>
        </div>
        <div class="service">
          <span class="service__name">TFTP</span>
          <span class="service__state" :class="{ 'is-on': data?.status.tftp.running }">
            {{ data?.status.tftp.running ? '运行中' : '未启动' }}
          </span>
          <span class="service__addr mono">{{ data?.status.tftp.address || '—:69' }}</span>
          <small v-if="data?.status.tftp.error" class="service__error">{{ data.status.tftp.error }}</small>
        </div>
        <div class="service">
          <span class="service__name">HTTP</span>
          <span class="service__state is-on">运行中</span>
          <span class="service__addr mono">{{ data?.status.http.address || '—' }}</span>
          <small class="muted">引导文件与自动安装配置</small>
        </div>
        <div class="service">
          <span class="service__name">iPXE</span>
          <span class="service__state is-on">已内置</span>
          <span class="service__addr mono">UEFI + BIOS</span>
          <small class="muted">ARM64 / x86_64</small>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.overview__alert {
  margin-bottom: 18px;
}

.hero {
  display: grid;
  overflow: hidden;
  grid-template-columns: minmax(0, 1.55fr) minmax(320px, 0.9fr);
  border-radius: 22px;
  background:
    radial-gradient(circle at 82% 18%, rgba(249, 115, 22, 0.22), transparent 32%),
    var(--ink-900);
  color: #f8f4ec;
  box-shadow: var(--shadow-float);
}

.hero__main {
  padding: 34px 36px;
}

.hero__eyebrow {
  display: flex;
  align-items: center;
  gap: 9px;
  color: #98a2b3;
  font-family: var(--font-mono);
  font-size: 10px;
  letter-spacing: 0.18em;
}

.signal {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #f97316;
  box-shadow: 0 0 0 4px rgba(249, 115, 22, 0.16);
}

.hero--ready .signal {
  background: #2dd4bf;
  box-shadow: 0 0 0 4px rgba(45, 212, 191, 0.16);
}

.hero--error .signal {
  background: #f97066;
}

.hero h1 {
  max-width: 700px;
  margin: 20px 0 12px;
  font-size: clamp(30px, 3.6vw, 46px);
  font-weight: 680;
  letter-spacing: -0.035em;
  line-height: 1.14;
}

.hero__main > p {
  max-width: 620px;
  margin: 0;
  color: #cbd5e1;
  font-size: 14px;
  line-height: 1.7;
}

.hero__meta {
  display: grid;
  max-width: 720px;
  margin-top: 28px;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 1px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.1);
}

.hero__meta > div {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 6px;
  padding: 12px 14px;
  background: rgba(16, 24, 40, 0.7);
}

.hero__meta span {
  color: #98a2b3;
  font-size: 10.5px;
}

.hero__meta strong {
  overflow: hidden;
  color: #f8f4ec;
  font-size: 13px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.hero__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 24px;
}

.hero__copy :deep(.el-button) {
  color: #f8f4ec;
}

.hero__steps {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 28px 24px;
  border-left: 1px solid rgba(255, 255, 255, 0.08);
  background: rgba(255, 255, 255, 0.035);
}

.hero__steps-title {
  display: flex;
  justify-content: space-between;
  padding: 0 8px 10px;
  color: #98a2b3;
  font-family: var(--font-mono);
  font-size: 9.5px;
  letter-spacing: 0.14em;
}

.step {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  width: 100%;
  padding: 13px 12px;
  border: 1px solid transparent;
  border-radius: 11px;
  background: transparent;
  color: inherit;
  text-align: left;
  cursor: pointer;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.step:hover {
  border-color: rgba(255, 255, 255, 0.1);
  background: rgba(255, 255, 255, 0.05);
}

.step__index {
  padding-top: 2px;
  color: #f9a66d;
  font-family: var(--font-mono);
  font-size: 10px;
}

.step__copy {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 3px;
}

.step__copy strong {
  font-size: 13px;
  font-weight: 600;
}

.step__copy small {
  color: #98a2b3;
  font-size: 11px;
  line-height: 1.5;
}

.step__check {
  padding-top: 2px;
  color: #667085;
}

.step--done {
  border-color: rgba(45, 212, 191, 0.14);
  background: rgba(45, 212, 191, 0.06);
}

.step--done .step__check {
  color: #2dd4bf;
}

.stats {
  display: grid;
  margin-top: 18px;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.stat {
  display: grid;
  padding: 16px 18px;
  grid-template-columns: auto 1fr auto;
  align-items: center;
  gap: 4px 10px;
  border: 1px solid var(--line);
  border-radius: var(--radius-md);
  background: var(--panel);
  color: var(--text);
  text-decoration: none;
  box-shadow: var(--shadow-card);
  transition: border-color 0.15s ease, transform 0.15s ease;
}

.stat:hover {
  border-color: var(--line-strong);
  text-decoration: none;
  transform: translateY(-1px);
}

.stat__icon {
  grid-row: span 2;
  color: var(--accent);
}

.stat__label {
  color: var(--text-muted);
  font-size: 11.5px;
}

.stat__value {
  grid-column: 2 / 4;
  font-family: var(--font-mono);
  font-size: 24px;
  font-weight: 600;
  letter-spacing: -0.04em;
}

.stat__value small {
  margin-left: 4px;
  color: var(--text-muted);
  font-family: var(--font-sans);
  font-size: 11px;
  font-weight: 400;
}

.overview-grid {
  display: grid;
  margin-top: 18px;
  grid-template-columns: minmax(0, 1.65fr) minmax(280px, 0.8fr);
  gap: 18px;
}

.panel {
  min-width: 0;
  padding: 20px;
}

.more-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--text-muted);
  font-size: 11.5px;
}

.more-link:hover {
  color: var(--accent-strong);
  text-decoration: none;
}

.more-link svg {
  width: 12px;
  height: 12px;
}

.lease-list {
  display: flex;
  flex-direction: column;
}

.lease {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 11px 2px;
  border-bottom: 1px solid var(--line);
}

.lease:last-child {
  border-bottom: 0;
}

.lease > div {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.lease strong {
  font-size: 13px;
  font-weight: 600;
}

.lease__mac {
  color: var(--text-muted);
  font-size: 10.5px;
}

.lease__time {
  color: var(--text-muted);
  font-size: 10.5px;
  white-space: nowrap;
}

.service-panel {
  margin-top: 18px;
}

.service-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}

.service {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 4px;
  padding: 14px;
  border: 1px solid var(--line);
  border-radius: 11px;
  background: #fcfaf5;
}

.service__name {
  color: var(--text-muted);
  font-family: var(--font-mono);
  font-size: 10px;
  letter-spacing: 0.08em;
}

.service__state {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-muted);
}

.service__state.is-on {
  color: var(--success);
}

.service__addr {
  overflow: hidden;
  color: var(--text-secondary);
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.service small {
  font-size: 10.5px;
  line-height: 1.5;
}

.service__error {
  color: var(--danger);
}

@media (max-width: 1180px) {
  .hero {
    grid-template-columns: minmax(0, 1.35fr) minmax(300px, 0.9fr);
  }

  .hero__meta {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 900px) {
  .hero {
    grid-template-columns: 1fr;
  }

  .hero__main {
    padding: 26px 22px;
  }

  .hero__steps {
    border-top: 1px solid rgba(255, 255, 255, 0.08);
    border-left: 0;
  }

  .stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .overview-grid {
    grid-template-columns: 1fr;
  }

  .service-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 480px) {
  .hero h1 {
    font-size: 29px;
  }

  .hero__meta {
    grid-template-columns: 1fr;
  }

  .hero__actions {
    flex-direction: column;
  }

  .hero__actions :deep(.el-button) {
    width: 100%;
    margin-left: 0;
  }

  .stats {
    grid-template-columns: 1fr;
  }

  .service-grid {
    grid-template-columns: 1fr;
  }
}
</style>
