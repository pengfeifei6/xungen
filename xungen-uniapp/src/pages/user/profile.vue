<template>
  <view class="xg-page profile-page" :class="{ 'care-mode': uiStore.careMode }">
    <!-- 个人名片头 -->
    <view class="xg-card profile-card">
      <view class="profile-head">
        <view class="avatar-wrap" @click="chooseAvatar">
          <image v-if="avatar" class="avatar" :src="avatar" mode="aspectFill" />
          <view v-else class="avatar placeholder">{{ displayName.slice(0, 1) }}</view>
          <text class="avatar-tip">{{ uploadingAvatar ? '上传中' : '换头像' }}</text>
        </view>

        <view class="identity">
          <view class="name-row">
            <text class="user-name">{{ displayName }}</text>
            <text class="edit-link" @click="toggleNicknameEdit">
              {{ editingNickname ? '取消' : '改昵称' }}
            </text>
          </view>
          <text class="user-sub">{{ roleLabel }}</text>
        </view>
      </view>

      <view v-if="editingNickname" class="nickname-editor">
        <input v-model="nicknameDraft" class="xg-input" placeholder="输入新昵称" />
        <button class="save-name-btn" :loading="savingName" @click="saveNickname">保存</button>
      </view>
    </view>

    <!-- 全年龄关怀模式开关 -->
    <view class="xg-card care-card">
      <view class="care-row">
        <view class="care-info">
          <text class="card-title">关怀大字模式</text>
          <text class="care-desc">放大文字与按钮，提升户外阅读清晰度，长辈使用更轻松</text>
        </view>
        <switch
          :checked="uiStore.careMode"
          color="#2D5244"
          @change="onCareModeSwitch"
        />
      </view>
    </view>

    <!-- 家族与离线寻根包 -->
    <view class="xg-card">
      <text class="card-title">当前家族与离线包</text>

      <view v-if="currentFamily" class="family-summary">
        <view class="info-row">
          <text class="info-label">所在家族</text>
          <text class="info-value">{{ currentFamily.name }}</text>
        </view>
        <view class="info-row">
          <text class="info-label">先辈档案</text>
          <text class="info-value">{{ familyStore.currentAncestors.length }} 份</text>
        </view>
        <view class="info-row">
          <text class="info-label">离线包状态</text>
          <text class="info-value" :class="syncStatusClass">{{ syncStateText }}</text>
        </view>
      </view>

      <view v-else class="empty-box">
        <text>暂未加入家族圈，前往“家族”页面即可创建或凭邀请码加入。</text>
      </view>

      <view class="card-actions">
        <button class="xg-btn-outline" @click="goFamily">管理家族</button>
        <button
          class="xg-btn-primary"
          :loading="syncing"
          :disabled="!currentFamily || familyStore.isOffline"
          @click="downloadPacket"
        >
          更新离线包
        </button>
      </view>
    </view>

    <!-- 折叠式开发者与联调设置（普通用户免打扰） -->
    <view class="xg-card dev-card">
      <view class="fold-head" @click="showDevTools = !showDevTools">
        <view>
          <text class="dev-title">开发者与接口联调</text>
          <text class="dev-sub">本地调试或自建服务器时可在此修改接口地址</text>
        </view>
        <text class="fold-arrow">{{ showDevTools ? '收起 ▴' : '展开 ▾' }}</text>
      </view>

      <view v-if="showDevTools" class="dev-body">
        <view class="info-row">
          <text class="info-label">账号 ID</text>
          <text class="info-value">{{ userInfo.id || '--' }} · {{ userInfo.username || '微信用户' }}</text>
        </view>
        <view v-if="userInfo.openid" class="info-row">
          <text class="info-label">OpenID</text>
          <text class="info-value ellipsis">{{ userInfo.openid }}</text>
        </view>

        <view class="api-row">
          <input
            v-model="apiBaseUrl"
            class="xg-input"
            placeholder="http://192.168.1.23:8000"
          />
          <button class="save-name-btn" @click="saveApiBaseUrl(true)">保存</button>
        </view>
        <button class="xg-btn-secondary mt-10" :loading="checkingApi" @click="checkApi">
          检测接口状态
        </button>
      </view>
    </view>

    <button class="xg-btn-danger logout-btn" @click="confirmLogout">退出登录</button>
  </view>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { useFamilyStore } from '@/store/family'
