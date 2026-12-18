import { camelize } from './normalize'
import { jsonBody, request } from './request'
import type { Entry, EntryPayload, ListResult } from './types'

export async function listEntries(): Promise<Entry[]> {
  const payload = camelize<ListResult<Entry>>(await request('/entries'))
  return Array.isArray(payload.data) ? payload.data : []
}

export async function createEntry(payload: EntryPayload): Promise<Entry> {
  return camelize<Entry>(await request('/entries', { method: 'POST', body: jsonBody(payload) }))
}

export async function updateEntry(id: number, payload: EntryPayload): Promise<Entry> {
  return camelize<Entry>(await request(`/entries/${id}`, { method: 'PUT', body: jsonBody(payload) }))
}

export async function deleteEntry(id: number): Promise<void> {
  await request<void>(`/entries/${id}`, { method: 'DELETE' })
}

export async function previewScript(arch: string): Promise<string> {
  return request<string>(`/boot/preview?arch=${encodeURIComponent(arch)}`)
}
