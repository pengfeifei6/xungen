<template>
  <view class="xg-page home-page" :class="{ 'care-mode': uiStore.careMode }">
    <!-- 顶部品牌与大字切换 -->
    <view class="masthead">
      <view class="brand">
        <view class="xg-seal brand-seal">根</view>
        <view class="brand-text">
          <text class="brand-title">寻根</text>
          <text class="brand-sub">留住先辈足迹，归途不再迷失</text>
        </view>
      </view>
      <view
        class="xg-care-toggle"
        :class="{ active: uiStore.careMode }"
        @click="uiStore.toggleCareMode(true)"
      >
        {{ uiStore.careMode ? '标准字' : '大字版' }}
      </view>
    </view>

    <!-- 仅在断网时提示离线状态 -->
    <view v-if="familyStore.isOffline" class="offline-banner">
      <view class="status-dot dot-warn" />
      <text class="offline-text">当前无网络，已自动切换至本地离线档案</text>
    </view>

    <!-- 未登录：简约引导卡 -->
    <view v-if="!isLogined" class="xg-card welcome-card">
      <text class="welcome-title">为家族留下一份带得进山的记忆</text>
      <text class="welcome-desc">
        在有网时与家人共建先辈档案并下载离线包，进山无信号也能通过罗盘与照片准确找到先辈长眠处。
      </text>

      <view class="guide-steps">
        <view class="guide-step">
          <text class="step-num">1</text>
          <view class="step-body">
            <text class="step-title">共建家族圈</text>
            <text class="step-desc">创建家族或输入 6 位邀请码，与家人共享档案</text>
          </view>
        </view>
        <view class="guide-step">
          <text class="step-num">2</text>
          <view class="step-body">
            <text class="step-title">记下位置与路引</text>
            <text class="step-desc">记录先辈生平、墓地位置、实景照片与口述路引</text>
          </view>
        </view>
        <view class="guide-step">
          <text class="step-num">3</text>
          <view class="step-body">
            <text class="step-title">离线进山寻路</text>
            <text class="step-desc">出行前一键备好离线包，山林无信号照常导航</text>
          </view>
        </view>
      </view>

      <button class="xg-btn-primary welcome-cta" @click="toLogin">微信一键登录</button>
    </view>

    <!-- 已登录但尚未加入家族圈 -->
    <view v-else-if="!currentFamily" class="xg-card empty-card">
      <text class="empty-title">开启您的家族数字祠堂</text>
      <text class="empty-desc">
        先创建一个属于您的家族圈，或者输入家人分享的 6 位邀请码加入。
      </text>
      <view class="empty-actions">
        <button class="xg-btn-primary" @click="toFamily">创建或加入家族</button>
      </view>
    </view>

    <!-- 已登录且已选择家族 -->
    <template v-else>
      <!-- 家族切换 + 统一离线寻根包卡 -->
      <view class="xg-card family-hub">
        <view class="hub-top">
          <picker
            class="family-picker"
            mode="selector"
            :range="familyNames"
            :value="currentFamilyIndex"
            @change="changeFamily"
          >
            <view class="picker-inner">
              <text class="picker-caption">当前家族圈</text>
              <view class="picker-name-row">
                <text class="picker-name">{{ currentFamily.name }}</text>
                <text v-if="familyStore.families.length > 1" class="picker-arrow">▾</text>
              </view>
            </view>
          </picker>
          <button class="manage-chip" @click="toFamily">管理</button>
        </view>

        <view class="hub-divider" />

        <view class="offline-row">
          <view class="offline-info">
            <view class="offline-title-line">
              <view class="status-dot" :class="syncDotClass" />
              <text class="offline-status">{{ syncHeadline }}</text>
            </view>
            <text class="offline-sub">{{ syncSubtitle }}</text>
          </view>
          <button
            class="sync-chip"
            :class="{ ready: currentSyncState === 'localized' }"
            :loading="isSyncing"
            :disabled="isSyncing || familyStore.isOffline"
            @click="syncOfflinePacket"
          >
            {{ syncButtonLabel }}
          </button>
        </view>

        <view v-if="isSyncing" class="sync-progress-track">
          <view class="sync-progress-fill" :style="{ width: `${currentSyncProgress}%` }" />
        </view>
      </view>

      <!-- 搜索框（档案较多时显示，方便快速查找） -->
      <view v-if="ancestors.length >= 3" class="search-bar">
        <input
          v-model="keyword"
          class="search-input"
          placeholder="搜索先辈姓名、山名地点或备注"
          confirm-type="search"
        />
        <text v-if="keyword" class="search-clear" @click="keyword = ''">清空</text>
      </view>

      <!-- 先辈名录区 -->
      <view class="section-bar">
        <text class="section-title">先辈名录（{{ filteredAncestors.length }}）</text>
        <button class="add-chip" @click="toAddGrave">+ 录入先辈</button>
      </view>

      <view v-if="!ancestors.length" class="xg-card empty-card compact">
        <text class="empty-title">还没有先辈档案</text>
        <text class="empty-desc">
          录入先辈姓名、墓地位置、照片和语音路引，家人随时可查看并离线寻路。
        </text>
        <view class="empty-actions">
          <button class="xg-btn-primary" @click="toAddGrave">录入第一位先辈</button>
        </view>
      </view>

      <view v-else-if="!filteredAncestors.length" class="xg-card empty-card compact">
        <text class="empty-title">未找到匹配的先辈档案</text>
        <text class="empty-desc">换个姓名或地点关键词试试看。</text>
      </view>

      <view v-else class="ancestor-list">
        <view
          v-for="ancestor in filteredAncestors"
          :key="ancestor.id"
          class="xg-card ancestor-card"
        >
          <view class="card-body" @click="toDetail(ancestor.id)">
            <view class="card-top">
              <view class="surname-badge">{{ getSurname(ancestor.name) }}</view>
              <view class="card-heading">
                <view class="name-row">
                  <text class="ancestor-name">{{ ancestor.name }}</text>
                  <text class="years-badge">{{ formatYears(ancestor) }}</text>
                </view>
                <text class="location-line">{{ formatLocation(ancestor) }}</text>
              </view>
            </view>

            <text v-if="ancestor.lifeSummary" class="life-summary ellipsis-2">
              {{ ancestor.lifeSummary }}
            </text>

            <view v-if="hasMetaTags(ancestor)" class="tag-row">
              <text v-if="ancestor.media?.images?.length" class="meta-tag">
                实景照 {{ ancestor.media.images.length }} 张
              </text>
              <text v-if="ancestor.media?.voice" class="meta-tag">语音路引</text>
              <text v-if="ancestor.checkins?.length" class="meta-tag gold">
                已祭扫 {{ ancestor.checkins.length }} 次
              </text>
            </view>
          </view>

          <view class="card-footer">
            <button class="card-btn secondary" @click="toDetail(ancestor.id)">查看档案</button>
            <button
              v-if="ancestor.grave"
              class="card-btn primary"
              @click="toRadar(ancestor.id)"
            >
              去寻路
            </button>
            <button v-else class="card-btn secondary" @click="toEditAncestor(ancestor.id)">
              补充位置
            </button>
          </view>
        </view>
      </view>
    </template>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { useFamilyStore } from '@/store/family'
