<template>
  <view class="login-page">
    <view class="brand-block">
      <text class="seal">祖</text>
      <text class="title">祖先在哪里</text>
      <text class="subtitle">把家族记忆带进山里，也把回家的路带回来。</text>
    </view>

    <view class="panel">
      <view class="mode-switch">
        <button class="mode-button" :class="{ active: mode === 'wechat' }" @click="mode = 'wechat'">
          微信登录
        </button>
        <button class="mode-button" :class="{ active: mode === 'password' }" @click="mode = 'password'">
          账号登录
        </button>
      </view>

      <view class="api-row">
        <input v-model="apiBaseUrl" class="input" placeholder="接口地址，如 http://192.168.1.23:8000" />
        <button class="save-api-button" @click="saveApiBaseUrl">保存</button>
      </view>
      <button class="check-api-button" :loading="checkingApi" @click="checkApi">检测接口</button>

      <template v-if="mode === 'wechat'">
        <text class="panel-title">微信安全授权</text>
        <text class="panel-desc">登录后可同步家族圈、下载离线寻根包，并在断网环境下继续寻墓。</text>

        <button class="wechat-button" :loading="loading" :disabled="loading" @click="handleWechatLogin">
          微信一键安全授权登录
        </button>
      </template>

      <template v-else>
        <text class="panel-title">管理员测试登录</text>
        <text class="panel-desc">本地联调默认账号 admin，密码 admin123456，可在后端 .env 中修改。</text>
        <input v-model="passwordForm.username" class="input" placeholder="用户名" />
        <input v-model="passwordForm.password" class="input" password placeholder="密码" />
        <button class="wechat-button" :loading="loading" :disabled="loading" @click="handlePasswordLogin">
          账号密码登录
        </button>
      </template>

      <button class="ghost-button" @click="backHome">暂不登录，浏览首页</button>
    </view>
  </view>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { useUserStore } from '@/store/user'
import { checkApiReady, getApiBaseUrl, normalizeBaseUrl } from '@/utils/request'
import { storage } from '@/utils/storage'

const userStore = useUserStore()
const loading = ref(false)
const checkingApi = ref(false)
const redirect = ref('/pages/index/index')
const mode = ref<'wechat' | 'password'>('wechat')
const apiBaseUrl = ref(getApiBaseUrl())
const passwordForm = reactive({
  username: 'admin',
  password: 'admin123456',
})

onLoad((options) => {
  if (options?.redirect) {
    redirect.value = decodeURIComponent(String(options.redirect))
  }
})

const goAfterLogin = () => {
  const url = redirect.value || '/pages/index/index'
  const path = url.split('?')[0]
  const tabBarPaths = [
    '/pages/index/index',
    '/pages/family/manager',
    '/pages/grave/add',
    '/pages/grave/radar',
    '/pages/user/profile',
  ]

  if (tabBarPaths.includes(path) && url.includes('?')) {
    uni.reLaunch({ url } as any)
    return
  }

  if (tabBarPaths.includes(path)) {
    uni.switchTab({ url: path as any })
    return
  }
  uni.reLaunch({ url } as any)
}

const handleWechatLogin = async () => {
  if (loading.value) {
    return
  }

  loading.value = true
  try {
    saveApiBaseUrl(false)
    await userStore.loginWithWechat()
    uni.showToast({
      title: '登录成功',
      icon: 'success',
    })
    goAfterLogin()
  } catch (error: any) {
    uni.showToast({
      title: error?.message || '登录失败，请重试',
      icon: 'none',
    })
  } finally {
    loading.value = false
  }
}

const handlePasswordLogin = async () => {
  if (loading.value) {
    return
  }
  if (!passwordForm.username.trim() || !passwordForm.password) {
    uni.showToast({
      title: '请输入账号和密码',
      icon: 'none',
    })
    return
  }

  loading.value = true
  try {
    saveApiBaseUrl(false)
    await userStore.loginWithPassword(passwordForm)
    uni.showToast({
      title: '登录成功',
      icon: 'success',
    })
    goAfterLogin()
  } catch (error: any) {
    uni.showToast({
      title: error?.message || '账号或密码错误',
      icon: 'none',
    })
  } finally {
    loading.value = false
  }
}

const saveApiBaseUrl = (toast = true) => {
  const baseUrl = normalizeBaseUrl(apiBaseUrl.value)
  apiBaseUrl.value = baseUrl
  storage.setApiBaseUrl(baseUrl)
  if (toast) {
    uni.showToast({
      title: '接口地址已保存',
      icon: 'success',
    })
  }
}

