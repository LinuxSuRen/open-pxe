import { camelize } from './normalize'
import { request } from './request'
import type { BootEvent, ListResult } from './types'

export async function listEvents(limit = 100): Promise<BootEvent[]> {
  const payload = camelize<ListResult<BootEvent>>(await request(`/events?limit=${limit}`))
  return Array.isArray(payload.data) ? payload.data : []
}
