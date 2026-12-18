export function ipFromCIDR(cidr: string): string {
  return cidr.split('/')[0] ?? ''
}

function ipToNumber(ip: string): number {
  return ip.split('.').reduce((acc, part) => (acc << 8) + (Number(part) & 255), 0) >>> 0
}

function numberToIP(value: number): string {
  return [24, 16, 8, 0].map((shift) => (value >>> shift) & 255).join('.')
}

export interface SuggestedRange {
  start: string
  end: string
}

export function suggestRange(cidr: string): SuggestedRange | null {
  const [ip, prefixRaw] = cidr.split('/')
  const prefix = Number(prefixRaw)
  if (!ip || !Number.isInteger(prefix) || prefix < 8 || prefix > 30) return null
  const base = ipToNumber(ip)
  const mask = prefix === 0 ? 0 : (0xffffffff << (32 - prefix)) >>> 0
  const network = (base & mask) >>> 0
  const broadcast = (network | (~mask >>> 0)) >>> 0
  const first = network + 2
  const last = broadcast - 1
  const start = Math.min(first + 98, last - 1)
  const end = Math.min(start + 100, last)
  if (start >= end) return null
  return { start: numberToIP(start), end: numberToIP(end) }
}
