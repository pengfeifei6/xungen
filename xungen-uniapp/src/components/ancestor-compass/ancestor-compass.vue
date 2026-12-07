<template>
  <view class="compass-card" :class="{ aligned: guidance.aligned, arrived: guidance.arrived, care: careMode }">
    <!-- 顶部大字指引区 -->
    <view class="guidance-head">
      <view class="distance-block">
        <text class="distance-value">{{ distanceText }}</text>
        <text class="distance-caption">距离先辈墓地</text>
      </view>
      <view class="direction-badge" :class="{ aligned: guidance.aligned, arrived: guidance.arrived }">
        {{ guidance.direction }}
      </view>
    </view>

    <text class="guidance-hint">{{ guidance.hint }}</text>

    <!-- 真正随手机旋转的中文罗盘盘面 -->
    <view class="dial-stage">
      <!-- 顶部固定指示标（代表手机正前方） -->
      <view class="front-marker" :class="{ active: guidance.aligned }" />

      <view class="dial-ring">
        <!-- 方位盘：按 -heading 旋转，使「北」始终指向真实北方 -->
        <view class="cardinal-layer" :style="{ transform: `rotate(${-dialHeading}deg)` }">
          <text class="cardinal north">北</text>
          <text class="cardinal east">东</text>
          <text class="cardinal south">南</text>
          <text class="cardinal west">西</text>
          <view class="inner-ring" />
        </view>

        <!-- 目标指针：相对手机正前方指向墓地位置 -->
        <view class="needle-layer" :style="{ transform: `rotate(${pointerRotation}deg)` }">
          <view class="needle-tip" :class="{ aligned: guidance.aligned }" />
          <view class="needle-tail" />
        </view>

        <view class="center-cap" :class="{ aligned: guidance.aligned }" />
      </view>
    </view>

    <!-- 底部清晰朝向信息 -->
    <view class="footer-strip">
      <text class="footer-item">手机朝向：{{ cardinalText }} {{ Math.round(normalizedHeading) }}°</text>
      <text v-if="accuracyText" class="footer-item">{{ accuracyText }}</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { formatDistance, getCompassCardinal, normalizeDegrees } from '@/utils/geo'
import type { DirectionGuidance } from '@/utils/geo'

const props = defineProps<{
  distance?: number
  pointerRotation: number
  dialHeading: number
  heading: number
  accuracy?: number
  guidance: DirectionGuidance
  careMode?: boolean
}>()

const distanceText = computed(() => formatDistance(props.distance))
const normalizedHeading = computed(() => normalizeDegrees(props.heading))
const cardinalText = computed(() => getCompassCardinal(props.heading))
const accuracyText = computed(() =>
  props.accuracy && Number.isFinite(props.accuracy) ? `误差约 ${Math.round(props.accuracy)} 米` : '',
)
</script>

<style lang="scss" scoped>
.compass-card {
  width: 100%;
  padding: 18px 18px 16px;
  color: #f9f6f0;
  background: rgba(20, 29, 25, 0.86);
  border: 1px solid rgba(235, 224, 200, 0.22);
  border-radius: 16px;
  backdrop-filter: blur(12px);
}

.compass-card.aligned {
  border-color: rgba(114, 198, 152, 0.55);
}

.guidance-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.distance-block {
  min-width: 0;
}

.distance-value,
.distance-caption,
.guidance-hint {
  display: block;
}

.distance-value {
  color: #fffdf8;
  font-size: 32px;
  font-weight: 700;
  line-height: 1.1;
  letter-spacing: 0.5px;
}

.compass-card.care .distance-value {
  font-size: 38px;
}

.distance-caption {
  margin-top: 4px;
  color: rgba(249, 246, 240, 0.72);
  font-size: 13px;
}

.compass-card.care .distance-caption {
  font-size: 15px;
}

.direction-badge {
  flex: 0 0 auto;
  padding: 8px 14px;
  color: #241d15;
  font-size: 16px;
  font-weight: 700;
  background: #e2c285;
  border-radius: 999px;
}

.compass-card.care .direction-badge {
  padding: 10px 18px;
  font-size: 19px;
}

.direction-badge.aligned,
.direction-badge.arrived {
  color: #0e241a;
  background: #7cd4a4;
}

.guidance-hint {
  margin-top: 10px;
  padding: 9px 12px;
  color: #f6efe2;
  font-size: 14px;
  line-height: 1.5;
  background: rgba(255, 253, 248, 0.08);
  border-radius: 10px;
}

.compass-card.care .guidance-hint {
  font-size: 17px;
}

.dial-stage {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  margin: 16px 0 12px;
}

.front-marker {
  width: 0;
  height: 0;
  margin-bottom: 6px;
  border-right: 8px solid transparent;
  border-bottom: 10px solid rgba(246, 239, 226, 0.75);
  border-left: 8px solid transparent;
}

.front-marker.active {
  border-bottom-color: #7cd4a4;
}

.dial-ring {
  position: relative;
  width: 196px;
  height: 196px;
  border: 1.5px solid rgba(235, 224, 200, 0.36);
  border-radius: 50%;
  background: radial-gradient(circle, rgba(45, 82, 68, 0.28) 0%, rgba(15, 22, 19, 0.55) 100%);
}

.cardinal-layer {
  position: absolute;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  transition: transform 0.16s linear;
}

.inner-ring {
  position: absolute;
  top: 32px;
  left: 32px;
  right: 32px;
  bottom: 32px;
  border: 1px dashed rgba(235, 224, 200, 0.24);
  border-radius: 50%;
}

.cardinal {
  position: absolute;
  color: rgba(246, 239, 226, 0.86);
  font-size: 14px;
  font-weight: 700;
  line-height: 1;
}

.compass-card.care .cardinal {
  font-size: 16px;
}

.cardinal.north {
  top: 10px;
  left: 50%;
  color: #e87a68;
  transform: translateX(-50%);
}

.cardinal.east {
  top: 50%;
  right: 10px;
  transform: translateY(-50%);
}

.cardinal.south {
  bottom: 10px;
  left: 50%;
  transform: translateX(-50%);
}

.cardinal.west {
  top: 50%;
  left: 10px;
  transform: translateY(-50%);
}

.needle-layer {
  position: absolute;
  top: 20px;
  left: 50%;
  width: 32px;
  height: 156px;
  margin-left: -16px;
  transform-origin: 50% 78px;
  transition: transform 0.18s ease-out;
}

.needle-tip {
  width: 0;
  height: 0;
  margin: 0 auto;
  border-right: 14px solid transparent;
  border-bottom: 58px solid #e2c285;
  border-left: 14px solid transparent;
}

.needle-tip.aligned {
  border-bottom-color: #7cd4a4;
}

.needle-tail {
  width: 6px;
  height: 76px;
  margin: -1px auto 0;
  background: linear-gradient(180deg, rgba(226, 194, 133, 0.72) 0%, rgba(226, 194, 133, 0.08) 100%);
  border-radius: 0 0 4px 4px;
}

.center-cap {
  position: absolute;
  top: 50%;
  left: 50%;
  width: 16px;
  height: 16px;
  background: #fffdf8;
  border: 3px solid #2d5244;
  border-radius: 50%;
  transform: translate(-50%, -50%);
}

.center-cap.aligned {
  border-color: #7cd4a4;
}

.footer-strip {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding-top: 10px;
  border-top: 1px solid rgba(235, 224, 200, 0.14);
}

.footer-item {
  color: rgba(249, 246, 240, 0.76);
  font-size: 13px;
}

.compass-card.care .footer-item {
  font-size: 15px;
}
</style>
