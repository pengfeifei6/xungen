<template>
  <view class="xg-page detail-page" :class="{ 'care-mode': uiStore.careMode }">
    <view v-if="!ancestor" class="xg-card empty-card">
      <text class="empty-title">未找到该先辈档案</text>
      <text class="empty-desc">档案可能尚未同步或已被移出当前家族圈。</text>
      <button class="xg-btn-primary back-cta" @click="goHome">返回寻根首页</button>
    </view>

    <template v-else>
      <!-- 先辈名片与快捷寻路 -->
      <view class="xg-card hero-card">
        <view class="hero-top">
          <view class="xg-seal hero-seal">{{ getSurname(ancestor.name) }}</view>
          <view class="hero-info">
            <text class="hero-name">{{ ancestor.name }}</text>
            <text class="hero-years">{{ formatYears(ancestor) }}</text>
          </view>
        </view>

        <view v-if="ancestor.grave" class="location-box">
          <view class="location-main">
            <text class="location-title">
              {{ ancestor.grave.address || '已记录墓地位置' }}
            </text>
            <text class="location-sub">{{ accuracyText }}</text>
            <text class="coord-text">
              经纬度 {{ ancestor.grave.latitude.toFixed(6) }}, {{ ancestor.grave.longitude.toFixed(6) }}
            </text>
          </view>
          <button class="copy-coord-btn" @click="copyCoordinates">复制</button>
        </view>

        <view v-else class="location-box empty-loc">
          <text class="location-sub">暂未记录墓地坐标，可点击下方“编辑档案”补充位置。</text>
        </view>

        <view class="nav-actions">
          <button
            class="xg-btn-primary"
            :disabled="!ancestor.grave"
            @click="startRadar"
          >
            罗盘实景寻路
          </button>
          <button
            class="xg-btn-secondary"
            :disabled="!ancestor.grave"
            @click="openMapNavigation"
          >
            微信地图导航
          </button>
        </view>
      </view>

      <!-- 语音路引 -->
      <view v-if="ancestor.media?.voice" class="xg-card section-card">
        <text class="section-title">语音路引</text>
        <text class="section-hint">由家人录制的进山路线说明，支持离线收听</text>
        <view class="voice-player" :class="{ playing: isPlaying }" @click="toggleVoice">
          <view class="voice-icon">{{ isPlaying ? '❚❚' : '▶' }}</view>
          <view class="voice-meta">
            <text class="voice-title">{{ isPlaying ? '正在播放语音路引...' : '点击收听语音路引' }}</text>
            <text class="voice-sub">{{ isPlaying ? '再次点击可暂停' : '听清周边参照物，上山更省心' }}</text>
          </view>
        </view>
      </view>

      <!-- 墓碑与环境实景照片 -->
      <view v-if="ancestor.media?.images?.length" class="xg-card section-card">
        <view class="section-head">
          <text class="section-title">墓碑与周边实景</text>
          <text class="section-count">共 {{ ancestor.media.images.length }} 张 · 点击放大</text>
        </view>
        <view class="photo-grid" :class="{ large: uiStore.careMode }">
          <image
            v-for="(img, idx) in ancestor.media.images"
            :key="`${img}-${idx}`"
            class="photo-item"
            :src="img"
            mode="aspectFill"
            @click="previewPhotos(idx)"
          />
        </view>
      </view>

      <!-- 生平与路线备注 -->
      <view class="xg-card section-card">
        <text class="section-title">生平与走法备注</text>
        <text class="life-text">
          {{ ancestor.lifeSummary || '家人暂未填写生平或路线备注，可点击下方编辑补充。' }}
        </text>
      </view>

      <!-- 祭扫留念 -->
      <view class="xg-card section-card">
        <view class="section-head">
          <text class="section-title">祭扫留念（{{ checkins.length }}）</text>
          <button class="checkin-toggle-btn" @click="showCheckinBox = !showCheckinBox">
            {{ showCheckinBox ? '收起' : '+ 记一次祭扫' }}
          </button>
        </view>

        <view v-if="showCheckinBox" class="checkin-composer">
          <view class="preset-row">
            <text
              v-for="preset in notePresets"
              :key="preset"
              class="preset-chip"
              @click="checkinNote = preset"
            >
              {{ preset }}
            </text>
          </view>
          <textarea
            v-model="checkinNote"
            class="xg-textarea checkin-input"
            :maxlength="120"
            placeholder="写一句思念寄语，或留空直接保存..."
          />
          <button
            class="xg-btn-primary"
            :loading="savingCheckin"
            @click="submitCheckin"
          >
            保存本次祭扫记录
          </button>
        </view>

        <view v-if="!checkins.length" class="empty-checkin">
          <text>暂无祭扫留念记录，每次上山祭拜都可在此留下一份纪念。</text>
        </view>

        <view v-else class="checkin-list">
          <view v-for="item in checkins" :key="item.id" class="checkin-item">
            <view class="checkin-dot" />
            <view class="checkin-body">
              <view class="checkin-meta">
                <text class="checkin-author">{{ item.userName || '家人' }}</text>
                <text class="checkin-date">{{ formatDate(item.createdAt) }}</text>
              </view>
              <text class="checkin-note">{{ item.note || '前来祭扫，寄托思念' }}</text>
              <text v-if="item.distanceMeter !== undefined" class="checkin-dist">
                现场距墓地约 {{ item.distanceMeter }} 米
              </text>
            </view>
          </view>
        </view>
      </view>

      <!-- 档案管理操作 -->
      <view class="footer-actions">
        <button class="xg-btn-outline" @click="editAncestor">编辑档案</button>
        <button class="xg-btn-danger" :loading="deleting" @click="confirmDelete">删除档案</button>
      </view>
    </template>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onHide, onLoad, onShow, onUnload } from '@dcloudio/uni-app'
