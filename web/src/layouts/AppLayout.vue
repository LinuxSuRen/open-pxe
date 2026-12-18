<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  Clock,
  DataBoard,
  Expand,
  Files,
  Menu as MenuIcon,
  Monitor,
  Setting,
  SwitchButton,
  User,
  Link,
} from '@element-plus/icons-vue'
import { auth } from '@/auth/store'
import { getStatus } from '@/api/system'
import type { Status } from '@/api/types'

const route = useRoute()
const router = useRouter()
const mobileOpen = ref(false)
const status = ref<Status | null>(null)
let timer: number | undefined

const navItems = [
  { name: 'overview', label: '总览', icon: DataBoard },
  { name: 'images', label: '装机镜像', icon: Files },
  { name: 'entries', label: '启动菜单', icon: MenuIcon },
  { name: 'hosts', label: '主机与租约', icon: Monitor },
  { name: 'events', label: '启动记录', icon: Clock },
  { name: 'settings', label: '系统设置', icon: Setting },
]

const pageTitle = computed(() => (route.meta.title as string | undefined) ?? '总览')
const serviceState = computed(() => {
  if (!status.value) return { tone: 'stopped' as const, text: '状态未知' }
  const { dhcp, tftp } = status.value
  if (dhcp.running && tftp.running) return { tone: 'running' as const, text: 'PXE 服务运行中' }
  if (dhcp.error || tftp.error) return { tone: 'error' as const, text: 'PXE 服务异常' }
  return { tone: 'stopped' as const, text: 'PXE 服务未启动' }
})

async function refreshStatus() {
  try {
    status.value = await getStatus()
  } catch {
    status.value = null
  }
}

onMounted(() => {
  void refreshStatus()
  timer = window.setInterval(refreshStatus, 15000)
})

onUnmounted(() => {
  if (timer) window.clearInterval(timer)
})

router.afterEach(() => {
  mobileOpen.value = false
})

async function handleLogout() {
  await auth.logout()
  ElMessage.success('已退出登录')
  await router.replace({ name: 'login' })
}
</script>

<template>
  <div class="shell">
    <aside class="sidebar" :class="{ 'sidebar--open': mobileOpen }">
      <router-link class="brand" :to="{ name: 'overview' }">
        <img src="/logo.svg" alt="OpenPXE" class="brand__logo" />
        <span class="brand__text">
          <strong>OpenPXE</strong>
          <small>傻瓜式网络装机</small>
        </span>
      </router-link>

      <nav class="nav" aria-label="主导航">
        <router-link
          v-for="item in navItems"
          :key="item.name"
          :to="{ name: item.name }"
          class="nav__item"
          :class="{ 'nav__item--active': route.name === item.name }"
        >
          <el-icon :size="18"><component :is="item.icon" /></el-icon>
          <span>{{ item.label }}</span>
        </router-link>
      </nav>

      <div class="sidebar__foot">
        <div class="mini-status" :class="`mini-status--${serviceState.tone}`">
          <span class="dot" />
          <span>{{ serviceState.text }}</span>
        </div>
        <a class="sidebar__repo" href="https://github.com/LinuxSuRen/open-pxe" target="_blank" rel="noreferrer">
          <el-icon :size="14"><Link /></el-icon>
          <span>LinuxSuRen/open-pxe</span>
        </a>
        <span class="sidebar__version" v-if="status?.version">v{{ status.version }} · Apache-2.0</span>
      </div>
    </aside>

    <div v-if="mobileOpen" class="mask" @click="mobileOpen = false" />

    <div class="main">
      <header class="topbar">
        <div class="topbar__left">
          <button class="icon-btn topbar__menu" type="button" aria-label="打开导航" @click="mobileOpen = true">
            <el-icon :size="20"><Expand /></el-icon>
          </button>
          <div>
            <span class="topbar__eyebrow">OPENPXE CONSOLE</span>
            <h1>{{ pageTitle }}</h1>
          </div>
        </div>
        <div class="topbar__right">
          <router-link :to="{ name: 'settings' }" class="status-link">
            <span class="status-pill" :class="`status-pill--${serviceState.tone}`">
              <span class="status-pill__dot" />
              {{ serviceState.text }}
            </span>
          </router-link>
          <el-dropdown trigger="click">
            <button class="user-btn" type="button" aria-label="账户菜单">
              <span class="user-btn__avatar">{{ auth.user?.username?.slice(0, 1).toUpperCase() ?? 'A' }}</span>
              <span class="user-btn__name">{{ auth.user?.username ?? 'admin' }}</span>
            </button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item :icon="User" @click="router.push({ name: 'change-password' })">
                  修改密码
                </el-dropdown-item>
                <el-dropdown-item :icon="SwitchButton" divided @click="handleLogout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </header>

      <main class="content">
        <router-view />
      </main>
    </div>
  </div>
</template>

<style scoped>
.shell {
  min-height: 100dvh;
}

.sidebar {
  position: fixed;
  inset: 0 auto 0 0;
  z-index: 40;
  display: flex;
  width: 244px;
  flex-direction: column;
  padding: 22px 16px 18px;
  background: var(--ink-900);
  color: #f8f4ec;
}