import { useUiStore } from '@/store/ui'
import { useUserStore } from '@/store/user'
import { getAccuracyLabel } from '@/utils/geo'
import type { Ancestor } from '@/types/ancestor'

const userStore = useUserStore()
const familyStore = useFamilyStore()
const uiStore = useUiStore()

const keyword = ref('')

const isLogined = computed(() => userStore.isLogined)
const currentFamily = computed(() => familyStore.currentFamily)
const ancestors = computed(() => familyStore.currentAncestors)
const familyNames = computed(() => familyStore.families.map((family) => family.name))
const currentFamilyIndex = computed(() => {
  const index = familyStore.families.findIndex((family) => family.id === familyStore.currentFamilyId)
  return index >= 0 ? index : 0
})

const filteredAncestors = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  if (!q) {
    return ancestors.value
  }
  return ancestors.value.filter((item) => {
    const text = [item.name, item.lifeSummary, item.grave?.address, item.birthYear, item.deathYear]
      .filter(Boolean)
      .join(' ')
      .toLowerCase()
    return text.includes(q)
  })
})

const currentSyncState = computed(() =>
  currentFamily.value ? familyStore.getSyncState(currentFamily.value.id) : 'none',
)
const currentSyncProgress = computed(() =>
  currentFamily.value ? familyStore.syncProgress[currentFamily.value.id] || 0 : 0,
)
const isSyncing = computed(() => currentSyncState.value === 'syncing')

