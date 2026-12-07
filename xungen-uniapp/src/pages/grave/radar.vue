<template>
  <view class="radar-page">
    <camera class="camera-layer" device-position="back" flash="off" @error="onCameraError" />
    <ar-compare-layer :src="overlayImage" :opacity="0.4" />

    <view class="control-layer">
      <view class="top-bar">
        <button class="back-button" @click="backHome">返回</button>
        <text class="mode-text">{{ familyStore.isOffline ? '离线雷达' : '在线校准' }}</text>
      </view>

      <view class="spacer" />

      <view v-if="targetAncestor?.grave" class="control-panel">
        <ancestor-compass
          :target-name="targetAncestor.name"
          :distance="distance"
          :rotation="rotation"
          :heading="heading"
          :is-offline="familyStore.isOffline"
        />

        <view class="voice-row">
          <button class="voice-button" :disabled="!voiceGuide" @click="toggleVoice">
            {{ isPlaying ? '暂停语音路引' : '播放语音路引' }}
          </button>
          <button class="voice-button ghost" @click="refreshLocation">刷新位置</button>
          <button class="voice-button map" @click="openMapNavigation">地图导航</button>
        </view>
      </view>

      <view v-else class="missing-panel">
        <text class="missing-title">未选择墓地目标</text>
        <text class="missing-desc">请先在数字祠堂选择一位先辈，或录入新的墓地坐标。</text>
        <button class="voice-button" @click="backHome">返回祠堂</button>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad, onUnload, onShow } from '@dcloudio/uni-app'
import { useFamilyStore } from '@/store/family'
import {
  calculateAzimuth,
  calculateDistance,
  calculateRelativeRotation,
  getCurrentLocation,
} from '@/utils/geo'
import type { GeoPoint } from '@/types/ancestor'

const familyStore = useFamilyStore()

const heading = ref(0)
const distance = ref<number>()
const targetAngle = ref(0)
const currentLocation = ref<GeoPoint>()
const isPlaying = ref(false)
const locationTimer = ref<number>()
const audio = uni.createInnerAudioContext()