.brand {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 2px 8px 24px;
  color: inherit;
  text-decoration: none;
}

.brand:hover {
  text-decoration: none;
}

.brand__logo {
  width: 38px;
  height: 38px;
  border-radius: 10px;
  box-shadow: 0 6px 18px rgba(0, 0, 0, 0.3);
}

.brand__text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  line-height: 1.15;
}

.brand__text strong {
  font-size: 18px;
  letter-spacing: 0.02em;
}

.brand__text small {
  color: #98a2b3;
  font-size: 11px;
  letter-spacing: 0.08em;
}

.nav {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 4px;
}

.nav__item {
  position: relative;
  display: flex;
  align-items: center;
  gap: 11px;
  min-height: 44px;
  padding: 0 12px;
  border-radius: 9px;
  color: #cbd5e1;
  font-size: 14px;
  text-decoration: none;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.nav__item:hover {
  background: rgba(255, 255, 255, 0.06);
  color: #fff;
  text-decoration: none;
}

.nav__item--active {
  background: rgba(249, 115, 22, 0.14);
  color: #fff;
}

.nav__item--active::before {
  position: absolute;
  left: -16px;
  width: 3px;
  height: 24px;
  border-radius: 0 3px 3px 0;
  background: var(--accent);
  content: '';
}

.sidebar__foot {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 18px 10px 4px;
  border-top: 1px solid rgba(255, 255, 255, 0.08);
  color: #98a2b3;
  font-size: 11.5px;
}

.mini-status {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
}

.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #98a2b3;
}

.mini-status--running .dot {
  background: #2dd4bf;
  box-shadow: 0 0 0 3px rgba(45, 212, 191, 0.16);
}

.mini-status--error .dot {
  background: #f97066;
}

.sidebar__repo {
  display: flex;
  align-items: center;
  gap: 6px;
  overflow: hidden;
  color: #98a2b3;
  text-overflow: ellipsis;
  text-decoration: none;
  white-space: nowrap;
}

.sidebar__repo:hover {
  color: #fff;
  text-decoration: none;
}

.sidebar__version {
  color: #667085;
  font-family: var(--font-mono);
  font-size: 10.5px;
}

.main {
  min-height: 100dvh;
  margin-left: 244px;
}

.topbar {
  position: sticky;
  top: 0;
  z-index: 30;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 16px 32px;
  border-bottom: 1px solid rgba(228, 222, 210, 0.8);
  background: rgba(244, 241, 234, 0.88);
  backdrop-filter: blur(10px);
}

.topbar__left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.topbar__eyebrow {
  color: var(--text-muted);
  font-family: var(--font-mono);
  font-size: 9.5px;
  letter-spacing: 0.16em;
}

.topbar h1 {
  margin: 2px 0 0;
  font-size: 20px;
  font-weight: 650;
  letter-spacing: -0.01em;
}

.topbar__right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.status-link {
  text-decoration: none;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 32px;
  padding: 0 11px;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: var(--panel);
  color: var(--text-secondary);
  font-size: 12px;
  font-weight: 550;
}

.status-pill__dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #98a2b3;
}

.status-pill--running {
  border-color: #b7e4dc;
  background: var(--success-soft);
  color: #0b5f59;
}

.status-pill--running .status-pill__dot {
  background: #0f766e;
  box-shadow: 0 0 0 3px rgba(15, 118, 110, 0.14);
}

.status-pill--error {
  border-color: #fecdca;
  background: var(--danger-soft);
  color: var(--danger);
}

.status-pill--error .status-pill__dot {
  background: var(--danger);
}

.user-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 36px;
  padding: 3px 8px 3px 3px;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: var(--panel);
  color: var(--text);
  cursor: pointer;
}

.user-btn__avatar {
  display: grid;
  width: 28px;
  height: 28px;
  place-items: center;
  border-radius: 50%;
  background: var(--ink-900);
  color: #fff;
  font-size: 12px;
  font-weight: 700;
}

.user-btn__name {
  font-size: 12.5px;
  font-weight: 600;
}

.icon-btn {
  display: grid;
  width: 40px;
  height: 40px;
  place-items: center;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: var(--panel);
  color: var(--text);
  cursor: pointer;
}

.topbar__menu {
  display: none;
}

.content {
  min-width: 0;
}

.mask {
  position: fixed;
  inset: 0;
  z-index: 39;
  background: rgba(16, 24, 40, 0.42);
}

@media (max-width: 960px) {
  .sidebar {
    transform: translateX(-100%);
    transition: transform 0.22s ease;
  }

  .sidebar--open {
    transform: translateX(0);
    box-shadow: var(--shadow-float);
  }

  .main {
    margin-left: 0;
  }

  .topbar {
    padding: 12px 16px;
  }

  .topbar__menu {
    display: grid;
  }

  .user-btn__name {
    display: none;
  }

  .status-pill {
    padding: 0 9px;
    font-size: 11px;
  }
}

@media (max-width: 480px) {
  .topbar__right {
    gap: 8px;
  }

  .topbar__eyebrow {
    display: none;
  }

  .topbar h1 {
    font-size: 17px;
  }
}
</style>
