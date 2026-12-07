<template>
  <view class="compass-card">
    <view class="compass-header">
      <text class="target-name">{{ targetName || '祖先墓地' }}</text>
      <text class="network-pill" :class="{ offline: isOffline }">
        {{ isOffline ? '离线寻路' : '在线校准' }}
      </text>
    </view>

    <view class="dial">
      <view class="tick north">N</view>
      <view class="tick east">E</view>
      <view class="tick south">S</view>
      <view class="tick west">W</view>
      <view class="arrow" :style="{ transform: `rotate(${rotation}deg)` }">
        <view class="arrow-head" />
        <view class="arrow-body" />
      </view>
      <view class="dial-center" />
    </view>

    <view class="metrics">
      <view class="metric">
        <text class="metric-value">{{ distanceText }}</text>
        <text class="metric-label">剩余距离</text>
      </view>
      <view class="metric">
        <text class="metric-value">{{ Math.round(heading) }}°</text>
        <text class="metric-label">当前朝向</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  targetName?: string
  distance?: number
  rotation: number
  heading: number
  isOffline?: boolean
}>()

const distanceText = computed(() => {
  if (props.distance === undefined || Number.isNaN(props.distance)) {
    return '-- 米'
  }
  if (props.distance >= 1000) {
    return `${(props.distance / 1000).toFixed(2)} 公里`
  }
  return `${props.distance} 米`
})
</script>

<style lang="scss" scoped>
.compass-card {
  width: 100%;
  padding: 18px;
  overflow: hidden;
  color: #fff8ed;
  background: rgba(31, 35, 30, 0.78);
  border: 1px solid rgba(245, 224, 185, 0.28);
  border-radius: 8px;
  box-sizing: border-box;
  backdrop-filter: blur(10px);
}

.compass-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-width: 0;
}

.target-name {
  min-width: 0;
  overflow: hidden;
  color: #fff4df;
  font-size: 17px;
  font-weight: 700;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.network-pill {
  flex: 0 0 auto;
  max-width: 104px;
  padding: 4px 9px;
  overflow: hidden;
  color: #3f2e1e;
  font-size: 11px;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
  background: #e8c98f;
  border-radius: 999px;
}

.network-pill.offline {
  color: #fff4df;
  background: #a34e2c;
}

.dial {
  position: relative;
  width: 210px;
  height: 210px;
  margin: 20px auto 12px;
  border: 1px solid rgba(245, 224, 185, 0.5);
  border-radius: 50%;
  box-shadow: inset 0 0 36px rgba(0, 0, 0, 0.35);
}

.tick {
  position: absolute;
  color: #ead9b8;
  font-size: 12px;
  font-weight: 700;
}

.north {
  top: 10px;
  left: 50%;
  transform: translateX(-50%);
}

.east {
  top: 50%;
  right: 12px;
  transform: translateY(-50%);
}

.south {
  bottom: 10px;
  left: 50%;
  transform: translateX(-50%);
}

.west {
  top: 50%;
  left: 12px;
  transform: translateY(-50%);
}

.arrow {
  position: absolute;
  top: 22px;
  left: 50%;
  width: 32px;
  height: 166px;
  margin-left: -16px;
  transform-origin: 50% 83px;
  transition: transform 0.18s ease-out;
}

.arrow-head {
  width: 0;
  height: 0;
  margin: 0 auto;
  border-right: 16px solid transparent;
  border-bottom: 50px solid #e8b75f;
  border-left: 16px solid transparent;
}

.arrow-body {
  width: 8px;
  height: 92px;
  margin: -1px auto 0;
  background: linear-gradient(180deg, #e8b75f 0%, rgba(232, 183, 95, 0.16) 100%);
}

.dial-center {
  position: absolute;
  top: 50%;
  left: 50%;
  width: 18px;
  height: 18px;
  background: #fff4df;
  border-radius: 50%;
  transform: translate(-50%, -50%);
}

.metrics {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.metric {
  flex: 1;
  min-width: 0;
  padding: 10px;
  background: rgba(255, 248, 237, 0.1);
  border-radius: 8px;
}

.metric-value,
.metric-label {
  display: block;
}

.metric-value {
  overflow: hidden;
  font-size: 18px;
  font-weight: 700;
  line-height: 1.3;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.metric-label {
  margin-top: 4px;
  color: rgba(255, 248, 237, 0.72);
  font-size: 11px;
  line-height: 1.35;
}
</style>
