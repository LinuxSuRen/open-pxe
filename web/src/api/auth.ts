import { camelize } from './normalize'
import { jsonBody, request } from './request'
import type { User } from './types'

export async function login(username: string, password: string): Promise<User> {
  return camelize<User>(
    await request('/auth/login', {
      method: 'POST',
      body: jsonBody({ username, password }),
      skipAuthEvent: true,
    }),
  )
}

export async function me(): Promise<User> {
  return camelize<User>(await request('/auth/me', { skipAuthEvent: true }))
}

export async function logout(): Promise<void> {
  await request<void>('/auth/logout', { method: 'POST', skipAuthEvent: true })
}

export async function changePassword(oldPassword: string, newPassword: string): Promise<User> {
  return camelize<User>(
    await request('/auth/change-password', {
      method: 'POST',
      body: jsonBody({ old_password: oldPassword, new_password: newPassword }),
    }),
  )
}
