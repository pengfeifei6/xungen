<template>
  <view
    class="xg-page login-page"
    :class="{ 'care-mode': uiStore.careMode }"
    :style="{ paddingTop: `${topInset}px` }"
  >
    <view class="top-utility">
      <view
        class="xg-care-toggle"
        :class="{ active: uiStore.careMode }"
        @click="uiStore.toggleCareMode(true)"
      >
        {{ uiStore.careMode ? '标准字' : '大字版' }}
      </view>
    </view>

    <!-- 素雅中式品牌印章区 -->
    <view class="brand-section">
      <view class="seal-frame">
        <view class="seal-inner">寻根</view>
      </view>
      <text class="brand-title">寻 根</text>
      <text class="brand-tagline">记下先辈长眠处，无论走多远都能找到归途</text>
      <view class="value-pills">
        <text class="value-pill">家族共建</text>
        <text class="value-dot">·</text>
        <text class="value-pill">离线寻路</text>
        <text class="value-dot">·</text>
        <text class="value-pill">记忆长存</text>
      </view>
    </view>

    <!-- 主登录卡片 -->
    <view class="xg-card main-card">
      <text class="panel-title">微信安全登录</text>
      <text class="panel-desc">
        登录后即可加入家族圈、查看先辈档案并下载进山离线寻根包。
      </text>

      <button
        class="xg-btn-primary login-cta"
        :loading="loading && activeMethod === 'wechat'"
        :disabled="loading"
        @click="handleWechatLogin"
      >
        微信一键登录
      </button>

      <button class="xg-btn-outline guest-cta" @click="backHome">
        暂不登录，先看看首页
      </button>
    </view>

    <!-- 折叠式测试与联调工具：不干扰普通家人，保留完整本地联调能力 -->
    <view class="dev-wrap">
      <view class="dev-toggle" @click="showDevPanel = !showDevPanel">
        <text>管理员账号登录与接口联调 {{ showDevPanel ? '▴' : '▾' }}</text>
      </view>

      <view v-if="showDevPanel" class="xg-card dev-panel">
        <text class="dev-heading">接口地址配置</text>
        <view class="api-row">
          <input
            v-model="apiBaseUrl"
            class="xg-input"
            placeholder="例如 http://192.168.1.23:8000"
          />
          <button class="save-api-btn" @click="saveApiBaseUrl(true)">保存</button>
        </view>
        <button class="xg-btn-secondary mt-10" :loading="checkingApi" @click="checkApi">
          检测后端接口状态
        </button>

        <view class="dev-divider" />

        <text class="dev-heading">管理员账号测试登录</text>
        <text class="dev-hint">本地联调默认账号 admin，密码 admin123456。</text>
        <input v-model="passwordForm.username" class="xg-input mt-10" placeholder="用户名" />
        <input v-model="passwordForm.password" class="xg-input mt-10" password placeholder="密码" />
        <button
          class="xg-btn-primary mt-12"
          :loading="loading && activeMethod === 'password'"
          :disabled="loading"
          @click="handlePasswordLogin"
        >
          账号密码登录
        </button>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { onLoad } from '@dcloudio/uni-app'
import { useUiStore } from '@/store/ui'
import { useUserStore } from '@/store/user'
import { checkApiReady, getApiBaseUrl, normalizeBaseUrl } from '@/utils/request'
import { storage } from '@/utils/storage'

const userStore = useUserStore()
const uiStore = useUiStore()

const loading = ref(false)
const activeMethod = ref<'wechat' | 'password'>('wechat')
const checkingApi = ref(false)
const showDevPanel = ref(false)
const topInset = ref(48)
const redirect = ref('/pages/index/index')
const apiBaseUrl = ref(getApiBaseUrl())
const passwordForm = reactive({
  username: 'admin',
  password: 'admin123456',
})

onLoad((options) => {
  try {
    const menuRect = uni.getMenuButtonBoundingClientRect?.()
    if (menuRect?.top) {
      topInset.value = menuRect.top
    } else {
      const sys = uni.getSystemInfoSync()
      topInset.value = (sys.statusBarHeight || 24) + 12
    }
  } catch {
    topInset.value = 48
  }
  if (options?.redirect) {
    redirect.value = decodeURIComponent(String(options.redirect))
  }
})

const goAfterLogin = () => {
  const url = redirect.value || '/pages/index/index'
  const path = url.split('?')[0]
  const tabBarPaths = [
    '/pages/index/index',
    '/pages/grave/add',
    '/pages/family/manager',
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
  activeMethod.value = 'wechat'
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
      title: error?.message || '登录失败，请稍后重试',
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
  activeMethod.value = 'password'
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
      title: '接口连接正常',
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
  display: flex;
  flex-direction: column;
  padding-top: calc(48px + env(safe-area-inset-top));
}

.top-utility {
  display: flex;
  justify-content: flex-start;
  margin-bottom: 12px;
}

.brand-section {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 20px 12px 28px;
  text-align: center;
}

.seal-frame {
  padding: 4px;
  background: var(--xg-surface);
  border: 1.5px solid rgba(169, 63, 46, 0.45);
  border-radius: 14px;
  box-shadow: 0 8px 24px rgba(169, 63, 46, 0.12);
}

.seal-inner {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 68px;
  height: 68px;
  color: #fffdf9;
  font-size: 24px;
  font-weight: 700;
  letter-spacing: 2px;
  background: var(--xg-seal);
  border-radius: 10px;
}

.brand-title {
  margin-top: 18px;
  color: var(--xg-ink);
  font-size: 30px;
  font-weight: 700;
  letter-spacing: 6px;
}

.brand-tagline {
  max-width: 290px;
  margin-top: 10px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-sm);
  line-height: 1.65;
}

.value-pills {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 14px;
  color: var(--xg-primary);
  font-size: var(--xg-fs-xs);
  font-weight: 600;
}

.value-dot {
  color: var(--xg-border-strong);
}

.main-card {
  padding: 22px 20px;
}

.panel-title,
.panel-desc {
  display: block;
}

.panel-title {
  color: var(--xg-ink);
  font-size: var(--xg-fs-lg);
  font-weight: 700;
}

.panel-desc {
  margin-top: 8px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-sm);
  line-height: 1.65;
}

.login-cta {
  height: 50px;
  margin-top: 20px;
  font-size: var(--xg-fs-md);
}

.guest-cta {
  margin-top: 12px;
}

.dev-wrap {
  margin-top: 22px;
}

.dev-toggle {
  padding: 10px 0;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
  text-align: center;
}

.dev-panel {
  margin-top: 8px;
}

.dev-heading,
.dev-hint {
  display: block;
}

.dev-heading {
  color: var(--xg-ink);
  font-size: var(--xg-fs-base);
  font-weight: 700;
}

.dev-hint {
  margin-top: 4px;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
}

.api-row {
  display: flex;
  align-items: stretch;
  gap: 8px;
  margin-top: 10px;
}

.api-row .xg-input {
  flex: 1;
}

.save-api-btn {
  flex: 0 0 72px;
  height: var(--xg-input-h);
  margin: 0;
  color: var(--xg-white);
  font-size: var(--xg-fs-sm);
  background: var(--xg-primary);
  border-radius: var(--xg-radius-sm);
}

.dev-divider {
  height: 1px;
  margin: 18px 0 16px;
  background: var(--xg-border);
}

.mt-10 {
  margin-top: 10px;
}

.mt-12 {
  margin-top: 12px;
}
</style>
