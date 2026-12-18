import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { auth } from '@/auth/store'

declare module 'vue-router' {
  interface RouteMeta {
    public?: boolean
    title?: string
  }
}

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/LoginView.vue'),
    meta: { public: true, title: '登录' },
  },
  {
    path: '/change-password',
    name: 'change-password',
    component: () => import('@/views/ChangePasswordView.vue'),
    meta: { title: '修改密码' },
  },
  {
    path: '/',
    component: () => import('@/layouts/AppLayout.vue'),
    children: [
      { path: '', name: 'overview', component: () => import('@/views/OverviewView.vue'), meta: { title: '总览' } },
      { path: 'images', name: 'images', component: () => import('@/views/ImagesView.vue'), meta: { title: '装机镜像' } },
      { path: 'entries', name: 'entries', component: () => import('@/views/EntriesView.vue'), meta: { title: '启动菜单' } },
      { path: 'hosts', name: 'hosts', component: () => import('@/views/HostsView.vue'), meta: { title: '主机与租约' } },
      { path: 'events', name: 'events', component: () => import('@/views/EventsView.vue'), meta: { title: '启动记录' } },
      { path: 'settings', name: 'settings', component: () => import('@/views/SettingsView.vue'), meta: { title: '系统设置' } },
    ],
  },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 }),
})

router.beforeEach(async (to) => {
  await auth.init()
  document.title = to.meta.title ? `${to.meta.title} · OpenPXE` : 'OpenPXE 网络装机'

  if (to.meta.public) {
    if (auth.user) {
      return auth.user.mustChangePassword ? { name: 'change-password' } : { name: 'overview' }
    }
    return true
  }
  if (!auth.user) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (auth.user.mustChangePassword && to.name !== 'change-password') {
    return { name: 'change-password' }
  }
  return true
})

export default router
