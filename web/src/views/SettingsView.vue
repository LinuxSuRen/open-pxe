<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  ArrowRight,
  Connection,
  Link,
  Lock,
  Refresh,
  Warning,
} from '@element-plus/icons-vue'
import { getInterfaces, getSettings, getStatus, updateSettings } from '@/api/system'
import type { NetInterface, Settings, Status } from '@/api/types'
import PageHeader from '@/components/PageHeader.vue'
import CopyButton from '@/components/CopyButton.vue'
import { formatUptime } from '@/utils/format'
import { ipFromCIDR, suggestRange } from '@/utils/ip'
import { modeLabel } from '@/utils/labels'

const router = useRouter()
const settings = reactive<Settings>({
  enabled: false,
  interface: '',
  serverIp: '',
  dhcpMode: 'proxy',
  rangeStart: '',
  rangeEnd: '',
  gateway: '',
  dns1: '',
  dns2: '',
  leaseTimeSec: 3600,
  menuTimeoutSec: 15,
})
const interfaces = ref<NetInterface[]>([])
const status = ref<Status | null>(null)
const loading = ref(true)
const saving = ref(false)
const error = ref('')
let timer: number | undefined

const selectedInterface = computed(() => interfaces.value.find((item) => item.name === settings.interface) ?? null)
const isWireless = computed(() => selectedInterface.value?.wireless ?? false)
const serverMode = computed(() => settings.dhcpMode === 'server')
const runtimeError = computed(() => status.value?.dhcp.error || status.value?.tftp.error || '')
const running = computed(() => !!status.value?.dhcp.running && !!status.value?.tftp.running)

async function load(showLoading = true) {
  if (showLoading) loading.value = true
  try {
    const [settingsData, interfaceData, statusData] = await Promise.all([getSettings(), getInterfaces(), getStatus()])
    Object.assign(settings, settingsData)
    interfaces.value = interfaceData
    status.value = statusData
    error.value = ''
    if (!settings.interface && interfaceData.length) {
      const first = interfaceData.find((item) => !item.wireless) ?? interfaceData[0]
      if (first) selectInterface(first.name)
    }
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    loading.value = false
  }
}

function selectInterface(name: string) {
  settings.interface = name
  const iface = interfaces.value.find((item) => item.name === name)
  if (!iface) return
  const first = iface.ipv4[0]
  if (first) {
    settings.serverIp = ipFromCIDR(first)
    const range = suggestRange(first)
    if (range) {
      settings.rangeStart = range.start
      settings.rangeEnd = range.end
    }
  }
}

function applyRangeSuggestion() {
  const cidr = selectedInterface.value?.ipv4[0]
  const range = cidr ? suggestRange(cidr) : null
  if (range) {
    settings.rangeStart = range.start
    settings.rangeEnd = range.end
  }
}

function validate(): string {
  if (!settings.enabled) return ''
  if (!settings.interface) return '请选择装机网卡'
  if (!settings.serverIp) return '请填写服务器 IP'
  if (serverMode.value) {
    if (!settings.rangeStart || !settings.rangeEnd) return '独立 DHCP 模式需要填写地址池'
  }
  if (!settings.serverIp.includes('.')) return '服务器 IP 格式不正确'
  return ''
}

async function save() {
  error.value = ''
  const message = validate()
  if (message) {
    error.value = message
    return
  }
  saving.value = true
  try {
    Object.assign(settings, await updateSettings(settings))
    ElMessage.success(settings.enabled ? '设置已保存，PXE 服务已应用' : '设置已保存，PXE 服务已停止')
    status.value = await getStatus()
  } catch (err) {
    error.value = (err as Error).message
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  void load()
  timer = window.setInterval(async () => {
    try {
      status.value = await getStatus()
    } catch {
      // Keep the last known status.
    }
  }, 15000)
})

onUnmounted(() => {
  if (timer) window.clearInterval(timer)
})
</script>

