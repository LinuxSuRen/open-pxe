export type DHCPMode = 'proxy' | 'server'
export type EntryKind = 'image' | 'custom'
export type ImageStatus = 'pending' | 'importing' | 'parsing' | 'ready' | 'failed'
export type Arch = 'any' | 'arm64' | 'amd64'

export interface User {
  username: string
  mustChangePassword: boolean
}

export interface Settings {
  enabled: boolean
  interface: string
  serverIp: string
  dhcpMode: DHCPMode
  rangeStart: string
  rangeEnd: string
  gateway: string
  dns1: string
  dns2: string
  leaseTimeSec: number
  menuTimeoutSec: number
}

export interface ServiceStatus {
  running: boolean
  address: string
  error: string
}

export interface Status {
  dhcp: ServiceStatus
  tftp: ServiceStatus
  http: { running: boolean; address: string; url: string }
  settings: Settings
  bootFiles: string[]
  version: string
  uptimeSec: number
  dataDir: string
  baseUrl: string
}

export interface Image {
  id: number
  name: string
  distro: string
  version: string
  arch: string
  isoName: string
  isoSize: number
  status: ImageStatus
  error: string
  createdAt: string
  updatedAt: string
}

export interface Entry {
  id: number
  name: string
  imageId: number | null
  imageName: string
  kind: EntryKind
  kernelUrl: string
  initrdUrl: string
  cmdline: string
  arch: Arch
  autoinstall: boolean
  autoinstallUsername: string
  autoinstallSshKey: string
  autoinstallHostname: string
  autoinstallMirror: string
  autoinstallPasswordSet: boolean
  enabled: boolean
  isDefault: boolean
  createdAt: string
  updatedAt: string
}

export interface Host {
  id: number
  name: string
  mac: string
  entryId: number | null
  entryName: string
  ip: string
  note: string
  enabled: boolean
  createdAt: string
  updatedAt: string
}

export interface Lease {
  mac: string
  ip: string
  hostname: string
  expiresAt: string
  updatedAt: string
}

export interface BootEvent {
  id: number
  mac: string
  ip: string
  arch: string
  event: string
  detail: string
  createdAt: string
}

export interface NetInterface {
  name: string
  mac: string
  mtu: number
  up: boolean
  loopback: boolean
  wireless: boolean
  ipv4: string[]
}

export interface Counts {
  images: number
  entries: number
  hosts: number
  leases: number
}

export interface Overview {
  status: Status
  counts: Counts
  recentEvents: BootEvent[]
  recentLeases: Lease[]
  setupComplete: boolean
}

export interface ListResult<T> {
  data: T[]
  total: number
  page: number
  pageSize: number
}

export interface EntryPayload {
  name: string
  kind: EntryKind
  image_id: number | null
  kernel_url: string
  initrd_url: string
  cmdline: string
  arch: Arch
  autoinstall: boolean
  autoinstall_password: string
  autoinstall_username: string
  autoinstall_ssh_key: string
  autoinstall_hostname: string
  autoinstall_mirror: string
  enabled: boolean
  is_default: boolean
}

export interface HostPayload {
  name: string
  mac: string
  entry_id: number | null
  ip: string
  note: string
  enabled: boolean
}
