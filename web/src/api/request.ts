export class ApiError extends Error {
  status: number
  code: string

  constructor(message: string, status = 0, code = '') {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

export interface RequestOptions extends RequestInit {
  timeoutMs?: number
  skipAuthEvent?: boolean
}

export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const { timeoutMs = 20000, skipAuthEvent = false, headers: rawHeaders, ...rest } = options
  const controller = new AbortController()
  const timer = window.setTimeout(() => controller.abort(), timeoutMs)
  const headers = new Headers(rawHeaders)
  if (rest.body && typeof rest.body === 'string' && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }
  let response: Response
  try {
    response = await fetch(`/api/v1${path}`, {
      credentials: 'same-origin',
      ...rest,
      headers,
      signal: controller.signal,
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') {
      throw new ApiError('请求超时，请检查网络后重试', 0, 'timeout')
    }
    throw new ApiError('无法连接后端服务，请确认服务已启动', 0, 'network')
  } finally {
    window.clearTimeout(timer)
  }

  if (!response.ok) {
    let message = `请求失败（HTTP ${response.status}）`
    let code = ''
    try {
      const payload = (await response.json()) as { error?: string; code?: string }
      if (payload.error) message = payload.error
      if (payload.code) code = payload.code
    } catch {
      // Ignore non-JSON error bodies.
    }
    if (response.status === 401 && !skipAuthEvent) {
      window.dispatchEvent(new Event('openpxe:unauthorized'))
    }
    throw new ApiError(message, response.status, code)
  }
  if (response.status === 204) {
    return undefined as T
  }
  const contentType = response.headers.get('content-type') ?? ''
  if (contentType.includes('application/json')) {
    return (await response.json()) as T
  }
  return (await response.text()) as T
}

export function jsonBody(value: unknown): string {
  return JSON.stringify(value)
}