const targetAncestor = computed(() => {
  if (familyStore.currentAncestor) {
    return familyStore.currentAncestor
  }
  const first = familyStore.currentAncestors.find((ancestor) => ancestor.grave)
  if (first) {
    familyStore.setCurrentAncestor(first.id)
  }
  return first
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

const overlayImage = computed(() => targetAncestor.value?.media?.images?.[0] || '')
const voiceGuide = computed(() => targetAncestor.value?.media?.voice || '')
const rotation = computed(() => calculateRelativeRotation(targetAngle.value, heading.value))

onLoad((options) => {
  if (options?.family_id) {
    familyStore.setCurrentFamily(String(options.family_id))
  }
  if (options?.ancestor_id) {
    familyStore.setCurrentAncestor(String(options.ancestor_id))
  }
})

onShow(async () => {
  familyStore.hydrateOfflinePacket(familyStore.currentFamilyId)
  await familyStore.fetchAncestors()
  startCompass()
  if (targetPoint.value) {
    await refreshLocation()
    startLocationLoop()
  } else {
    stopLocationLoop()
  }
})

onUnload(() => {
  stopCompass()
  stopLocationLoop()
  audio.stop()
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

const updateNavigation = () => {
  if (!currentLocation.value || !targetPoint.value) {
    return
  }
  distance.value = calculateDistance(currentLocation.value, targetPoint.value)
  targetAngle.value = calculateAzimuth(currentLocation.value, targetPoint.value)
}

const refreshLocation = async () => {
  try {
    currentLocation.value = await getCurrentLocation()
    updateNavigation()
  } catch {
    uni.showToast({
      title: '定位失败，请检查权限',
      icon: 'none',
    })
  }
}

const startLocationLoop = () => {
  stopLocationLoop()
  locationTimer.value = setInterval(refreshLocation, 3000) as unknown as number
}

const stopLocationLoop = () => {
  if (locationTimer.value) {
    clearInterval(locationTimer.value)
    locationTimer.value = undefined
  }
}

const startCompass = () => {
  uni.startCompass?.()
  uni.onCompassChange((result) => {
    heading.value = result.direction
  })
}

const stopCompass = () => {
  uni.stopCompass?.()
}

const toggleVoice = () => {
  if (!voiceGuide.value) {
    uni.showToast({
      title: '暂无语音路引',
      icon: 'none',
    })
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

const openMapNavigation = () => {
  const point = targetPoint.value
  if (!point) {
    uni.showToast({
      title: '暂无墓地坐标',
      icon: 'none',
    })
    return
  }

  uni.openLocation({
    latitude: point.latitude,
    longitude: point.longitude,
    name: targetAncestor.value?.name || '墓地位置',
    address: '墓地坐标位置',
    scale: 18,
    fail() {
      uni.showToast({
        title: '地图打开失败，请检查位置权限',
        icon: 'none',
      })
    },
  } as UniApp.OpenLocationOptions)
}

const onCameraError = () => {
  uni.showToast({
    title: '摄像头不可用，请检查授权',
    icon: 'none',
  })
}

const backHome = () => {
  uni.switchTab({
    url: '/pages/index/index',
  })
}
</script>

<style lang="scss" scoped>
.radar-page {
  position: relative;
  width: 100vw;
  height: 100vh;
  overflow: hidden;
  background: #111;
}

.camera-layer {
  position: absolute;
  top: 0;
  left: 0;
  z-index: 1;
  width: 100vw;
  height: 100vh;
}

.control-layer {
  position: absolute;
  top: 0;
  left: 0;
  z-index: 3;
  display: flex;
  flex-direction: column;
  width: 100vw;
  height: 100vh;
  padding: 42px 16px 26px;
  pointer-events: none;
  box-sizing: border-box;
}

.top-bar,
.control-panel,
.missing-panel {
  pointer-events: auto;
}

.control-panel {
  width: 100%;
}

.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.back-button {
  flex: 0 0 72px;
  width: 72px;
  height: 34px;
  margin: 0;
  color: #fff8ed;
  font-size: 13px;
  background: rgba(31, 35, 30, 0.72);
  border: 1px solid rgba(245, 224, 185, 0.22);
  border-radius: 8px;
}

.mode-text {
  display: block;
  max-width: 190px;
  padding: 7px 10px;
  overflow: hidden;
  color: #fff8ed;
  font-size: 12px;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
  background: rgba(31, 35, 30, 0.72);
  border-radius: 999px;
}

.spacer {
  flex: 1;
}

.voice-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  margin-top: 12px;
}

.voice-button {
  width: 100%;
  height: 42px;
  margin: 0;
  padding: 0 10px;
  color: #fff8ed;
  font-size: 13px;
  line-height: 1.3;
  background: #7a5635;
  border-radius: 8px;
}

.voice-button.ghost {
  color: #fff8ed;
  background: rgba(31, 35, 30, 0.72);
  border: 1px solid rgba(245, 224, 185, 0.22);
}

.voice-button.map {
  grid-column: 1 / -1;
  color: #3f2e1e;
  background: #e8c98f;
}

.missing-panel {
  padding: 18px;
  overflow: hidden;
  color: #fff8ed;
  background: rgba(31, 35, 30, 0.78);
  border: 1px solid rgba(245, 224, 185, 0.28);
  border-radius: 8px;
}

.missing-title,
.missing-desc {
  display: block;
}

.missing-title {
  font-size: 18px;
  font-weight: 800;
  line-height: 1.35;
}

.missing-desc {
  margin: 10px 0 16px;
  color: rgba(255, 248, 237, 0.76);
  font-size: 13px;
  line-height: 1.7;
}
</style>
