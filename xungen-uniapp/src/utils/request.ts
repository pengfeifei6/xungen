import type { OssSignResult } from '@/types/ancestor'
import { STORAGE_KEYS, storage } from './storage'

type RequestMethod = UniApp.RequestOptions['method']

export interface RequestOptions {
  url: string
  method?: RequestMethod
  data?: Record<string, any> | string | ArrayBuffer
  query?: Record<string, any>
  header?: Record<string, string>
  timeout?: number
  hideErrorToast?: boolean
}

const DEFAULT_BASE_URL = import.meta.env.VITE_SERVER_BASEURL || 'http://127.0.0.1:8000'
const LOGIN_URL = '/pages/auth/login'
const DEFAULT_TIMEOUT = 10000

const isAbsoluteUrl = (url: string) => /^https?:\/\//.test(url)
const LOCALHOST_RE = /(^https?:\/\/)?(127\.0\.0\.1|localhost)(:\d+)?/i

export const localhostPreviewHint =
  '真机预览不能使用 127.0.0.1/localhost，请在登录页或“我的”页把联调接口改成电脑局域网 IP，例如 http://192.168.1.23:8000。'

const getNetworkHint = (url: string) => (LOCALHOST_RE.test(url) ? localhostPreviewHint : '')

export const normalizeBaseUrl = (baseUrl?: string) =>
  (baseUrl || DEFAULT_BASE_URL).trim().replace(/\/+$/, '')

export const joinApiUrl = (baseUrl: string, url: string) => {
  if (isAbsoluteUrl(url)) {
    return url
  }

  const base = normalizeBaseUrl(baseUrl)
  const path = url.startsWith('/') ? url : `/${url}`
  if (base.endsWith('/api') && path.startsWith('/api/')) {
    return `${base}${path.slice(4)}`
  }
  return `${base}${path}`
}

export const getApiBaseUrl = () => normalizeBaseUrl(storage.getApiBaseUrl() || DEFAULT_BASE_URL)

export const getServerRootUrl = (baseUrl = getApiBaseUrl()) =>
  normalizeBaseUrl(baseUrl).replace(/\/api$/, '')

export type ApiReadyStatus = {
  status: string
  env?: string
  dbDriver?: string
  storageDriver?: string
  adminPasswordLoginOpen?: boolean
  wxLoginMock?: boolean
  checks?: Record<string, string>
}

export const checkApiReady = () =>
  new Promise<ApiReadyStatus>((resolve, reject) => {
    const url = `${getServerRootUrl()}/readyz`
    uni.request({
      url,
      method: 'GET',
      timeout: 3500,
      dataType: 'json',
      success(response) {
        if (response.statusCode < 200 || response.statusCode >= 300) {
          reject(new Error(responseMessage(response.data, `接口就绪检查失败 ${response.statusCode}`)))
          return
        }
        resolve(parseResponse<ApiReadyStatus>(response.data))
      },
      fail(error) {
        reject(new Error(getNetworkHint(url) || error?.errMsg || '接口就绪检查失败'))
      },
    })
  })

const buildUrl = (url: string, query?: Record<string, any>) => {
  const fullUrl = joinApiUrl(getApiBaseUrl(), url)
  if (!query || !Object.keys(query).length) {
    return fullUrl
  }

  const queryString = Object.entries(query)
    .filter(([, value]) => value !== undefined && value !== null && value !== '')
    .map(([key, value]) => `${encodeURIComponent(key)}=${encodeURIComponent(String(value))}`)
    .join('&')

  if (!queryString) {
    return fullUrl
  }

  return fullUrl.includes('?') ? `${fullUrl}&${queryString}` : `${fullUrl}?${queryString}`
}

const showError = (title: string) => {
  uni.showToast({
    title,
    icon: 'none',
  })
}

const redirectToLogin = () => {
  storage.clearAuth()
  const pages = getCurrentPages()
  const currentRoute = pages.length ? `/${pages[pages.length - 1].route}` : ''

  if (currentRoute === LOGIN_URL) {
    return
  }

  uni.reLaunch({
    url: LOGIN_URL,
  })
}

