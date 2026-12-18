import { camelize } from './normalize'
import { ApiError, jsonBody, request } from './request'
import type { Image, ListResult } from './types'

export async function listImages(): Promise<Image[]> {
  const payload = camelize<ListResult<Image>>(await request('/images'))
  return Array.isArray(payload.data) ? payload.data : []
}

export async function importImageURL(url: string): Promise<Image> {
  return camelize<Image>(await request('/images/import-url', { method: 'POST', body: jsonBody({ url }) }))
}

export async function importImagePath(path: string): Promise<Image> {
  return camelize<Image>(await request('/images/import-path', { method: 'POST', body: jsonBody({ path }) }))
}

export async function reparseImage(id: number): Promise<Image> {
  return camelize<Image>(await request(`/images/${id}/reparse`, { method: 'POST' }))
}

export async function deleteImage(id: number): Promise<void> {
  await request<void>(`/images/${id}`, { method: 'DELETE' })
}

export function uploadImage(file: File, onProgress: (percent: number) => void): Promise<Image> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open('POST', '/api/v1/images/upload')
    xhr.withCredentials = true
    xhr.upload.onprogress = (event) => {
      if (event.lengthComputable) {
        onProgress(Math.round((event.loaded / event.total) * 100))
      }
    }
    xhr.onerror = () => reject(new ApiError('上传失败，请检查网络后重试', 0, 'network'))
    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) {
        try {
          resolve(camelize<Image>(JSON.parse(xhr.responseText)))
        } catch {
          reject(new ApiError('上传成功但响应解析失败', xhr.status, 'bad_response'))
        }
        return
      }
      let message = `上传失败（HTTP ${xhr.status}）`
      let code = ''
      try {
        const payload = JSON.parse(xhr.responseText) as { error?: string; code?: string }
        if (payload.error) message = payload.error
        if (payload.code) code = payload.code
      } catch {
        // Ignore non-JSON bodies.
      }
      if (xhr.status === 401) {
        window.dispatchEvent(new Event('openpxe:unauthorized'))
      }
      reject(new ApiError(message, xhr.status, code))
    }
    const form = new FormData()
    form.append('file', file)
    xhr.send(form)
  })
}
