<template>
  <view class="radar-page" :class="{ 'ar-active': arMode, 'care-mode': uiStore.careMode }">
    <!-- 仅在实景比对模式下开启摄像头，省电且强光下罗盘更清晰 -->
    <camera
      v-if="arMode && !cameraFailed"
      class="camera-layer"
      device-position="back"
      flash="off"
      @error="onCameraError"
    />
    <ar-compare-layer v-if="arMode && overlayImage" :src="overlayImage" :opacity="arOpacity" />

    <view class="control-layer" :style="{ paddingTop: `${topInset}px` }">
      <!-- 顶部导航栏：自动避让状态栏与微信胶囊按钮 -->
      <view class="top-bar" :style="{ paddingRight: `${capsuleReserve}px` }">
        <button class="pill-btn" @click="goBack">← 返回</button>

        <picker
          v-if="navigableAncestors.length > 1"
          class="target-picker"
          mode="selector"
          :range="navigableNames"
          :value="currentTargetIndex"
          @change="changeTarget"
        >
          <view class="target-pill">
            <text class="target-pill-text">{{ targetAncestor?.name || '选择先辈' }} ▾</text>
          </view>
        </picker>
        <view v-else class="target-pill">
          <text class="target-pill-text">{{ targetAncestor?.name || '寻路向导' }}</text>
        </view>
      </view>

      <!-- 模式切换与状态行 -->
      <view class="mode-strip">
        <view class="mode-tabs">
          <view class="mode-tab" :class="{ active: !arMode }" @click="setArMode(false)">
            纯罗盘（省电）
          </view>
          <view class="mode-tab" :class="{ active: arMode }" @click="setArMode(true)">
            实景照比对
          </view>
        </view>
        <text class="net-badge" :class="{ offline: familyStore.isOffline }">
          {{ familyStore.isOffline ? '离线模式' : '在线校准' }}
        </text>
      </view>

      <!-- AR 透明度与参照照切换条 -->
      <view v-if="arMode && images.length" class="ar-toolbar">
        <text class="ar-label">参照照透明度</text>
        <slider
          class="ar-slider"
          :value="Math.round(arOpacity * 100)"
          :min="0"
          :max="80"
          activeColor="#7cd4a4"
          backgroundColor="rgba(255,255,255,0.24)"
          :block-size="18"
          @changing="onOpacityChange"
          @change="onOpacityChange"
        />
        <button v-if="images.length > 1" class="switch-photo-btn" @click="nextOverlayPhoto">
          图 {{ overlayIndex + 1 }}/{{ images.length }}
        </button>
      </view>

      <view v-else-if="arMode && !images.length" class="ar-empty-tip">
        <text>该档案暂未上传墓碑实景照，当前仅开启实景镜头</text>
      </view>

      <view class="spacer" />

      <!-- 底部罗盘与操作坞 -->
      <view v-if="targetAncestor?.grave" class="bottom-dock">
        <ancestor-compass
          :distance="distance"
          :pointer-rotation="pointerRotation"
          :dial-heading="dialHeading"
          :heading="heading"
          :accuracy="currentLocation?.accuracy"
          :guidance="guidance"
          :care-mode="uiStore.careMode"
        />

        <view class="action-grid">
          <button
            class="dock-btn"
            :class="{ playing: isPlaying }"
            :disabled="!voiceGuide"
            @click="toggleVoice"
          >
            {{ !voiceGuide ? '无语音路引' : isPlaying ? '暂停路引' : '语音路引' }}
          </button>
          <button class="dock-btn" :disabled="!images.length" @click="previewPhotos">
            {{ images.length ? `看实景照(${images.length})` : '暂无照片' }}
          </button>
          <button class="dock-btn accent" @click="openMapNavigation">地图导航</button>
        </view>

        <view class="sub-action-row">
          <button class="sub-btn" @click="refreshLocation(true)">刷新定位</button>
          <button class="sub-btn checkin" :loading="checkingIn" @click="checkinHere">
            已找到 · 祭扫留念
          </button>
        </view>
      </view>

      <view v-else class="missing-panel">
        <text class="missing-title">暂未选择目标墓地</text>
        <text class="missing-desc">请返回首页选择一位已录入位置的先辈，再开始寻路。</text>
        <button class="dock-btn accent full" @click="goBack">返回寻根首页</button>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onHide, onLoad, onShow, onUnload } from '@dcloudio/uni-app'
import { useFamilyStore } from '@/store/family'
import { useUiStore } from '@/store/ui'
import { useUserStore } from '@/store/user'
import {
  calculateAzimuth,
  calculateDistance,
  calculateRelativeRotation,
  getCurrentLocation,
  getDirectionGuidance,
  unwrapAngle,
} from '@/utils/geo'
import type { GeoPoint } from '@/types/ancestor'