<template>
  <div class="page">
    <PageHeader title="系统设置" description="选择装机网卡与 DHCP 工作方式。保存后 OpenPXE 会立即重启 DHCP/TFTP 服务。">
      <template #actions>
        <el-button :icon="Refresh" :loading="loading" @click="load()">刷新</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存并应用</el-button>
      </template>
    </PageHeader>

    <el-alert v-if="error" :title="error" type="error" show-icon :closable="false" class="page-alert" />
    <el-alert
      v-if="runtimeError"
      :title="`服务启动异常：${runtimeError}`"
      type="warning"
      show-icon
      :closable="false"
      class="page-alert"
    />

    <div class="settings-grid">
      <section class="card panel">
        <div class="section-title">
          <h2>装机网络</h2>
          <div class="enable-row">
            <span>{{ settings.enabled ? '已启用' : '未启用' }}</span>
            <el-switch v-model="settings.enabled" />
          </div>
        </div>
        <p class="panel-hint">DHCP 与 TFTP 会绑定到所选网卡；服务需要 root 权限或对应能力才能监听 67/69 端口。</p>

        <el-form label-position="top" class="network-form">
          <el-form-item label="装机网卡">
            <el-select :model-value="settings.interface" class="full" placeholder="选择有线网卡或网桥" @update:model-value="selectInterface">
              <el-option v-for="iface in interfaces" :key="iface.name" :value="iface.name" :label="iface.name">
                <div class="iface-option">
                  <span class="iface-option__name">{{ iface.name }}</span>
                  <span class="iface-option__ip mono">{{ iface.ipv4.join(', ') }}</span>
                  <el-tag v-if="iface.wireless" size="small" type="warning" effect="plain">无线</el-tag>
                </div>
              </el-option>
            </el-select>
            <span class="form-hint">
              {{ selectedInterface ? `当前地址：${selectedInterface.ipv4.join(', ')}` : '请选择承载 PXE 客户端二层网络的网卡。' }}
            </span>
          </el-form-item>

          <el-alert
            v-if="isWireless"
            title="选中的是无线网卡。PXE 客户端无法通过 Wi-Fi 完成网络启动，请改用有线网卡或网桥。"
            type="warning"
            show-icon
            :closable="false"
            class="inline-alert"
          />

          <el-form-item label="服务器 IP">
            <el-input v-model="settings.serverIp" class="mono" placeholder="自动取自所选网卡" />
            <span class="form-hint">必须是所选网卡上的 IPv4 地址，用于 DHCP 的 next-server、TFTP 与 HTTP 引导地址。</span>
          </el-form-item>

          <el-form-item label="DHCP 模式">
            <div class="mode-grid">
              <button
                type="button"
                class="mode-card"
                :class="{ 'mode-card--active': settings.dhcpMode === 'proxy' }"
                @click="settings.dhcpMode = 'proxy'"
              >
                <span class="mode-card__head">
                  <strong>代理 DHCP</strong>
                  <el-tag size="small" type="success" effect="light">推荐</el-tag>
                </span>
                <span>保留现有 DHCP 分配 IP，只向 PXE 客户端响应引导信息。适合办公网、实验网。</span>
              </button>
              <button
                type="button"
                class="mode-card"
                :class="{ 'mode-card--active': settings.dhcpMode === 'server' }"
                @click="settings.dhcpMode = 'server'"
              >
                <span class="mode-card__head"><strong>独立 DHCP</strong></span>
                <span>由 OpenPXE 负责地址池分配，适合隔离的装机网络或专用交换机。</span>
              </button>
            </div>
          </el-form-item>

          <template v-if="serverMode">
            <el-alert
              title="独立 DHCP 会接管当前网段的地址分配。请确认同网段没有其他 DHCP 服务，或已在交换机上隔离。"
              type="warning"
              show-icon
              :closable="false"
              class="inline-alert"
            />
            <div class="form-grid">
              <el-form-item label="地址池起始">
                <el-input v-model="settings.rangeStart" class="mono" placeholder="192.168.150.100" />
              </el-form-item>
              <el-form-item label="地址池结束">
                <el-input v-model="settings.rangeEnd" class="mono" placeholder="192.168.150.200" />
              </el-form-item>
            </div>
            <div class="range-actions">
              <el-button size="small" :disabled="!selectedInterface" @click="applyRangeSuggestion">从网卡网段生成建议地址池</el-button>
            </div>
            <div class="form-grid">
              <el-form-item label="网关">
                <el-input v-model="settings.gateway" class="mono" placeholder="可留空" />
              </el-form-item>
              <el-form-item label="DNS 1">
                <el-input v-model="settings.dns1" class="mono" placeholder="例如 223.5.5.5" />
              </el-form-item>
              <el-form-item label="DNS 2">
                <el-input v-model="settings.dns2" class="mono" placeholder="可留空" />
              </el-form-item>
            </div>
            <p class="form-hint block-hint">安装器需要访问软件源时，请填写可用的 DNS 与网关；纯离线安装可以留空。</p>
          </template>

          <div class="form-grid">
            <el-form-item label="租约时长（秒）">
              <el-input-number v-model="settings.leaseTimeSec" :min="300" :max="86400" :step="300" controls-position="right" class="full" />
            </el-form-item>
            <el-form-item label="菜单超时（秒）">
              <el-input-number v-model="settings.menuTimeoutSec" :min="3" :max="300" :step="1" controls-position="right" class="full" />
            </el-form-item>
          </div>

          <div class="form-actions">
            <el-button :loading="loading" @click="load()">重置</el-button>
            <el-button type="primary" :loading="saving" @click="save">保存并应用</el-button>
          </div>
        </el-form>
      </section>

      <div class="side-col">
        <section class="card panel">
          <div class="section-title">
            <h2>服务状态</h2>
            <el-tag size="small" :type="running ? 'success' : 'info'" effect="light">
              {{ running ? '运行中' : '未启动' }}
            </el-tag>
          </div>
          <div class="status-rows">
            <div class="status-row">
              <span class="status-dot" :class="{ 'is-on': status?.dhcp.running }" />
              <div><strong>DHCP</strong><span class="mono">{{ status?.dhcp.address || '0.0.0.0:67' }}</span></div>
              <small>{{ status?.dhcp.running ? '正常' : '停止' }}</small>
            </div>
            <div class="status-row">
              <span class="status-dot" :class="{ 'is-on': status?.tftp.running }" />
              <div><strong>TFTP</strong><span class="mono">{{ status?.tftp.address || '—:69' }}</span></div>
              <small>{{ status?.tftp.running ? '正常' : '停止' }}</small>
            </div>
            <div class="status-row">
              <span class="status-dot is-on" />
              <div><strong>HTTP</strong><span class="mono">{{ status?.http.address || '—' }}</span></div>
              <small>正常</small>
            </div>
          </div>
          <div v-if="status?.baseUrl" class="base-url">
            <span>装机服务地址</span>
            <code>{{ status.baseUrl }}</code>
            <CopyButton :text="status.baseUrl" />
          </div>
          <div class="boot-files">
            <span>内置引导文件</span>
            <div>
              <el-tag v-for="file in status?.bootFiles ?? []" :key="file" size="small" effect="plain">{{ file }}</el-tag>
            </div>
          </div>
          <dl class="meta-list">
            <div><dt>版本</dt><dd>{{ status?.version || '—' }}</dd></div>
            <div><dt>运行时长</dt><dd>{{ formatUptime(status?.uptimeSec ?? 0) }}</dd></div>
            <div><dt>数据目录</dt><dd class="mono">{{ status?.dataDir || '—' }}</dd></div>
            <div><dt>当前模式</dt><dd>{{ modeLabel(status?.settings.dhcpMode ?? settings.dhcpMode) }}</dd></div>
          </dl>
        </section>

        <section class="card panel">
          <div class="section-title"><h2>安全</h2><el-icon class="title-icon"><Lock /></el-icon></div>
          <p class="panel-hint">管理员账号用于访问控制台与修改全部配置。初始密码只输出一次。</p>
          <el-button class="full" @click="router.push({ name: 'change-password' })">修改管理员密码</el-button>
        </section>

        <section class="card panel about">
          <div class="about__head">
            <img src="/logo.svg" alt="OpenPXE" />
            <div>
              <strong>OpenPXE</strong>
              <span>傻瓜式网络装机服务</span>
            </div>
          </div>
          <p class="panel-hint">Go + Vue 构建，内置 DHCP、TFTP 与 iPXE 引导链。Apache-2.0 开源。</p>
          <a class="about__link" href="https://github.com/LinuxSuRen/open-pxe" target="_blank" rel="noreferrer">
            <el-icon><Link /></el-icon>
            LinuxSuRen/open-pxe
            <el-icon><ArrowRight /></el-icon>
          </a>
        </section>
      </div>
    </div>

    <section class="card panel guide">
      <div class="section-title"><h2>客户端怎么启动</h2><el-icon class="title-icon"><Connection /></el-icon></div>
      <div class="guide-grid">
        <div><span>01</span><strong>配置并应用</strong><p>选择与客户端同一二层网络的网卡；办公网优先使用代理 DHCP。</p></div>
        <div><span>02</span><strong>把客户端设为网络启动</strong><p>在 BIOS/UEFI 中启用 PXE IPv4，或把网卡调到启动顺序首位。</p></div>
        <div><span>03</span><strong>进入菜单或自动安装</strong><p>未绑定主机会看到 iPXE 菜单；已绑定主机会直接进入指定启动项。</p></div>
      </div>
      <div class="guide-foot">
        <el-icon><Warning /></el-icon>
        <span>不要在生产网段随意启用独立 DHCP。代理 DHCP 不改变现有 IP 分配，是更安全的默认选择。</span>
      </div>
    </section>
  </div>
