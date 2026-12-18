import { camelize } from './normalize'
import { jsonBody, request } from './request'
import type { NetInterface, Overview, Settings, Status } from './types'

export async function getStatus(): Promise<Status> {
  return camelize<Status>(await request('/status'))
}

export async function getOverview(): Promise<Overview> {
  return camelize<Overview>(await request('/overview'))
}

export async function getSettings(): Promise<Settings> {
  return camelize<Settings>(await request('/settings'))
}

export async function updateSettings(settings: Settings): Promise<Settings> {
  return camelize<Settings>(
    await request('/settings', {
      method: 'PUT',
      body: jsonBody({
        enabled: settings.enabled,
        interface: settings.interface,
        server_ip: settings.serverIp,
        dhcp_mode: settings.dhcpMode,
        range_start: settings.rangeStart,
        range_end: settings.rangeEnd,
        gateway: settings.gateway,
        dns1: settings.dns1,
        dns2: settings.dns2,
        lease_time_sec: settings.leaseTimeSec,
        menu_timeout_sec: settings.menuTimeoutSec,
      }),
    }),
  )
}

export async function getInterfaces(): Promise<NetInterface[]> {
  const payload = camelize<{ data: NetInterface[] }>(await request('/system/interfaces'))
  return Array.isArray(payload.data) ? payload.data : []
}

export async function getLogs(lines = 200): Promise<string[]> {
  const payload = camelize<{ lines: string[] }>(await request(`/logs?lines=${lines}`))
  return payload.lines
}