const familyStore = useFamilyStore()
const userStore = useUserStore()
const uiStore = useUiStore()

const topInset = ref(44)
const capsuleReserve = ref(98)

const arMode = ref(false)
const arOpacity = ref(0.35)
const overlayIndex = ref(0)
const cameraFailed = ref(false)

const heading = ref(0)
const dialHeading = ref(0)
const pointerRotation = ref(0)
const distance = ref<number>()
const targetAngle = ref(0)
const currentLocation = ref<GeoPoint>()
const isPlaying = ref(false)
const checkingIn = ref(false)
const locationTimer = ref<number>()
const lastAligned = ref(false)
const arrivedVibrated = ref(false)
const compassStarted = ref(false)

const audio = uni.createInnerAudioContext()

const initSafeInsets = () => {
  try {
    const sys = uni.getSystemInfoSync()
    const statusBarHeight = sys.statusBarHeight || 24
    const menuRect = uni.getMenuButtonBoundingClientRect?.()
    if (menuRect && menuRect.top) {
      topInset.value = menuRect.top
      capsuleReserve.value = Math.max(96, (sys.windowWidth || 375) - menuRect.left + 10)
    } else {
      topInset.value = statusBarHeight + 10
    }
  } catch {
    topInset.value = 44
  }
}

const navigableAncestors = computed(() =>
  familyStore.currentAncestors.filter((item) => Boolean(item.grave)),
)

const navigableNames = computed(() => navigableAncestors.value.map((item) => item.name))

const targetAncestor = computed(() => {
  if (familyStore.currentAncestor?.grave) {
    return familyStore.currentAncestor
  }
  const first = navigableAncestors.value[0]
  if (first) {
    familyStore.setCurrentAncestor(first.id)
  }
  return first
})

const currentTargetIndex = computed(() => {
  const index = navigableAncestors.value.findIndex((item) => item.id === targetAncestor.value?.id)
  return index >= 0 ? index : 0
})

const targetPoint = computed<GeoPoint | undefined>(() => {
  const grave = targetAncestor.value?.grave
  if (!grave) {
    return undefined
  }
  return {
    latitude: grave.latitude,
    longitude: grave.longitude,
    altitude: grave.altitude,
  }
})

const images = computed(() => targetAncestor.value?.media?.images || [])
const overlayImage = computed(() => images.value[overlayIndex.value] || images.value[0] || '')
const voiceGuide = computed(() => targetAncestor.value?.media?.voice || '')

const relativeRotation = computed(() => calculateRelativeRotation(targetAngle.value, heading.value))
const guidance = computed(() => getDirectionGuidance(relativeRotation.value, distance.value))

const syncSmoothAngles = () => {
  dialHeading.value = unwrapAngle(dialHeading.value, heading.value)
  pointerRotation.value = unwrapAngle(pointerRotation.value, relativeRotation.value)

  // 对准或到达时轻震提醒，方便长辈不紧盯屏幕也能感知
  if (guidance.value.arrived && !arrivedVibrated.value) {
    arrivedVibrated.value = true
    uni.vibrateShort?.({ type: 'medium' } as any)
  } else if (guidance.value.aligned && !lastAligned.value) {
    uni.vibrateShort?.({ type: 'light' } as any)
  }
  lastAligned.value = guidance.value.aligned
}

const compassHandler = (result: { direction: number }) => {
  heading.value = result.direction
  syncSmoothAngles()
}

const startCompass = () => {
  if (compassStarted.value) {
    return
  }
  compassStarted.value = true
  uni.startCompass?.()
  uni.onCompassChange(compassHandler)
}

const stopCompass = () => {
  if (!compassStarted.value) {
    return
  }
  compassStarted.value = false
  uni.offCompassChange?.(compassHandler as any)
  uni.stopCompass?.()
}

const stopLocationLoop = () => {
  if (locationTimer.value) {
    clearInterval(locationTimer.value)
    locationTimer.value = undefined
  }
}

const startLocationLoop = () => {
  stopLocationLoop()
  locationTimer.value = setInterval(() => {
    refreshLocation(false)
  }, 3000) as unknown as number
}

const updateNavigation = () => {
  if (!currentLocation.value || !targetPoint.value) {
    return
  }
  distance.value = calculateDistance(currentLocation.value, targetPoint.value)
  targetAngle.value = calculateAzimuth(currentLocation.value, targetPoint.value)
  syncSmoothAngles()
}

const refreshLocation = async (manual = false) => {
  try {
    currentLocation.value = await getCurrentLocation()
    updateNavigation()
    if (manual) {
      uni.showToast({
        title: '位置已刷新',
        icon: 'none',
      })
    }
  } catch {
    if (manual) {
      uni.showToast({
        title: '定位失败，请检查手机位置权限',
        icon: 'none',
      })
    }
  }
}