const syncDotClass = computed(() => {
  if (currentSyncState.value === 'localized') {
    return 'dot-ready'
  }
  if (currentSyncState.value === 'stale' || currentSyncState.value === 'failed') {
    return 'dot-warn'
  }
  return 'dot-idle'
})

const formatSyncTime = (iso?: string) => {
  if (!iso) {
    return ''
  }
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) {
    return ''
  }
  const pad = (n: number) => String(n).padStart(2, '0')
  const now = new Date()
  const sameDay =
    date.getFullYear() === now.getFullYear() &&
    date.getMonth() === now.getMonth() &&
    date.getDate() === now.getDate()
  if (sameDay) {
    return `今日 ${pad(date.getHours())}:${pad(date.getMinutes())} 同步`
  }
  return `${date.getMonth() + 1}月${date.getDate()}日 同步`
}

const syncHeadline = computed(() => {
  if (currentSyncState.value === 'syncing') {
    return `正在准备离线包 ${currentSyncProgress.value}%`
  }
  if (currentSyncState.value === 'localized') {
    return '进山离线包已备妥'
  }
  if (currentSyncState.value === 'stale') {
    return '家族档案有更新'
  }
  if (currentSyncState.value === 'failed') {
    return '上次离线包下载未完成'
  }
  return '进山前建议先下载离线包'
})

const syncSubtitle = computed(() => {
  if (!currentFamily.value) {
    return ''
  }
  if (currentSyncState.value === 'localized') {
    const timeText = formatSyncTime(familyStore.getLastSyncedAt(currentFamily.value.id))
    return timeText
      ? `${timeText} · 含 ${ancestors.value.length} 份档案，断网可用`
      : `含 ${ancestors.value.length} 份档案，断网可用`
  }
  if (currentSyncState.value === 'stale') {
    return '建议在有网时更新，确保山林中查看最新位置与照片'
  }
  return '下载后照片、语音路引与坐标均存至手机本地'
})

const syncButtonLabel = computed(() => {
  if (isSyncing.value) {
    return '下载中'
  }
  if (currentSyncState.value === 'localized') {
    return '更新'
  }
  if (currentSyncState.value === 'stale') {
    return '立即更新'
  }
  return '一键下载'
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
  keyword.value = ''
  familyStore.setCurrentFamily(family.id)
  await familyStore.fetchAncestors(family.id)
}

const syncOfflinePacket = async () => {
  if (!currentFamily.value) {
    return
  }
  try {
    await familyStore.downloadOfflinePacket(currentFamily.value.id)
    uni.showToast({
      title: '离线包已备妥',
      icon: 'success',
    })
  } catch (error: any) {
    uni.showToast({
      title: error?.message || '下载失败，请稍后重试',
      icon: 'none',
    })
  }
}

const getSurname = (name?: string) => {
  const clean = (name || '').trim()
  return clean ? clean.slice(0, 1) : '祖'
}

const formatYears = (ancestor: Ancestor) => {
  if (!ancestor.birthYear && !ancestor.deathYear) {
    return '生卒年未填'
  }
  return `${ancestor.birthYear || '?'} — ${ancestor.deathYear || '?'}`
}

const formatLocation = (ancestor: Ancestor) => {
  if (!ancestor.grave) {
    return '暂未记录墓地位置'
  }
  if (ancestor.grave.address) {
    return ancestor.grave.address
  }
  return getAccuracyLabel(ancestor.grave.accuracy)
}

const hasMetaTags = (ancestor: Ancestor) =>
  Boolean(ancestor.media?.images?.length || ancestor.media?.voice || ancestor.checkins?.length)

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
  familyStore.clearEditingAncestor()
  uni.switchTab({
    url: '/pages/grave/add',
  })
}

const toEditAncestor = (ancestorId: string) => {
  familyStore.setEditingAncestor(ancestorId)
  uni.switchTab({
    url: '/pages/grave/add',
  })
}