import { useFamilyStore } from '@/store/family'
import { useUiStore } from '@/store/ui'
import { useUserStore } from '@/store/user'
import { getAccuracyLabel } from '@/utils/geo'
import type { Ancestor } from '@/types/ancestor'

const familyStore = useFamilyStore()
const userStore = useUserStore()
const uiStore = useUiStore()

const ancestorId = ref('')
const isPlaying = ref(false)
const showCheckinBox = ref(false)
const checkinNote = ref('')
const savingCheckin = ref(false)
const deleting = ref(false)
const audio = uni.createInnerAudioContext()

const notePresets = ['清明携家人前来祭扫', '冬至追思，愿家族平安顺遂', '重阳敬拜，铭记先辈恩德']

const ancestor = computed(() =>
  ancestorId.value ? familyStore.getAncestorById(ancestorId.value) : familyStore.currentAncestor,
)

const checkins = computed(() => ancestor.value?.checkins || [])

const accuracyText = computed(() => getAccuracyLabel(ancestor.value?.grave?.accuracy))

onLoad((options) => {
  if (options?.ancestor_id) {
    ancestorId.value = decodeURIComponent(String(options.ancestor_id))
    familyStore.setCurrentAncestor(ancestorId.value)
  } else if (familyStore.currentAncestorId) {
    ancestorId.value = familyStore.currentAncestorId
  }
})

onShow(async () => {
  if (!familyStore.currentAncestors.length && familyStore.currentFamilyId) {
    await familyStore.fetchAncestors().catch(() => null)
  }
})

const stopVoice = () => {
  if (isPlaying.value) {
    audio.stop()
    isPlaying.value = false
  }
}

onHide(() => {
  stopVoice()
})

onUnload(() => {
  stopVoice()
  audio.destroy()
})

audio.onEnded(() => {
  isPlaying.value = false
})

audio.onError(() => {
  isPlaying.value = false
  uni.showToast({
    title: '语音路引播放失败',
    icon: 'none',
  })
})

const getSurname = (name?: string) => {
  const clean = (name || '').trim()
  return clean ? clean.slice(0, 1) : '祖'
}

const formatYears = (item: Ancestor) => {
  if (!item.birthYear && !item.deathYear) {
    return '生卒年份未填'
  }
  return `${item.birthYear || '?'} — ${item.deathYear || '?'}`
}

const formatDate = (iso?: string) => {
  if (!iso) {
    return ''
  }
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) {
    return iso
  }
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}年${date.getMonth() + 1}月${date.getDate()}日 ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

const toggleVoice = () => {
  const src = ancestor.value?.media?.voice
  if (!src) {
    return
  }
  if (isPlaying.value) {
    audio.pause()
    isPlaying.value = false
    return
  }
  audio.src = src
  audio.play()
  isPlaying.value = true
}

const previewPhotos = (index: number) => {
  const urls = ancestor.value?.media?.images || []
  if (!urls.length) {
    return
  }
  uni.previewImage({
    current: urls[index] || urls[0],
    urls,
  })
}

