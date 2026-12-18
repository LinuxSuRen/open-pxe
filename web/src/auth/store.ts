import { reactive } from 'vue'
import * as authApi from '@/api/auth'
import type { User } from '@/api/types'

let initPromise: Promise<void> | null = null

export const auth = reactive({
  user: null as User | null,
  ready: false,
  error: '',

  async init(): Promise<void> {
    if (initPromise) return initPromise
    initPromise = (async () => {
      try {
        this.user = await authApi.me()
        this.error = ''
      } catch (error) {
        this.user = null
        const status = (error as { status?: number }).status
        if (status !== 401) {
          this.error = (error as Error).message
        }
      } finally {
        this.ready = true
      }
    })()
    return initPromise
  },

  async login(username: string, password: string): Promise<User> {
    const user = await authApi.login(username, password)
    this.user = user
    this.error = ''
    return user
  },

  async changePassword(oldPassword: string, newPassword: string): Promise<User> {
    const user = await authApi.changePassword(oldPassword, newPassword)
    this.user = user
    return user
  },

  async logout(): Promise<void> {
    try {
      await authApi.logout()
    } finally {
      this.clear()
    }
  },

  clear(): void {
    this.user = null
  },
})