const toDetail = (ancestorId: string) => {
  familyStore.setCurrentAncestor(ancestorId)
  uni.navigateTo({
    url: `/pages/grave/detail?ancestor_id=${encodeURIComponent(ancestorId)}`,
  })
}

const toRadar = (ancestorId: string) => {
  familyStore.setCurrentAncestor(ancestorId)
  uni.navigateTo({
    url: `/pages/grave/radar?ancestor_id=${encodeURIComponent(ancestorId)}`,
  })
}
</script>

<style lang="scss" scoped>
.masthead {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 6px 2px 16px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
  flex: 1;
}

.brand-seal {
  flex: 0 0 42px;
  width: 42px;
  height: 42px;
  font-size: 20px;
  border-radius: 10px;
}

.brand-text {
  min-width: 0;
  flex: 1;
}

.brand-title,
.brand-sub {
  display: block;
}

.brand-title {
  color: var(--xg-ink);
  font-size: var(--xg-fs-xl);
  font-weight: 700;
  line-height: 1.2;
  letter-spacing: 2px;
}

.brand-sub {
  margin-top: 3px;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
  line-height: 1.4;
}

.offline-banner {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 14px;
  padding: 12px 14px;
  background: var(--xg-seal-soft);
  border: 1px solid rgba(169, 63, 46, 0.2);
  border-radius: var(--xg-radius-sm);
}

.offline-text {
  color: var(--xg-seal);
  font-size: var(--xg-fs-sm);
  font-weight: 600;
}

.status-dot {
  flex: 0 0 8px;
  width: 8px;
  height: 8px;
  border-radius: 50%;
}

.dot-ready {
  background: #2f7d57;
}

.dot-warn {
  background: #c56a2d;
}

.dot-idle {
  background: #a09689;
}

/* 未登录引导卡 */
.welcome-card {
  padding: 24px 20px;
}

.welcome-title,
.welcome-desc {
  display: block;
}

.welcome-title {
  color: var(--xg-ink);
  font-size: var(--xg-fs-lg);
  font-weight: 700;
  line-height: 1.35;
}

.welcome-desc {
  margin-top: 10px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-sm);
  line-height: 1.7;
}

.guide-steps {
  display: flex;
  flex-direction: column;
  gap: 14px;
  margin-top: 20px;
  padding-top: 18px;
  border-top: 1px solid var(--xg-border);
}

.guide-step {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.step-num {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 28px;
  width: 28px;
  height: 28px;
  color: var(--xg-primary);
  font-size: var(--xg-fs-sm);
  font-weight: 700;
  background: var(--xg-primary-soft);
  border-radius: 50%;
}

.step-body {
  flex: 1;
  min-width: 0;
}

.step-title,
.step-desc {
  display: block;
}

.step-title {
  color: var(--xg-ink);
  font-size: var(--xg-fs-base);
  font-weight: 600;
}

.step-desc {
  margin-top: 2px;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
  line-height: 1.55;
}

.welcome-cta {
  margin-top: 22px;
}

/* 家族与离线包中心卡 */
.family-hub {
  padding: 16px;
}

.hub-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.family-picker {
  flex: 1;
  min-width: 0;
}

.picker-caption {
  display: block;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
}

.picker-name-row {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 3px;
}

.picker-name {
  overflow: hidden;
  color: var(--xg-ink);
  font-size: var(--xg-fs-lg);
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.picker-arrow {
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-sm);
}

.manage-chip {
  flex: 0 0 auto;
  height: var(--xg-btn-sm-h);
  margin: 0;
  padding: 0 14px;
  color: var(--xg-primary);
  font-size: var(--xg-fs-sm);
  background: var(--xg-primary-soft);
  border-radius: var(--xg-radius-sm);
}

.hub-divider {
  height: 1px;
  margin: 14px 0;
  background: var(--xg-border);
}

.offline-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.offline-info {
  flex: 1;
  min-width: 0;
}

.offline-title-line {
  display: flex;
  align-items: center;
  gap: 8px;
}

.offline-status {
  color: var(--xg-ink);
  font-size: var(--xg-fs-sm);
  font-weight: 600;
}

.offline-sub {
  display: block;
  margin-top: 4px;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
  line-height: 1.5;
}

.sync-chip {
  flex: 0 0 auto;
  height: var(--xg-btn-sm-h);
  margin: 0;
  padding: 0 14px;
  color: var(--xg-white);
  font-size: var(--xg-fs-sm);
  background: var(--xg-primary);
  border-radius: var(--xg-radius-sm);
}

.sync-chip.ready {
  color: var(--xg-primary);
  background: var(--xg-primary-soft);
}

.sync-progress-track {
  width: 100%;
  height: 4px;
  margin-top: 12px;
  overflow: hidden;
  background: var(--xg-surface-muted);
  border-radius: 999px;
}

.sync-progress-fill {
  height: 100%;
  background: var(--xg-primary);
  border-radius: 999px;
  transition: width 0.2s ease;
}

/* 搜索栏 */
.search-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 14px;
  padding: 0 14px;
  height: var(--xg-input-h);
  background: var(--xg-surface);
  border: 1px solid var(--xg-border);
  border-radius: var(--xg-radius-sm);
}

