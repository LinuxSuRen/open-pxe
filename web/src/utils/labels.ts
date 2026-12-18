export function archLabel(arch: string): string {
  switch (arch) {
    case 'arm64':
      return 'ARM64'
    case 'amd64':
      return 'x86_64'
    case 'any':
    case '':
      return '通用'
    default:
      return arch.toUpperCase()
  }
}

export function distroLabel(distro: string, version?: string): string {
  const names: Record<string, string> = {
    ubuntu: 'Ubuntu',
    debian: 'Debian',
    rocky: 'Rocky Linux',
    almalinux: 'AlmaLinux',
    centos: 'CentOS',
    rhel: 'RHEL',
    openeuler: 'openEuler',
    suse: 'SUSE',
  }
  const name = names[distro] ?? (distro || '未知系统')
  return version ? `${name} ${version}` : name
}

export function modeLabel(mode: string): string {
  return mode === 'server' ? '独立 DHCP' : '代理 DHCP'
}

export function eventLabel(event: string): string {
  const labels: Record<string, string> = {
    menu: '进入菜单',
    kernel: '加载内核',
    initrd: '加载 initrd',
    iso: '下载 ISO',
    autoinstall: '自动安装配置',
  }
  return labels[event] ?? event
}

export function eventTagType(event: string): 'success' | 'warning' | 'info' | 'primary' | 'danger' {
  switch (event) {
    case 'menu':
      return 'primary'
    case 'kernel':
      return 'success'
    case 'initrd':
      return 'success'
    case 'iso':
      return 'warning'
    case 'autoinstall':
      return 'success'
    default:
      return 'info'
  }
}

export function imageStatusLabel(status: string): string {
  const labels: Record<string, string> = {
    ready: '可用',
    failed: '失败',
    importing: '下载中',
    parsing: '解析中',
    pending: '等待中',
  }
  return labels[status] ?? status
}

export function serviceLabel(service: { running: boolean; error?: string }): string {
  if (service.running) return '运行中'
  if (service.error) return '异常'
  return '未启动'
}
