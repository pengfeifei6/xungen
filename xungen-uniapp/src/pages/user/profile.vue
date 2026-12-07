<template>
  <view class="page">
    <view class="profile-head">
      <image v-if="avatar" class="avatar" :src="avatar" mode="aspectFill" />
      <view v-else class="avatar placeholder">{{ displayName.slice(0, 1) }}</view>
      <view class="identity">
        <text class="name">{{ displayName }}</text>
        <text class="meta">{{ roleText }} · ID {{ userInfo.id || '--' }}</text>
      </view>
    </view>

    <view class="panel">
      <text class="panel-title">个人资料</text>
      <view class="info-row">
        <text class="label">用户名</text>
        <text class="value">{{ userInfo.username || '微信用户' }}</text>
      </view>
      <view class="info-row">
        <text class="label">OpenID</text>
        <text class="value ellipsis">{{ userInfo.openid || '账号登录未返回' }}</text>
      </view>
      <view class="edit-row">
        <input v-model="nicknameDraft" class="input" placeholder="设置昵称" />
        <button class="small-button" :loading="savingName" @click="saveNickname">保存</button>
      </view>
      <button class="secondary-button" :loading="uploadingAvatar" @click="chooseAvatar">更换头像</button>
    </view>

    <view class="panel">
      <text class="panel-title">当前家族</text>
      <view v-if="currentFamily" class="family-card">
        <text class="family-name">{{ currentFamily.name }}</text>
        <text class="family-meta">
          邀请码 {{ currentFamily.inviteCode || '--' }} ·
          {{ currentFamily.role === 'admin' ? '管理员' : '成员' }} ·
          {{ currentFamily.memberCount || 1 }} 位成员
        </text>
      </view>
      <view v-else class="empty-state">
        <text>还没有加入家族圈</text>
      </view>
      <button class="secondary-button" @click="goFamily">管理家族圈</button>
    </view>

    <view class="panel">
      <text class="panel-title">离线寻根包</text>
      <view class="info-row">
        <text class="label">同步状态</text>
        <text class="value">{{ syncStateText }}</text>
      </view>
      <view class="info-row">
        <text class="label">先辈档案</text>
        <text class="value">{{ familyStore.currentAncestors.length }} 份</text>
      </view>
      <button
        class="secondary-button"
        :loading="syncing"
        :disabled="!currentFamily"
        @click="downloadPacket"
      >
        下载/更新离线包
      </button>
    </view>

    <view class="panel">
      <text class="panel-title">联调接口</text>
      <view class="edit-row">
        <input v-model="apiBaseUrl" class="input" placeholder="http://192.168.1.23:8000" />
        <button class="small-button" @click="saveApiBaseUrl">保存</button>
      </view>
      <button class="secondary-button" :loading="checkingApi" @click="checkApi">检测接口状态</button>
    </view>

    <button class="logout-button" @click="logout">退出登录</button>
  </view>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { useFamilyStore } from '@/store/family'
import { useUserStore } from '@/store/user'
import { checkApiReady, getApiBaseUrl, normalizeBaseUrl } from '@/utils/request'
import { storage } from '@/utils/storage'

const userStore = useUserStore()
const familyStore = useFamilyStore()

const savingName = ref(false)
const uploadingAvatar = ref(false)
const syncing = ref(false)
const checkingApi = ref(false)
const nicknameDraft = ref('')
const apiBaseUrl = ref(getApiBaseUrl())

