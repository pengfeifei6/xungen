<template>
  <image
    v-if="src && opacity > 0"
    class="ar-compare-layer"
    :src="src"
    mode="aspectFill"
    :style="{ opacity }"
  />
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    src?: string
    opacity?: number
  }>(),
  {
    opacity: 0.35,
  },
)
</script>

<style lang="scss" scoped>
.ar-compare-layer {
  position: absolute;
  top: 0;
  left: 0;
  z-index: 2;
  width: 100vw;
  height: 100vh;
  pointer-events: none;
  transition: opacity 0.15s ease;
}
</style>
