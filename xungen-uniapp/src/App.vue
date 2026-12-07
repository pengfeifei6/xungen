<script setup lang="ts">
import { onLaunch, onShow, onHide } from '@dcloudio/uni-app'
import { useFamilyStore } from '@/store/family'
import type { NetworkType } from '@/types/ancestor'

const familyStore = useFamilyStore()

const syncNetworkType = () => {
  uni.getNetworkType({
    success(result) {
      familyStore.setNetworkType((result.networkType || 'unknown') as NetworkType)
    },
  })
}

onLaunch(() => {
  console.log('App Launch')
  syncNetworkType()
  uni.onNetworkStatusChange((result) => {
    familyStore.setNetworkType((result.networkType || 'unknown') as NetworkType)
  })
})
onShow(() => {
  console.log('App Show')
  syncNetworkType()
})
onHide(() => {
  console.log('App Hide')
})
</script>

<style lang="scss">
/* stylelint-disable selector-type-no-unknown */
button::after {
  border: none;
}

swiper,
scroll-view {
  flex: 1;
  height: 100%;
  overflow: hidden;
}

image {
  width: 100%;
  height: 100%;
  vertical-align: middle;
}

// 单行省略
.ellipsis {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

// 两行省略
.ellipsis-2 {
  display: -webkit-box;
  overflow: hidden;
  text-overflow: ellipsis;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

// 三行省略
.ellipsis-3 {
  display: -webkit-box;
  overflow: hidden;
  text-overflow: ellipsis;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
}
</style>