const parseResponse = <T>(payload: any): T => {
  if (payload && typeof payload === 'object' && 'code' in payload) {
    if (payload.code === 401) {
      redirectToLogin()
      throw new Error(payload.msg || '登录已失效')
    }

    if (payload.code !== 0 && payload.code !== 200) {
      throw new Error(payload.msg || '请求失败')
    }

    return payload.data as T
  }

  return payload as T
}

const responseMessage = (data: any, fallback: string) => {
  if (data && typeof data === 'object') {
    return data.msg || data.message || fallback
  }
  if (typeof data === 'string' && data) {
    try {
      const parsed = JSON.parse(data)
      return parsed.msg || parsed.message || data
    } catch {
      return data
    }
  }
  return fallback
}

export const request = <T>(options: RequestOptions) => {
  const token = uni.getStorageSync(STORAGE_KEYS.USER_TOKEN) || storage.getToken()
  const header: Record<string, string> = {
    ...(options.header || {}),
  }

  if (token) {
    header.Authorization = `Bearer ${token}`
  }

  return new Promise<T>((resolve, reject) => {
    uni.request({
      url: buildUrl(options.url, options.query),
      method: options.method || 'GET',
      data: options.data,
      header,
      timeout: options.timeout || DEFAULT_TIMEOUT,
      dataType: 'json',
      success(response) {
        try {
          if (response.statusCode === 401) {
            redirectToLogin()
            reject(response)
            return
          }

          if (response.statusCode < 200 || response.statusCode >= 300) {
            const message = responseMessage(response.data, `接口错误 ${response.statusCode}`)
            if (!options.hideErrorToast) {
              showError(message)
            }
            reject(new Error(message))
            return
          }

          resolve(parseResponse<T>(response.data))
        } catch (error: any) {
          if (!options.hideErrorToast) {
            showError(error?.message || '请求失败')
          }
          reject(error)
        }
      },
      fail(error) {
        const targetUrl = buildUrl(options.url, options.query)
        const hint = getNetworkHint(targetUrl)
        if (!options.hideErrorToast) {
          showError(hint || '网络不可用，请稍后再试')
        }
        reject(new Error(hint || error?.errMsg || '网络请求失败'))
      },
    })
  })
}

export const get = <T>(url: string, query?: Record<string, any>, options?: Partial<RequestOptions>) =>
  request<T>({
    ...(options || {}),
    url,
    query,
    method: 'GET',
  })

export const post = <T>(
  url: string,
  data?: Record<string, any>,
  options?: Partial<RequestOptions>,
) =>
  request<T>({
    ...(options || {}),
    url,
    data,
    method: 'POST',
  })

const defaultUploadExt = (scene: string) => {
  if (scene.includes('voice')) {
    return '.mp3'
  }
  return '.jpg'
}

const normalizeUploadFilename = (filePath: string, scene: string) => {
  const rawName = filePath.split('/').pop() || `${Date.now()}`
  const cleanName = rawName.split('?')[0]
  if (/\.(jpg|jpeg|png|webp|mp3|m4a|aac|wav)$/i.test(cleanName)) {
    return cleanName
  }
  return `${Date.now()}${defaultUploadExt(scene)}`
}

export const uploadWithPresignedUrl = async (filePath: string, scene = 'grave-media') => {
  const sign = await post<OssSignResult>('/api/v1/oss/sign', {
    scene,
    filename: normalizeUploadFilename(filePath, scene),
  })

  if (!sign.uploadUrl) {
    throw new Error('上传签名接口未返回 uploadUrl')
  }

  return new Promise<string>((resolve, reject) => {
    uni.uploadFile({
      url: sign.uploadUrl,
      filePath,
      name: 'file',
      header: sign.headers || {},
      formData: sign.formData || {},
      success(response) {
        if (response.statusCode < 200 || response.statusCode >= 300) {
          reject(new Error(responseMessage(response.data, `文件上传失败 ${response.statusCode}`)))
          return
        }

        if (sign.fileUrl || sign.resourceUrl) {
          resolve((sign.fileUrl || sign.resourceUrl) as string)
          return
        }

        try {
          const parsed = JSON.parse(response.data)
          resolve(parsed.fileUrl || parsed.resourceUrl || parsed.url || filePath)
        } catch {
          resolve(filePath)
        }
      },
      fail(error) {
        reject(new Error(getNetworkHint(sign.uploadUrl) || error?.errMsg || '文件上传失败'))
      },
    })
  })
}