const stopAudio = () => {
  if (isPlaying.value) {
    audio.stop()
    isPlaying.value = false
  }
}

onLoad((options) => {
  initSafeInsets()
  if (options?.family_id) {
    familyStore.setCurrentFamily(decodeURIComponent(String(options.family_id)))
  }
  if (options?.ancestor_id) {
    familyStore.setCurrentAncestor(decodeURIComponent(String(options.ancestor_id)))
  }
})

onShow(async () => {
  familyStore.hydrateOfflinePacket(familyStore.currentFamilyId)
  if (!familyStore.currentAncestors.length) {
    await familyStore.fetchAncestors().catch(() => null)
  }
  if (targetPoint.value) {
    startCompass()
    await refreshLocation(false)
    startLocationLoop()
  } else {
    stopCompass()
    stopLocationLoop()
  }
})

onHide(() => {
  stopCompass()
  stopLocationLoop()
  stopAudio()
})

onUnload(() => {
  stopCompass()
  stopLocationLoop()
  stopAudio()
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

const setArMode = (enabled: boolean) => {
  arMode.value = enabled
  if (enabled) {
    cameraFailed.value = false
  }
}

const onOpacityChange = (event: any) => {
  arOpacity.value = Number(event.detail.value || 0) / 100
}

const nextOverlayPhoto = () => {
  if (!images.value.length) {
    return
  }
  overlayIndex.value = (overlayIndex.value + 1) % images.value.length
}

const changeTarget = (event: any) => {
  const chosen = navigableAncestors.value[Number(event.detail.value)]
  if (!chosen) {
    return
  }
  stopAudio()
  overlayIndex.value = 0
  arrivedVibrated.value = false
  familyStore.setCurrentAncestor(chosen.id)
  updateNavigation()
}

const toggleVoice = () => {
  if (!voiceGuide.value) {
    return
  }
  if (isPlaying.value) {
    audio.pause()
    isPlaying.value = false
    return
  }
  audio.src = voiceGuide.value
  audio.play()
  isPlaying.value = true
}

const previewPhotos = () => {
  if (!images.value.length) {
    return
  }
  uni.previewImage({
    current: images.value[overlayIndex.value] || images.value[0],
    urls: images.value,
  })
}

const openMapNavigation = () => {
  const point = targetPoint.value
  if (!point) {
    return
  }
  uni.openLocation({
    latitude: point.latitude,
    longitude: point.longitude,
    name: targetAncestor.value?.name || '先辈墓地',
    address: targetAncestor.value?.grave?.address || '墓地坐标位置',
    scale: 18,
    fail() {
      uni.showToast({
        title: '地图打开失败，请检查位置权限',
        icon: 'none',
      })
    },
  } as UniApp.OpenLocationOptions)
}

const checkinHere = async () => {
  if (!targetAncestor.value || checkingIn.value) {
    return
  }
  checkingIn.value = true
  try {
    const userName = userStore.userInfo.nickname || userStore.userInfo.username || '家人'
    await familyStore.addCheckin(
      {
        ancestorId: targetAncestor.value.id,
        familyId: targetAncestor.value.familyId || familyStore.currentFamilyId,
        distanceMeter: distance.value,
        note: '寻路到达现场，前来祭扫',
      },
      userName,
    )
    uni.showToast({
      title: '已记下本次祭扫',
      icon: 'success',
    })
  } catch (error: any) {
    uni.showToast({
      title: error?.message || '记录失败',
      icon: 'none',
    })
  } finally {
    checkingIn.value = false
  }
}

const onCameraError = () => {
  cameraFailed.value = true
  arMode.value = false
  uni.showToast({
    title: '未获取到摄像头权限，已切回罗盘模式',
    icon: 'none',
  })
}

const goBack = () => {
  const pages = getCurrentPages()
  if (pages.length > 1) {
    uni.navigateBack()
  } else {
    uni.switchTab({
      url: '/pages/index/index',
    })
  }
}
</script>

<style lang="scss" scoped>
.radar-page {
  position: relative;
  width: 100vw;
  height: 100vh;
  overflow: hidden;
  background: linear-gradient(180deg, #16221d 0%, #0f1714 100%);
}

.camera-layer {
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 1;
  width: 100vw;
  height: 100vh;
}

.control-layer {
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 3;
  display: flex;
  flex-direction: column;
  width: 100vw;
  height: 100vh;
  padding: 44px 16px calc(22px + env(safe-area-inset-bottom));
  pointer-events: none;
}

.top-bar,
.mode-strip,
.ar-toolbar,
.ar-empty-tip,
.bottom-dock,
.missing-panel {
  pointer-events: auto;
}

.top-bar {
  display: flex;
  align-items: center;
  gap: 10px;
}

.pill-btn {
  flex: 0 0 auto;
  height: 36px;
  margin: 0;
  padding: 0 12px;
  color: #fffdf8;
  font-size: 14px;
  background: rgba(20, 29, 25, 0.78);
  border: 1px solid rgba(235, 224, 200, 0.22);
  border-radius: 999px;
}

.target-picker {
  flex: 1;
  min-width: 0;
}

.target-pill {
  display: inline-flex;
  align-items: center;
  max-width: 100%;
  height: 36px;
  padding: 0 14px;
  background: rgba(20, 29, 25, 0.78);
  border: 1px solid rgba(235, 224, 200, 0.22);
  border-radius: 999px;
}

.target-pill-text {
  overflow: hidden;
  color: #fffdf8;
  font-size: 14px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.mode-strip {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-top: 12px;
}

.mode-tabs {
  display: inline-flex;
  padding: 3px;
  background: rgba(20, 29, 25, 0.8);
  border: 1px solid rgba(235, 224, 200, 0.2);
  border-radius: 999px;
}

.mode-tab {
  padding: 6px 12px;
  color: rgba(255, 253, 248, 0.76);
  font-size: 13px;
  font-weight: 600;
  border-radius: 999px;
}

.mode-tab.active {
  color: #10241b;
  background: #e2c285;
}

.net-badge {
  flex: 0 0 auto;
  padding: 5px 10px;
  color: #d8f1e2;
  font-size: 12px;
  font-weight: 600;
  background: rgba(45, 82, 68, 0.85);
  border-radius: 999px;
}

.net-badge.offline {
  color: #fff4ef;
  background: rgba(169, 63, 46, 0.88);
}

.ar-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 10px;
  padding: 6px 12px;
  background: rgba(20, 29, 25, 0.78);
  border: 1px solid rgba(235, 224, 200, 0.18);
  border-radius: 12px;
}

.ar-label {
  flex: 0 0 auto;
  color: rgba(255, 253, 248, 0.85);
  font-size: 12px;
}

.ar-slider {
  flex: 1;
  margin: 0 4px;
}

.switch-photo-btn {
  flex: 0 0 auto;
  height: 30px;
  margin: 0;
  padding: 0 10px;
  color: #fffdf8;
  font-size: 12px;
  background: rgba(255, 253, 248, 0.14);
  border-radius: 8px;
}

.ar-empty-tip {
  margin-top: 10px;
  padding: 8px 12px;
  color: rgba(255, 253, 248, 0.82);
  font-size: 12px;
  background: rgba(20, 29, 25, 0.74);
  border-radius: 10px;
}

.spacer {
  flex: 1;
}

.bottom-dock {
  width: 100%;
}

.action-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  margin-top: 12px;
}

.dock-btn {
  width: 100%;
  height: 44px;
  margin: 0;
  padding: 0 8px;
  color: #fffdf8;
  font-size: 13px;
  background: rgba(20, 29, 25, 0.85);
  border: 1px solid rgba(235, 224, 200, 0.24);
  border-radius: 10px;
}

.care-mode .dock-btn {
  height: 50px;
  font-size: 15px;
}

.dock-btn.playing {
  color: #0e241a;
  background: #7cd4a4;
  border-color: #7cd4a4;
}

.dock-btn.accent {
  color: #201a12;
  background: #e2c285;
  border-color: #e2c285;
}

.dock-btn.full {
  width: 100%;
}

.sub-action-row {
  display: grid;
  grid-template-columns: 1fr 1.6fr;
  gap: 8px;
  margin-top: 8px;
}

.sub-btn {
  width: 100%;
  height: 42px;
  margin: 0;
  color: rgba(255, 253, 248, 0.9);
  font-size: 13px;
  background: rgba(255, 253, 248, 0.1);
  border: 1px solid rgba(235, 224, 200, 0.16);
  border-radius: 10px;
}

.care-mode .sub-btn {
  height: 48px;
  font-size: 15px;
}

.sub-btn.checkin {
  color: #fffdf8;
  background: #2d5244;
  border-color: rgba(124, 212, 164, 0.35);
}

.missing-panel {
  padding: 22px 18px;
  color: #fffdf8;
  background: rgba(20, 29, 25, 0.88);
  border: 1px solid rgba(235, 224, 200, 0.24);
  border-radius: 16px;
}

.missing-title,
.missing-desc {
  display: block;
}

.missing-title {
  font-size: 19px;
  font-weight: 700;
}

.missing-desc {
  margin: 10px 0 18px;
  color: rgba(255, 253, 248, 0.76);
  font-size: 14px;
  line-height: 1.65;
}
</style>
