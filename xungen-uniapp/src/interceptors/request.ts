/* eslint-disable no-param-reassign */
import { storage } from '@/utils/storage'
import { platform } from '@/utils/platform'
import { getApiBaseUrl, joinApiUrl } from '@/utils/request'

export type CustomRequestOptions = UniApp.RequestOptions & {
  query?: Record<string, any>
  hideErrorToast?: boolean
} & IUniUploadFileOptions

const appendQuery = (url: string, query?: Record<string, any>) => {
  if (!query || !Object.keys(query).length) {
    return url
  }

  const queryString = Object.entries(query)
    .filter(([, value]) => value !== undefined && value !== null && value !== '')
    .map(([key, value]) => `${encodeURIComponent(key)}=${encodeURIComponent(String(value))}`)
    .join('&')

  if (!queryString) {
    return url
  }

  return url.includes('?') ? `${url}&${queryString}` : `${url}?${queryString}`
}

const isAbsoluteUrl = (url: string) => /^https?:\/\//.test(url)

const httpInterceptor = {
  invoke(options: CustomRequestOptions) {
    options.url = appendQuery(options.url, options.query)

    if (!isAbsoluteUrl(options.url)) {
      options.url = joinApiUrl(getApiBaseUrl(), options.url)
    }

    options.timeout = options.timeout || 10000
    options.header = {
      platform,
      ...(options.header || {}),
    }

    const token = storage.getToken()
    if (token) {
      options.header.Authorization = `Bearer ${token}`
    }
  },
}

export const requestInterceptor = {
  install() {
    uni.addInterceptor('request', httpInterceptor)
    uni.addInterceptor('uploadFile', httpInterceptor)
  },
}