const checkApi = async () => {
  if (checkingApi.value) {
    return
  }
  saveApiBaseUrl(false)
  checkingApi.value = true
  try {
    const status = await checkApiReady()
    uni.showModal({
      title: '接口正常',
      content: `环境：${status.env || '--'}\n数据库：${status.dbDriver || '--'}\n存储：${status.storageDriver || '--'}\n微信Mock：${status.wxLoginMock ? '开启' : '关闭'}\n管理员登录：${status.adminPasswordLoginOpen ? '已开启' : '已关闭'}`,
      showCancel: false,
    })
  } catch (error: any) {
    uni.showModal({
      title: '接口不可用',
      content: error?.message || '请检查后端是否启动、接口地址是否正确',
      showCancel: false,
    })
  } finally {
    checkingApi.value = false
  }
}

const backHome = () => {
  uni.switchTab({
    url: '/pages/index/index',
  })
}
</script>

<style lang="scss" scoped>
.login-page {
  min-height: 100vh;
  padding: 48px 18px 30px;
  background:
    linear-gradient(180deg, rgba(238, 244, 238, 0.96), rgba(248, 243, 234, 0.94) 48%, rgba(239, 229, 209, 0.96)),
    #f8f3ea;
  box-sizing: border-box;
}

.brand-block {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 24px;
  text-align: center;
}

.seal {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 72px;
  height: 72px;
  color: #fff8ed;
  font-size: 36px;
  font-weight: 700;
  line-height: 72px;
  background: #8e3d24;
  border: 4px solid #d8bb84;
  border-radius: 8px;
  box-sizing: border-box;
}

.title {
  margin-top: 22px;
  color: #35261d;
  font-size: 28px;
  font-weight: 700;
  line-height: 1.25;
}

.subtitle {
  width: 100%;
  max-width: 280px;
  margin-top: 12px;
  color: #7a6a5a;
  font-size: 14px;
  line-height: 1.7;
}

.panel {
  margin-top: 38px;
  padding: 18px;
  overflow: hidden;
  background: rgba(255, 252, 246, 0.92);
  border: 1px solid rgba(128, 91, 54, 0.16);
  border-radius: 8px;
  box-shadow: 0 14px 32px rgba(92, 66, 40, 0.08);
}

.panel-title,
.panel-desc {
  display: block;
}

.mode-switch {
  display: flex;
  gap: 8px;
  padding: 4px;
  margin-bottom: 18px;
  background: #f7eddc;
  border-radius: 8px;
}

.mode-button {
  flex: 1;
  min-width: 0;
  height: 36px;
  margin: 0;
  color: #7a5635;
  font-size: 13px;
  background: transparent;
  border-radius: 6px;
}

.mode-button.active {
  color: #fff8ed;
  background: #7a5635;
}

.api-row {
  display: flex;
  align-items: stretch;
  gap: 8px;
  margin-bottom: 18px;
}

.panel-title {
  color: #38281e;
  font-size: 18px;
  font-weight: 700;
  line-height: 1.35;
}

.panel-desc {
  margin-top: 10px;
  color: #826f5d;
  font-size: 13px;
  line-height: 1.7;
}

.wechat-button,
.ghost-button {
  width: 100%;
  height: 48px;
  margin-top: 22px;
  border-radius: 8px;
  font-size: 15px;
  line-height: 1.3;
}

.input {
  width: 100%;
  height: 44px;
  margin-top: 12px;
  padding: 0 12px;
  color: #35261d;
  font-size: 14px;
  background: #f7eddc;
  border-radius: 8px;
  box-sizing: border-box;
}

.api-row .input {
  flex: 1;
  min-width: 0;
  margin-top: 0;
}

.save-api-button {
  flex: 0 0 64px;
  height: 44px;
  margin: 0;
  color: #7a5635;
  font-size: 13px;
  background: #efe0c6;
  border-radius: 8px;
}

.check-api-button {
  width: 100%;
  height: 40px;
  margin: -6px 0 18px;
  color: #7a5635;
  font-size: 13px;
  background: transparent;
  border: 1px solid rgba(122, 86, 53, 0.18);
  border-radius: 8px;
}

.wechat-button {
  color: #fff8ed;
  background: #7a5635;
}

.ghost-button {
  margin-top: 12px;
  color: #7a5635;
  background: transparent;
  border: 1px solid rgba(122, 86, 53, 0.22);
}
</style>
