<template>
  <view class="page">
    <view class="hero">
      <view>
        <text class="eyebrow">数字祠堂</text>
        <text class="title">祖先在哪里</text>
        <text class="summary">先在家中备好离线寻根包，再进山寻墓。</text>
      </view>
      <button v-if="!isLogined" class="login-button" @click="toLogin">登录</button>
    </view>

    <view class="network-strip" :class="{ offline: familyStore.isOffline }">
      <text>{{ familyStore.isOffline ? '当前无网络：已启用本地优先模式' : '当前在线：可同步离线包' }}</text>
    </view>

    <view class="family-row">
      <picker
        class="family-picker"
        mode="selector"
        :range="familyNames"
        :value="currentFamilyIndex"
        @change="changeFamily"
      >
        <view class="picker-content">
          <text class="picker-label">当前家族圈</text>
          <text class="picker-value">{{ currentFamily?.name || '请选择家族圈' }}</text>
        </view>
      </picker>
      <button class="manage-button" @click="toFamily">管理</button>
    </view>

    <view v-if="!isLogined" class="empty-block">
      <text class="empty-title">登录后同步家族数据</text>
      <text class="empty-desc">微信授权后即可创建家族圈、录入墓地，并下载离线寻根包。</text>
    </view>

    <view v-else-if="!currentFamily" class="empty-block">
      <text class="empty-title">还没有家族圈</text>
      <text class="empty-desc">先创建家族或输入邀请码加入，再开始共建数字祠堂。</text>
      <button class="primary-button" @click="toFamily">去创建家族</button>
    </view>

    <view v-else class="ancestor-list">
      <view class="section-title">
        <text>先辈档案</text>
        <button class="text-button" @click="toAddGrave">新增墓地</button>
      </view>

      <view v-if="!ancestors.length" class="empty-block compact">
        <text class="empty-title">暂无先辈档案</text>
        <text class="empty-desc">录入墓地坐标、照片与语音路引后，家人即可离线寻路。</text>
      </view>

      <view v-for="ancestor in ancestors" :key="ancestor.id" class="ancestor-card">
        <view class="ancestor-main" @click="toRadar(ancestor.id)">
          <view class="ancestor-name-line">
            <text class="ancestor-name">{{ ancestor.name }}</text>
            <text class="years">{{ formatYears(ancestor) }}</text>
          </view>
          <text class="life-summary">{{ ancestor.lifeSummary || '尚未录入生平摘要' }}</text>
          <view class="grave-meta">
            <text>打卡 {{ ancestor.checkins?.length || 0 }} 次</text>
            <text v-if="ancestor.grave">
              坐标 {{ ancestor.grave.latitude.toFixed(6) }},
              {{ ancestor.grave.longitude.toFixed(6) }}
            </text>
            <text v-else>待录入墓地坐标</text>
          </view>
        </view>

        <view class="card-actions">
          <view class="sync-state" :class="syncStateClass(currentFamily.id)">
            {{ syncStateText(currentFamily.id) }}
          </view>
          <button
            class="sync-button"
            :loading="isSyncing(currentFamily.id)"
            :disabled="isSyncing(currentFamily.id) || familyStore.isOffline"
            @click.stop="syncOfflinePacket(currentFamily.id)"
          >
            {{ syncButtonText(currentFamily.id) }}
          </button>
        </view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { useFamilyStore } from '@/store/family'
import { useUserStore } from '@/store/user'
import type { Ancestor } from '@/types/ancestor'

const userStore = useUserStore()
const familyStore = useFamilyStore()

const isLogined = computed(() => userStore.isLogined)
const currentFamily = computed(() => familyStore.currentFamily)
const ancestors = computed(() => familyStore.currentAncestors)
const familyNames = computed(() => familyStore.families.map((family) => family.name))
const currentFamilyIndex = computed(() => {
  const index = familyStore.families.findIndex((family) => family.id === familyStore.currentFamilyId)
  return index >= 0 ? index : 0
})

onShow(async () => {
  if (!isLogined.value) {
    return
  }

  await familyStore.fetchFamilies()
  if (familyStore.currentFamilyId) {
    await familyStore.fetchAncestors()
  }
})

const changeFamily = async (event: any) => {
  const family = familyStore.families[Number(event.detail.value)]
  if (!family) {
    return
  }
  familyStore.setCurrentFamily(family.id)
  await familyStore.fetchAncestors(family.id)
}

const syncStateText = (familyId: string) => {
  const state = familyStore.getSyncState(familyId)
  const progress = familyStore.syncProgress[familyId] || 0
  const map = {
    none: '未同步',
    syncing: `同步中 ${progress}%`,
    localized: '已加密本地化',
    stale: '有云端更新',
    failed: '同步失败',
  }
  return map[state]
}

const syncStateClass = (familyId: string) => familyStore.getSyncState(familyId)

const isSyncing = (familyId: string) => familyStore.getSyncState(familyId) === 'syncing'

const syncButtonText = (familyId: string) =>
  familyStore.getSyncState(familyId) === 'localized' ? '重新同步' : '同步离线寻根包'

const syncOfflinePacket = async (familyId: string) => {
  try {
    await familyStore.downloadOfflinePacket(familyId)
    uni.showToast({
      title: '离线包已就绪',
      icon: 'success',
    })
  } catch (error: any) {
    uni.showToast({
      title: error?.message || '同步失败',
      icon: 'none',
    })
  }
}

const formatYears = (ancestor: Ancestor) => {
  if (!ancestor.birthYear && !ancestor.deathYear) {
    return '生平待补'
  }
  return `${ancestor.birthYear || '?'} - ${ancestor.deathYear || '?'}`
}

