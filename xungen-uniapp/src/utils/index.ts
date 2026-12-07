import { pages, subPackages, tabBar } from '@/pages.json'

const getLastPage = () => {
  const currentPages = getCurrentPages()
  return currentPages[currentPages.length - 1]
}

export const getIsTabbar = () => {
  if (!tabBar?.list?.length) {
    return false
  }

  const lastPage = getLastPage()
  const currentPath = lastPage?.route
  return !!tabBar.list.find((item) => item.pagePath === currentPath)
}

const decodeUrl = (url: string): string => {
  if (url.startsWith('%')) {
    return decodeUrl(decodeURIComponent(url))
  }
  return url
}

export const getUrlObj = (url: string) => {
  const [path, queryStr] = url.split('?')
  if (!queryStr) {
    return {
      path,
      query: {},
    }
  }

  const query: Record<string, string> = {}
  queryStr.split('&').forEach((item) => {
    const [key, value] = item.split('=')
    query[key] = decodeUrl(value)
  })

  return {
    path,
    query,
  }
}

export const currRoute = () => {
  const lastPage = getLastPage()
  const route = (lastPage as any)?.$page as { fullPath?: string }
  return getUrlObj(route?.fullPath || `/${lastPage?.route || ''}`)
}

export const getAllPages = (key = 'needLogin') => {
  const mainPages = pages
    .filter((page) => !key || page[key])
    .map((page) => ({
      ...page,
      path: `/${page.path}`,
    }))

  const subPages: any[] = []
  subPackages.forEach((subPageObj) => {
    subPageObj.pages
      .filter((page) => !key || page[key])
      .forEach((page: { path: string } & Record<string, any>) => {
        subPages.push({
          ...page,
          path: `/${subPageObj.root}/${page.path}`,
        })
      })
  })

  return [...mainPages, ...subPages]
}

export const getNeedLoginPages = (): string[] =>
  getAllPages('needLogin').map((page) => page.path)

export const needLoginPages: string[] = getNeedLoginPages()

export const getEvnBaseUrl = () => import.meta.env.VITE_SERVER_BASEURL || 'http://127.0.0.1:8000'

export const getEvnBaseUploadUrl = () =>
  import.meta.env.VITE_UPLOAD_BASEURL || 'http://127.0.0.1:8000/api/upload'

export const getEvnAvatarBaseUploadUrl = getEvnBaseUploadUrl