.search-input {
  flex: 1;
  height: 100%;
  font-size: var(--xg-fs-base);
}

.search-clear {
  flex: 0 0 auto;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-sm);
  padding: 4px 6px;
}

/* 分区标题 */
.section-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 20px;
  margin-bottom: 12px;
}

.section-title {
  color: var(--xg-ink);
  font-size: var(--xg-fs-md);
  font-weight: 700;
}

.add-chip {
  flex: 0 0 auto;
  height: var(--xg-btn-sm-h);
  margin: 0;
  padding: 0 14px;
  color: var(--xg-primary);
  font-size: var(--xg-fs-sm);
  background: var(--xg-surface);
  border: 1px solid var(--xg-border-strong);
  border-radius: 999px;
}

/* 空状态 */
.empty-card {
  padding: 28px 20px;
  text-align: center;
}

.empty-card.compact {
  padding: 24px 18px;
}

.empty-title,
.empty-desc {
  display: block;
}

.empty-title {
  color: var(--xg-ink);
  font-size: var(--xg-fs-md);
  font-weight: 700;
}

.empty-desc {
  margin-top: 8px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-sm);
  line-height: 1.65;
}

.empty-actions {
  margin-top: 18px;
}

/* 先辈卡片 */
.ancestor-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.ancestor-card {
  padding: 0;
  overflow: hidden;
}

.card-body {
  padding: var(--xg-card-pad);
}

.card-top {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.surname-badge {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 44px;
  width: 44px;
  height: 44px;
  color: var(--xg-primary);
  font-size: 20px;
  font-weight: 700;
  background: var(--xg-primary-soft);
  border-radius: 10px;
}

.card-heading {
  flex: 1;
  min-width: 0;
}

.name-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}

.ancestor-name {
  color: var(--xg-ink);
  font-size: var(--xg-fs-md);
  font-weight: 700;
  line-height: 1.3;
}

.years-badge {
  color: var(--xg-gold);
  font-size: var(--xg-fs-xs);
  font-weight: 600;
  white-space: nowrap;
}

.location-line {
  display: block;
  margin-top: 4px;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
  line-height: 1.45;
}

.life-summary {
  margin-top: 12px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-sm);
  line-height: 1.65;
}

.tag-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 12px;
}

.meta-tag {
  padding: 3px 10px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-xs);
  background: var(--xg-surface-muted);
  border-radius: 6px;
}

.meta-tag.gold {
  color: var(--xg-gold);
  background: var(--xg-gold-soft);
}

.card-footer {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  padding: 12px var(--xg-card-pad) 16px;
  background: #faf7f1;
  border-top: 1px solid var(--xg-border);
}

.card-btn {
  width: 100%;
  height: var(--xg-btn-sm-h);
  margin: 0;
  font-size: var(--xg-fs-sm);
  border-radius: var(--xg-radius-sm);
}

.card-btn.primary {
  color: var(--xg-white);
  background: var(--xg-primary);
}

.card-btn.secondary {
  color: var(--xg-primary);
  background: var(--xg-surface);
  border: 1px solid var(--xg-border-strong);
}
</style>