import { useUiStore } from '@/store/ui'
import { useUserStore } from '@/store/user'
import { checkApiReady, getApiBaseUrl, normalizeBaseUrl } from '@/utils/request'
import { storage } from '@/utils/storage'

const userStore = useUserStore()
const familyStore = useFamilyStore()
const uiStore = useUiStore()

const editingNickname = ref(false)
const savingName = ref(false)
const uploadingAvatar = ref(false)
const syncing = ref(false)
const checkingApi = ref(false)
const showDevTools = ref(false)
const nicknameDraft = ref('')
const apiBaseUrl = ref(getApiBaseUrl())

const userInfo = computed(() => userStore.userInfo)
const avatar = computed(() => userInfo.value.avatar || '')
const displayName = computed(
  () => userInfo.value.nickname || userInfo.value.username || '寻根家人',
)
const currentFamily = computed(() => familyStore.currentFamily)
const roleLabel = computed(() =>
  userInfo.value.role === 'admin' ? '系统管理员账号' : '微信授权登录',
)

const currentSyncState = computed(() =>
  currentFamily.value ? familyStore.getSyncState(currentFamily.value.id) : 'none',
)

const syncStatusClass = computed(() => {
  if (currentSyncState.value === 'localized') {
    return 'status-ok'
  }
  if (currentSyncState.value === 'stale' || currentSyncState.value === 'failed') {
    return 'status-warn'
  }
  return ''
})

const syncStateText = computed(() => {
  if (!currentFamily.value) {
    return '未选择家族'
  }
  const map: Record<string, string> = {
    none: '未下载（进山前建议下载）',
    syncing: `正在下载 ${familyStore.syncProgress[currentFamily.value.id] || 0}%`,
    localized: '已备妥 · 断网可用',
    stale: '有新内容可更新',
    failed: '上次下载未完成',
  }
  return map[currentSyncState.value] || '未下载'
})

watch(
  () => userInfo.value.nickname,
  (nickname) => {
    nicknameDraft.value = nickname || ''
  },
  { immediate: true },
)

onShow(async () => {
  await familyStore.fetchFamilies().catch(() => null)
  if (familyStore.currentFamilyId) {
    await familyStore.fetchAncestors().catch(() => null)
  }
})

const onCareModeSwitch = (event: any) => {
  uiStore.setCareMode(Boolean(event.detail?.value), true)
}

const toggleNicknameEdit = () => {
  editingNickname.value = !editingNickname.value
  if (editingNickname.value) {
    nicknameDraft.value = userInfo.value.nickname || ''
  }
}

const saveNickname = async () => {
  const nickname = nicknameDraft.value.trim()
  if (!nickname) {
    uni.showToast({
      title: '请输入昵称',
      icon: 'none',
    })
    return
  }

  savingName.value = true
  try {
    await userStore.setUserNickname(nickname)
    editingNickname.value = false
    uni.showToast({
      title: '昵称已更新',
      icon: 'success',
    })
  } catch (error: any) {
    uni.showToast({
      title: error?.message || '保存失败',
      icon: 'none',
    })
  } finally {
    savingName.value = false
  }
}

const chooseAvatar = () => {
  if (uploadingAvatar.value) {
    return
  }
  uni.chooseImage({
    count: 1,
    sizeType: ['compressed'],
    sourceType: ['album', 'camera'],
    async success(result) {
      const filePath = Array.isArray(result.tempFilePaths)
        ? result.tempFilePaths[0]
        : result.tempFilePaths
      if (!filePath) {
        return
      }

      uploadingAvatar.value = true
      try {
        await userStore.setUserAvatar(filePath)
        uni.showToast({
          title: '头像已更新',
          icon: 'success',
        })
      } catch (error: any) {
        uni.showToast({
          title: error?.message || '头像上传失败',
          icon: 'none',
        })
      } finally {
        uploadingAvatar.value = false
      }
    },
  })
}

const downloadPacket = async () => {
  if (!currentFamily.value) {
    return
  }
  syncing.value = true
  try {
    await familyStore.downloadOfflinePacket(currentFamily.value.id)
    uni.showToast({
      title: '离线包已更新',
      icon: 'success',
    })
  } catch (error: any) {
    uni.showToast({
      title: error?.message || '下载失败，请稍后重试',
      icon: 'none',
    })
  } finally {
    syncing.value = false
  }
}