const copyCoordinates = () => {
  const grave = ancestor.value?.grave
  if (!grave) {
    return
  }
  const text = `${grave.latitude.toFixed(6)}, ${grave.longitude.toFixed(6)}`
  uni.setClipboardData({
    data: text,
    success() {
      uni.showToast({
        title: '坐标已复制',
        icon: 'success',
      })
    },
  })
}

const startRadar = () => {
  if (!ancestor.value) {
    return
  }
  stopVoice()
  familyStore.setCurrentAncestor(ancestor.value.id)
  uni.navigateTo({
    url: `/pages/grave/radar?ancestor_id=${encodeURIComponent(ancestor.value.id)}`,
  })
}

const openMapNavigation = () => {
  const grave = ancestor.value?.grave
  if (!grave) {
    return
  }
  uni.openLocation({
    latitude: grave.latitude,
    longitude: grave.longitude,
    name: ancestor.value?.name || '先辈墓地',
    address: grave.address || '墓地坐标位置',
    scale: 18,
    fail() {
      uni.showToast({
        title: '打开地图失败，请检查位置权限',
        icon: 'none',
      })
    },
  } as UniApp.OpenLocationOptions)
}

const submitCheckin = async () => {
  if (!ancestor.value || savingCheckin.value) {
    return
  }
  savingCheckin.value = true
  try {
    const userName = userStore.userInfo.nickname || userStore.userInfo.username || '家人'
    await familyStore.addCheckin(
      {
        ancestorId: ancestor.value.id,
        familyId: ancestor.value.familyId || familyStore.currentFamilyId,
        note: checkinNote.value.trim() || '前来祭扫，寄托思念',
      },
      userName,
    )
    checkinNote.value = ''
    showCheckinBox.value = false
    uni.showToast({
      title: '已记录本次祭扫',
      icon: 'success',
    })
  } catch (error: any) {
    uni.showToast({
      title: error?.message || '保存失败',
      icon: 'none',
    })
  } finally {
    savingCheckin.value = false
  }
}

const editAncestor = () => {
  if (!ancestor.value) {
    return
  }
  stopVoice()
  familyStore.setEditingAncestor(ancestor.value.id)
  uni.switchTab({
    url: '/pages/grave/add',
  })
}

const confirmDelete = async () => {
  if (!ancestor.value || deleting.value) {
    return
  }
  if (familyStore.isOffline) {
    uni.showToast({
      title: '离线状态下无法删除档案',
      icon: 'none',
    })
    return
  }

  const confirmed = await new Promise<boolean>((resolve) => {
    uni.showModal({
      title: '确认删除档案',
      content: `删除「${ancestor.value?.name}」后，家族圈内将不再展示此记录，且无法恢复。确认删除吗？`,
      confirmColor: '#A93F2E',
      confirmText: '确认删除',
      success(res) {
        resolve(res.confirm)
      },
      fail() {
        resolve(false)
      },
    })
  })
  if (!confirmed) {
    return
  }

  deleting.value = true
  try {
    await familyStore.deleteGrave(ancestor.value.id, ancestor.value.familyId)
    uni.showToast({
      title: '档案已删除',
      icon: 'success',
    })
    setTimeout(() => {
      goHome()
    }, 350)
  } catch (error: any) {
    uni.showToast({
      title: error?.message || '删除失败（仅管理员或创建者可删）',
      icon: 'none',
    })
  } finally {
    deleting.value = false
  }
}

const goHome = () => {
  uni.switchTab({
    url: '/pages/index/index',
  })
}
</script>

<style lang="scss" scoped>
.detail-page {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.empty-card {
  padding: 28px 20px;
  text-align: center;
}

.empty-title,
.empty-desc {
  display: block;
}

.empty-title {
  color: var(--xg-ink);
  font-size: var(--xg-fs-lg);
  font-weight: 700;
}

.empty-desc {
  margin-top: 8px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-sm);
}

.back-cta {
  margin-top: 18px;
}

.hero-top {
  display: flex;
  align-items: center;
  gap: 14px;
}

.hero-seal {
  flex: 0 0 54px;
  width: 54px;
  height: 54px;
  font-size: 26px;
  border-radius: 12px;
}

.hero-info {
  flex: 1;
  min-width: 0;
}

.hero-name,
.hero-years {
  display: block;
}

.hero-name {
  color: var(--xg-ink);
  font-size: var(--xg-fs-xl);
  font-weight: 700;
  line-height: 1.25;
}

