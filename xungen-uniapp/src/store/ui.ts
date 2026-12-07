import { defineStore } from 'pinia'
import { ref } from 'vue'
import { storage } from '@/utils/storage'

export const useUiStore = defineStore('ui', () => {
  const careMode = ref<boolean>(storage.getCareMode())

  const setCareMode = (enabled: boolean, showToast = false) => {
    careMode.value = enabled
    storage.setCareMode(enabled)
    if (showToast) {
      uni.showToast({
        title: enabled ? '已开启关怀大字模式' : '已切换回标准模式',
        icon: 'none',
      })
    }
  }

  const toggleCareMode = (showToast = true) => {
    setCareMode(!careMode.value, showToast)
  }

  return {
    careMode,
    setCareMode,
    toggleCareMode,
  }
})