const toLogin = () => {
  uni.navigateTo({
    url: '/pages/auth/login',
  })
}

const toFamily = () => {
  uni.switchTab({
    url: '/pages/family/manager',
  })
}

const toAddGrave = () => {
  uni.switchTab({
    url: '/pages/grave/add',
  })
}

const toRadar = (ancestorId: string) => {
  familyStore.setCurrentAncestor(ancestorId)
  uni.switchTab({
    url: '/pages/grave/radar',
  })
}
</script>

<style lang="scss" scoped>
.page {
  min-height: 100vh;
  padding: 18px 16px 28px;
  background: linear-gradient(180deg, #eef4ee 0%, #f8f3ea 42%, #f4eadb 100%);
  box-sizing: border-box;
}

.hero {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 14px;
  padding: 20px 0 14px;
}

.hero > view {
  flex: 1;
  min-width: 0;
}

.eyebrow,
.title,
.summary {
  display: block;
}

.eyebrow {
  color: #9d6a38;
  font-size: 12px;
  font-weight: 700;
}

.title {
  margin-top: 6px;
  color: #30241c;
  font-size: 27px;
  font-weight: 800;
  line-height: 1.2;
}

.summary {
  margin-top: 8px;
  color: #7c6d5f;
  font-size: 13px;
  line-height: 1.65;
}

.login-button,
.manage-button,
.primary-button,
.sync-button,
.text-button {
  border-radius: 8px;
}

.login-button {
  flex: 0 0 74px;
  width: 74px;
  height: 36px;
  margin: 0;
  color: #fff8ed;
  font-size: 13px;
  background: #7a5635;
}

.network-strip {
  padding: 10px 12px;
  color: #614731;
  font-size: 12px;
  line-height: 1.5;
  background: #efe0c6;
  border-radius: 8px;
}

.network-strip text {
  display: block;
}

.network-strip.offline {
  color: #fff8ed;
  background: #8e3d24;
}

.family-row {
  display: flex;
  align-items: stretch;
  gap: 10px;
  margin-top: 14px;
}

.family-picker {
  flex: 1;
  min-width: 0;
}

.picker-content {
  min-height: 58px;
  padding: 12px;
  background: #fffaf2;
  border: 1px solid rgba(122, 86, 53, 0.12);
  border-radius: 8px;
}

.picker-label,
.picker-value {
  display: block;
}

.picker-label {
  color: #a08b75;
  font-size: 11px;
}

.picker-value {
  margin-top: 5px;
  overflow: hidden;
  color: #392a20;
  font-size: 16px;
  font-weight: 700;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.manage-button {
  flex: 0 0 74px;
  width: 74px;
  height: 58px;
  margin: 0;
  color: #7a5635;
  font-size: 13px;
  background: #fffaf2;
  border: 1px solid rgba(122, 86, 53, 0.14);
}

.empty-block {
  margin-top: 18px;
  padding: 24px 18px;
  text-align: center;
  background: #fffaf2;
  border: 1px dashed rgba(122, 86, 53, 0.22);
  border-radius: 8px;
}

.empty-block.compact {
  padding: 18px;
}

.empty-title,
.empty-desc {
  display: block;
}

.empty-title {
  color: #38281e;
  font-size: 16px;
  font-weight: 700;
}

.empty-desc {
  margin-top: 8px;
  color: #857361;
  font-size: 13px;
  line-height: 1.7;
}

.primary-button {
  width: 160px;
  height: 40px;
  margin-top: 18px;
  color: #fff8ed;
  font-size: 14px;
  background: #7a5635;
}

.ancestor-list {
  margin-top: 18px;
}

.section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  color: #30241c;
  font-size: 18px;
  font-weight: 800;
}

.section-title > text {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.text-button {
  flex: 0 0 94px;
  width: 94px;
  height: 34px;
  margin: 0;
  color: #7a5635;
  font-size: 13px;
  background: transparent;
  border: 1px solid rgba(122, 86, 53, 0.18);
}

.ancestor-card {
  margin-top: 12px;
  padding: 16px;
  overflow: hidden;
  background: #fffaf2;
  border: 1px solid rgba(122, 86, 53, 0.12);
  border-radius: 8px;
  box-shadow: 0 8px 20px rgba(88, 63, 39, 0.06);
}

.ancestor-main {
  min-width: 0;
}

.ancestor-name-line {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-width: 0;
}

.ancestor-name {
  min-width: 0;
  overflow: hidden;
  color: #31241c;
  font-size: 18px;
  font-weight: 800;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.years {
  flex: 0 0 auto;
  color: #9f805b;
  font-size: 12px;
}

.life-summary {
  display: -webkit-box;
  margin-top: 10px;
  overflow: hidden;
  color: #6f6256;
  font-size: 13px;
  line-height: 1.6;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.grave-meta {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-top: 12px;
  color: #9a8976;
  font-size: 11px;
}

.grave-meta text {
  display: block;
  line-height: 1.45;
}

.card-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 14px;
}

.sync-state {
  flex: 1;
  min-width: 0;
  color: #91724b;
  font-size: 12px;
}

.sync-state.localized {
  color: #3d7c57;
}

.sync-state.stale,
.sync-state.failed {
  color: #a34e2c;
}

.sync-button {
  flex: 0 1 146px;
  width: 146px;
  min-width: 118px;
  height: 38px;
  margin: 0;
  color: #fff8ed;
  font-size: 12px;
  background: #7a5635;
}
</style>