const userInfo = computed(() => userStore.userInfo)
const avatar = computed(() => userInfo.value.avatar || '')
const displayName = computed(() => userInfo.value.nickname || userInfo.value.username || '未命名用户')
const currentFamily = computed(() => familyStore.currentFamily)
const roleText = computed(() => (userInfo.value.role === 'admin' ? '管理员账号' : '普通用户'))
const syncStateText = computed(() => {
  if (!currentFamily.value) {
    return '未选择家族'
  }
  const state = familyStore.getSyncState(currentFamily.value.id)
  const map: Record<string, string> = {
    none: '未下载',
    syncing: `同步中 ${familyStore.syncProgress[currentFamily.value.id] || 0}%`,
    localized: '已本地化',
    stale: '有更新',
    failed: '同步失败',
  }
  return map[state] || state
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
    uni.showToast({
      title: '已保存',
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
          title: error?.message || '上传失败',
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
      title: error?.message || '同步失败',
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

const logout = () => {
  userStore.clearUserInfo()
  uni.reLaunch({
    url: '/pages/auth/login',
  })
}
</script>

<style lang="scss" scoped>
.page {
  min-height: 100vh;
  padding: 18px 16px 32px;
  background: linear-gradient(180deg, #eef4ee 0%, #f8f3ea 45%, #f4eadb 100%);
  box-sizing: border-box;
}

.profile-head {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 18px 0 8px;
}

.avatar {
  flex: 0 0 66px;
  width: 66px;
  height: 66px;
  border-radius: 8px;
  background: #efe0c6;
}

.avatar.placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff8ed;
  font-size: 28px;
  font-weight: 800;
  background: #8e3d24;
}

.identity {
  flex: 1;
  min-width: 0;
}

.name,
.meta,
.panel-title,
.label,
.value,
.family-name,
.family-meta,
.empty-state text {
  display: block;
}

.name {
  overflow: hidden;
  color: #30241c;
  font-size: 23px;
  font-weight: 800;
  line-height: 1.25;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.meta {
  margin-top: 7px;
  overflow: hidden;
  color: #806c58;
  font-size: 12px;
  line-height: 1.45;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.panel {
  margin-top: 14px;
  padding: 16px;
  overflow: hidden;
  background: #fffaf2;
  border: 1px solid rgba(122, 86, 53, 0.12);
  border-radius: 8px;
}

.panel-title {
  color: #38281e;
  font-size: 16px;
  font-weight: 800;
}

.info-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-top: 14px;
}

.label {
  flex: 0 0 76px;
  color: #8b7764;
  font-size: 13px;
  line-height: 1.5;
}

.value {
  flex: 1;
  min-width: 0;
  color: #3a2a20;
  font-size: 13px;
  line-height: 1.5;
  text-align: right;
}

.ellipsis {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.edit-row {
  display: flex;
  align-items: stretch;
  gap: 10px;
  margin-top: 14px;
}

.input {
  flex: 1;
  min-width: 0;
  height: 44px;
  padding: 0 12px;
  color: #35261d;
  font-size: 14px;
  background: #f7eddc;
  border-radius: 8px;
  box-sizing: border-box;
}

.small-button {
  flex: 0 0 76px;
  height: 44px;
  margin: 0;
  color: #fff8ed;
  font-size: 14px;
  background: #7a5635;
  border-radius: 8px;
}

.secondary-button,
.logout-button {
  width: 100%;
  height: 44px;
  margin-top: 14px;
  border-radius: 8px;
  font-size: 14px;
  line-height: 1.3;
}

.secondary-button {
  color: #7a5635;
  background: #efe0c6;
}

.family-card {
  margin-top: 14px;
  padding: 12px;
  background: #f7eddc;
  border-radius: 8px;
}

.family-name {
  overflow: hidden;
  color: #38281e;
  font-size: 15px;
  font-weight: 800;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.family-meta {
  margin-top: 6px;
  color: #806c58;
  font-size: 12px;
  line-height: 1.6;
}

.empty-state {
  margin-top: 14px;
  padding: 18px 12px;
  color: #8b7764;
  font-size: 13px;
  line-height: 1.5;
  text-align: center;
  background: #f7eddc;
  border-radius: 8px;
}

.logout-button {
  color: #8e3d24;
  background: transparent;
  border: 1px solid rgba(142, 61, 36, 0.28);
}
</style>