</template>

<style scoped>
.page-alert {
  margin-bottom: 16px;
}

.settings-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.55fr) minmax(320px, 0.85fr);
  align-items: start;
  gap: 18px;
}

.panel {
  padding: 20px;
}

.side-col {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.section-title h2 {
  margin: 0;
}

.enable-row {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text-muted);
  font-size: 11.5px;
}

.panel-hint {
  margin: -4px 0 16px;
  color: var(--text-muted);
  font-size: 11.5px;
  line-height: 1.65;
}

.network-form {
  max-width: 100%;
}

.full {
  width: 100%;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.form-hint {
  display: block;
  margin-top: 5px;
  color: var(--text-muted);
  font-size: 11px;
  line-height: 1.55;
}

.block-hint {
  margin-top: -6px;
}

.inline-alert {
  margin-bottom: 16px;
}

.iface-option {
  display: flex;
  align-items: center;
  gap: 8px;
}

.iface-option__name {
  font-weight: 600;
}

.iface-option__ip {
  overflow: hidden;
  color: var(--text-muted);
  font-size: 10.5px;
  text-overflow: ellipsis;
}

.mode-grid {
  display: grid;
  width: 100%;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.mode-card {
  display: flex;
  min-height: 112px;
  flex-direction: column;
  gap: 7px;
  padding: 14px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: #fcfaf5;
  color: var(--text-secondary);
  font-size: 11.5px;
  line-height: 1.6;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.mode-card:hover {
  border-color: var(--line-strong);
}

.mode-card--active {
  border-color: var(--accent);
  background: var(--accent-soft);
  box-shadow: 0 0 0 3px rgba(249, 115, 22, 0.08);
}

.mode-card__head {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text);
  font-size: 13px;
}

.range-actions {
  margin: -4px 0 14px;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 6px;
  padding-top: 16px;
  border-top: 1px solid var(--line);
}

.status-rows {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.status-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 0;
  border-bottom: 1px solid var(--line);
}

.status-row:last-child {
  border-bottom: 0;
}

.status-dot {
  width: 8px;
  height: 8px;
  flex: 0 0 auto;
  border-radius: 50%;
  background: #d0d5dd;
}

.status-dot.is-on {
  background: #0f766e;
  box-shadow: 0 0 0 3px rgba(15, 118, 110, 0.13);
}

.status-row > div {
  display: flex;
  min-width: 0;
  flex: 1;
  flex-direction: column;
  gap: 2px;
}

.status-row strong {
  font-size: 12.5px;
  font-weight: 600;
}

.status-row span {
  overflow: hidden;
  color: var(--text-muted);
  font-size: 10.5px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.status-row small {
  color: var(--text-muted);
  font-size: 10.5px;
}

.base-url {
  display: grid;
  margin-top: 14px;
  padding: 10px 12px;
  grid-template-columns: 1fr auto;
  gap: 3px 8px;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: #faf7f1;
}

.base-url > span {
  grid-column: 1 / -1;
  color: var(--text-muted);
  font-size: 10.5px;
}

.base-url code {
  overflow: hidden;
  color: var(--text);
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.boot-files {
  display: flex;
  flex-direction: column;
  gap: 7px;
  margin-top: 14px;
}

.boot-files > span {
  color: var(--text-muted);
  font-size: 10.5px;
}

.boot-files > div {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.meta-list {
  display: flex;
  flex-direction: column;
  gap: 7px;
  margin: 16px 0 0;
  padding-top: 14px;
  border-top: 1px solid var(--line);
}

.meta-list > div {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  font-size: 11px;
}

.meta-list dt {
  color: var(--text-muted);
}

.meta-list dd {
  overflow: hidden;
  margin: 0;
  color: var(--text-secondary);
  text-align: right;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.title-icon {
  color: var(--text-muted);
}

.about__head {
  display: flex;
  align-items: center;
  gap: 11px;
  margin-bottom: 10px;
}

.about__head img {
  width: 38px;
  height: 38px;
  border-radius: 10px;
}

.about__head div {
  display: flex;
  flex-direction: column;
}

.about__head strong {
  font-size: 14px;
}

.about__head span {
  color: var(--text-muted);
  font-size: 11px;
}

.about__link {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--accent-strong);
  font-size: 11.5px;
}

.guide {
  margin-top: 18px;
}

.guide-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.guide-grid > div {
  padding: 14px;
  border: 1px solid var(--line);
  border-radius: 11px;
  background: #fcfaf5;
}

.guide-grid span {
  color: var(--accent);
  font-family: var(--font-mono);
  font-size: 10px;
}

.guide-grid strong {
  display: block;
  margin: 6px 0 5px;
  font-size: 13px;
}

.guide-grid p {
  margin: 0;
  color: var(--text-muted);
  font-size: 11.5px;
  line-height: 1.65;
}

.guide-foot {
  display: flex;
  align-items: flex-start;
  gap: 7px;
  margin-top: 14px;
  color: var(--text-muted);
  font-size: 11px;
  line-height: 1.6;
}

@media (max-width: 1100px) {
  .settings-grid {
    grid-template-columns: 1fr;
  }

  .side-col {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 760px) {
  .form-grid,
  .mode-grid,
  .guide-grid,
  .side-col {
    grid-template-columns: 1fr;
  }

  .form-actions {
    flex-direction: column-reverse;
  }

  .form-actions :deep(.el-button) {
    width: 100%;
    margin-left: 0;
  }
}
</style>
