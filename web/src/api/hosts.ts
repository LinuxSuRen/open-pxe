import { camelize } from './normalize'
import { jsonBody, request } from './request'
import type { Host, HostPayload, Lease, ListResult } from './types'

export async function listHosts(): Promise<Host[]> {
  const payload = camelize<ListResult<Host>>(await request('/hosts'))
  return Array.isArray(payload.data) ? payload.data : []
}

export async function createHost(payload: HostPayload): Promise<Host> {
  return camelize<Host>(await request('/hosts', { method: 'POST', body: jsonBody(payload) }))
}

export async function updateHost(id: number, payload: HostPayload): Promise<Host> {
  return camelize<Host>(await request(`/hosts/${id}`, { method: 'PUT', body: jsonBody(payload) }))
}

export async function deleteHost(id: number): Promise<void> {
  await request<void>(`/hosts/${id}`, { method: 'DELETE' })
}

export async function listLeases(): Promise<Lease[]> {
  const payload = camelize<ListResult<Lease>>(await request('/leases'))
  return Array.isArray(payload.data) ? payload.data : []
}
