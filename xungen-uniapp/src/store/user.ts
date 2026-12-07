import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { post, uploadWithPresignedUrl } from '@/utils/request'
import { storage } from '@/utils/storage'
import type { UserProfile } from '@/types/ancestor'

type LoginResponse = {
  token?: string
  access_token?: string
  user?: UserProfile
} & UserProfile

const initState: IUserInfo = {
  id: 0,
  username: '',
  nickname: '',
  avatar: '',
  token: '',
}

const toUserInfo = (profile?: UserProfile): IUserInfo => ({
  ...initState,
  ...(profile || {}),
  id: Number(profile?.id || 0),
})

const loginByCode = () =>
  new Promise<UniApp.LoginRes>((resolve, reject) => {
    uni.login({
      provider: 'weixin',
      success: resolve,
      fail: reject,
    })
  })

type PasswordLoginPayload = {
  username: string
  password: string
}

export const useUserStore = defineStore(
  'user',
  () => {
    const cachedUser = storage.getUser()
    const userInfo = ref<IUserInfo>({
      ...toUserInfo(cachedUser),
      token: storage.getToken() || cachedUser?.token || '',
    })

    const isLogined = computed(() => !!userInfo.value.token)

    const setUserInfo = (value: Partial<IUserInfo>) => {
      const previousUserId = userInfo.value.id
      const nextUser = {
        ...userInfo.value,
        ...value,
      }

      if (previousUserId && nextUser.id && previousUserId !== nextUser.id) {
        storage.clearFamilySelection()
      }

      userInfo.value = nextUser
      storage.setUser(nextUser)

      if (nextUser.token) {
        storage.setToken(nextUser.token)
      }
    }

    const loginWithWechat = async () => {
      const loginResult = await loginByCode()
      if (!loginResult.code) {
        throw new Error('未获取到微信登录 code')
      }

      const result = await post<LoginResponse>('/api/v1/auth/login', {
        code: loginResult.code,
      })
      const token = result.token || result.access_token || result.user?.token
      if (!token) {
        throw new Error('登录接口未返回 token')
      }

      setUserInfo({
        ...toUserInfo(result.user || result),
        token,
      })

      return userInfo.value
    }

    const loginWithPassword = async ({ username, password }: PasswordLoginPayload) => {
      const result = await post<LoginResponse>('/api/v1/auth/password-login', {
        username: username.trim(),
        password,
      })
      const token = result.token || result.access_token || result.user?.token
      if (!token) {
        throw new Error('登录接口未返回 token')
      }

      setUserInfo({
        ...toUserInfo(result.user || result),
        token,
      })

      return userInfo.value
    }

    const setUserNickname = async (nickname: string) => {
      await post('/api/v1/user/profile', { nickname }, { hideErrorToast: true }).catch(() => null)
      setUserInfo({ nickname })
    }

    const setUserAvatar = async (imagePath: string) => {
      const avatar = await uploadWithPresignedUrl(imagePath, 'avatar')
      await post('/api/v1/user/profile', { avatar }, { hideErrorToast: true }).catch(() => null)
      setUserInfo({ avatar })
    }

    const clearUserInfo = () => {
      userInfo.value = { ...initState }
      storage.clearAuth()
      storage.clearFamilySelection()
    }

    const reset = clearUserInfo

    return {
      userInfo,
      isLogined,
      setUserInfo,
      loginWithWechat,
      loginWithPassword,
      setUserNickname,
      setUserAvatar,
      clearUserInfo,
      reset,
    }
  },
  {
    persist: true,
  },
)