.hero-years {
  margin-top: 4px;
  color: var(--xg-gold);
  font-size: var(--xg-fs-sm);
  font-weight: 600;
}

.location-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 16px;
  padding: 14px;
  background: var(--xg-surface-muted);
  border-radius: var(--xg-radius-sm);
}

.location-main {
  flex: 1;
  min-width: 0;
}

.location-title,
.location-sub,
.coord-text {
  display: block;
}

.location-title {
  color: var(--xg-ink);
  font-size: var(--xg-fs-base);
  font-weight: 600;
  line-height: 1.4;
}

.location-sub {
  margin-top: 3px;
  color: var(--xg-primary);
  font-size: var(--xg-fs-xs);
  font-weight: 600;
}

.coord-text {
  margin-top: 3px;
  color: var(--xg-ink-3);
  font-size: 12px;
}

.copy-coord-btn {
  flex: 0 0 auto;
  height: 34px;
  margin: 0;
  padding: 0 12px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-xs);
  background: var(--xg-surface);
  border: 1px solid var(--xg-border-strong);
  border-radius: 8px;
}

.nav-actions {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  margin-top: 16px;
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.section-title {
  display: block;
  color: var(--xg-ink);
  font-size: var(--xg-fs-md);
  font-weight: 700;
}

.section-hint,
.section-count {
  display: block;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
}

.section-hint {
  margin-top: 4px;
}

.voice-player {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-top: 12px;
  padding: 14px;
  background: var(--xg-primary-soft);
  border-radius: var(--xg-radius-sm);
}

.voice-player.playing {
  background: #d8e7df;
}

.voice-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 42px;
  width: 42px;
  height: 42px;
  color: var(--xg-white);
  font-size: 16px;
  background: var(--xg-primary);
  border-radius: 50%;
}

.voice-meta {
  flex: 1;
  min-width: 0;
}

.voice-title,
.voice-sub {
  display: block;
}

.voice-title {
  color: var(--xg-ink);
  font-size: var(--xg-fs-base);
  font-weight: 600;
}

.voice-sub {
  margin-top: 2px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-xs);
}

.photo-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
  margin-top: 14px;
}

.photo-grid.large {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.photo-item {
  width: 100%;
  height: 104px;
  background: var(--xg-surface-muted);
  border-radius: var(--xg-radius-sm);
}

.photo-grid.large .photo-item {
  height: 140px;
}

.life-text {
  display: block;
  margin-top: 10px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-base);
  line-height: 1.8;
  white-space: pre-wrap;
}

/* 祭扫留念 */
.checkin-toggle-btn {
  flex: 0 0 auto;
  height: 36px;
  margin: 0;
  padding: 0 12px;
  color: var(--xg-primary);
  font-size: var(--xg-fs-xs);
  background: var(--xg-primary-soft);
  border-radius: 999px;
}

.checkin-composer {
  margin-top: 14px;
  padding-top: 14px;
  border-top: 1px solid var(--xg-border);
}

.preset-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 10px;
}

.preset-chip {
  padding: 6px 10px;
  color: var(--xg-primary);
  font-size: var(--xg-fs-xs);
  background: var(--xg-primary-soft);
  border-radius: 999px;
}

.checkin-input {
  min-height: 82px;
  margin-bottom: 12px;
}

.empty-checkin {
  margin-top: 12px;
  padding: 14px;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-sm);
  background: var(--xg-surface-muted);
  border-radius: var(--xg-radius-sm);
}

.checkin-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
  margin-top: 14px;
}

.checkin-item {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.checkin-dot {
  flex: 0 0 8px;
  width: 8px;
  height: 8px;
  margin-top: 7px;
  background: var(--xg-primary);
  border-radius: 50%;
}

.checkin-body {
  flex: 1;
  min-width: 0;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--xg-border);
}

.checkin-item:last-child .checkin-body {
  padding-bottom: 0;
  border-bottom: 0;
}

.checkin-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.checkin-author {
  color: var(--xg-ink);
  font-size: var(--xg-fs-sm);
  font-weight: 600;
}

.checkin-date {
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
}

.checkin-note {
  display: block;
  margin-top: 4px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-sm);
  line-height: 1.6;
}

.checkin-dist {
  display: block;
  margin-top: 3px;
  color: var(--xg-gold);
  font-size: var(--xg-fs-xs);
}

.footer-actions {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
  margin-top: 4px;
}
</style>