const goFamily = () => {
  uni.switchTab({
    url: '/pages/family/manager',
  })
}

const saveApiBaseUrl = (toast = true) => {
  apiBaseUrl.value = normalizeBaseUrl(apiBaseUrl.value)
  storage.setApiBaseUrl(apiBaseUrl.value)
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

const confirmLogout = () => {
  uni.showModal({
    title: '退出登录',
    content: '确认退出当前账号吗？已下载的本地离线包不会丢失。',
    confirmColor: '#A93F2E',
    confirmText: '退出登录',
    success(res) {
      if (!res.confirm) {
        return
      }
      userStore.clearUserInfo()
      uni.reLaunch({
        url: '/pages/auth/login',
      })
    },
  })
}
</script>

<style lang="scss" scoped>
.profile-page {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.profile-head {
  display: flex;
  align-items: center;
  gap: 14px;
}

.avatar-wrap {
  position: relative;
  flex: 0 0 68px;
  width: 68px;
  height: 68px;
  border-radius: 14px;
  overflow: hidden;
}

.avatar {
  width: 100%;
  height: 100%;
  background: var(--xg-surface-muted);
}

.avatar.placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--xg-white);
  font-size: 28px;
  font-weight: 700;
  background: var(--xg-primary);
}

.avatar-tip {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  padding: 2px 0;
  color: #fff;
  font-size: 11px;
  text-align: center;
  background: rgba(32, 28, 24, 0.56);
}

.identity {
  flex: 1;
  min-width: 0;
}

.name-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.user-name {
  overflow: hidden;
  color: var(--xg-ink);
  font-size: var(--xg-fs-lg);
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.edit-link {
  flex: 0 0 auto;
  padding: 4px 10px;
  color: var(--xg-primary);
  font-size: var(--xg-fs-xs);
  font-weight: 600;
  background: var(--xg-primary-soft);
  border-radius: 999px;
}

.user-sub {
  display: block;
  margin-top: 6px;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
}

.nickname-editor,
.api-row {
  display: flex;
  align-items: stretch;
  gap: 10px;
  margin-top: 14px;
}

.nickname-editor .xg-input,
.api-row .xg-input {
  flex: 1;
}

.save-name-btn {
  flex: 0 0 76px;
  height: var(--xg-input-h);
  margin: 0;
  color: var(--xg-white);
  font-size: var(--xg-fs-sm);
  background: var(--xg-primary);
  border-radius: var(--xg-radius-sm);
}

/* 关怀模式卡 */
.care-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
}

.care-info {
  flex: 1;
  min-width: 0;
}

.card-title {
  display: block;
  color: var(--xg-ink);
  font-size: var(--xg-fs-md);
  font-weight: 700;
}

.care-desc {
  display: block;
  margin-top: 4px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-xs);
  line-height: 1.55;
}

/* 信息行 */
.family-summary {
  margin-top: 10px;
}

.info-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 0;
  border-bottom: 1px solid var(--xg-border);
}

.info-row:last-child {
  border-bottom: 0;
}

.info-label {
  flex: 0 0 auto;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-sm);
}

.info-value {
  flex: 1;
  min-width: 0;
  color: var(--xg-ink);
  font-size: var(--xg-fs-sm);
  font-weight: 600;
  text-align: right;
}

.status-ok {
  color: var(--xg-primary);
}

.status-warn {
  color: var(--xg-gold);
}

.empty-box {
  margin-top: 12px;
  padding: 14px;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-sm);
  background: var(--xg-surface-muted);
  border-radius: var(--xg-radius-sm);
}

.card-actions {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  margin-top: 14px;
}

/* 开发者折叠区 */
.fold-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.dev-title,
.dev-sub {
  display: block;
}

.dev-title {
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-base);
  font-weight: 600;
}

.dev-sub {
  margin-top: 2px;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
}

.fold-arrow {
  flex: 0 0 auto;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
}

.dev-body {
  margin-top: 12px;
  padding-top: 10px;
  border-top: 1px solid var(--xg-border);
}

.mt-10 {
  margin-top: 10px;
}

.logout-btn {
  margin-top: 4px;
}
</style>
