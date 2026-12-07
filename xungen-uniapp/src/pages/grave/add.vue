<template>
  <view class="page">
    <view class="header">
      <text class="eyebrow">高精度墓地录入</text>
      <text class="title">锁定祖先墓地的真实坐标</text>
      <text class="desc">建议站在墓碑正前方，等待定位稳定后再锁点，并拍摄可用于 AR 比对的正身照。</text>
    </view>

    <view v-if="!familyStore.currentFamilyId" class="panel warning-panel">
      <text class="panel-title">还没有选择家族圈</text>
      <text class="hint">墓地档案必须归属到一个家族圈。请先创建或选择家族圈，再回来录入。</text>
      <button class="primary-button" @click="goFamily">去管理家族圈</button>
    </view>

    <view class="panel">
      <text class="panel-title">先辈档案</text>
      <input v-model="form.ancestorName" class="input" placeholder="先辈姓名" />
      <view class="years-row">
        <input v-model="form.birthYear" class="input year-input" placeholder="生年" />
        <input v-model="form.deathYear" class="input year-input" placeholder="卒年" />
      </view>
      <textarea
        v-model="form.lifeSummary"
        class="textarea"
        :maxlength="300"
        placeholder="生平摘要、祖籍、族谱信息或祭扫备注"
      />
    </view>

    <view class="panel">
      <view class="panel-head">
        <text class="panel-title">空间坐标</text>
        <text class="sample-count">{{ sampleText }}</text>
      </view>

      <view v-if="lockedLocation" class="location-card">
        <text>纬度 {{ lockedLocation.latitude.toFixed(7) }}</text>
        <text>经度 {{ lockedLocation.longitude.toFixed(7) }}</text>
        <text v-if="lockedLocation.accuracy">平均精度 {{ lockedLocation.accuracy }} 米</text>
        <text>来源 {{ locationSourceText }}</text>
      </view>

      <button class="primary-button" :loading="locking" @click="lockLocation">
        {{ lockedLocation ? '重新采样当前坐标' : '高精度采样当前坐标' }}
      </button>
      <view class="location-actions">
        <button class="secondary-button" @click="chooseMapLocation">地图选点校准</button>
        <button class="secondary-button" @click="applyManualLocation">使用手动坐标</button>
      </view>
      <view class="manual-grid">
        <input v-model="manualLocation.latitude" class="input" type="digit" placeholder="纬度" />
        <input v-model="manualLocation.longitude" class="input" type="digit" placeholder="经度" />
      </view>
      <view class="manual-grid">
        <input v-model="manualLocation.altitude" class="input" type="digit" placeholder="海拔，可选" />
        <input v-model="manualLocation.accuracy" class="input" type="digit" placeholder="精度米，可选" />
      </view>
      <text class="hint">微信地图和手机定位使用 GCJ-02 坐标；山林环境建议先采样，再用地图选点或手动输入修正。</text>
    </view>

    <view class="panel">
      <view class="panel-head">
        <text class="panel-title">语音路引</text>
        <text class="sample-count">{{ voicePath ? '已录制' : '未录制' }}</text>
      </view>
      <view class="record-row">
        <button class="secondary-button" :disabled="recording" @click="startRecord">开始录音</button>
        <button class="secondary-button" :disabled="!recording" @click="stopRecord">停止录音</button>
      </view>
      <view v-if="voicePath" class="voice-card">
        <text>已录制 {{ voiceDurationText }}</text>
        <view class="record-row">
          <button class="secondary-button" @click="toggleVoice">{{ playingVoice ? '暂停回听' : '回听录音' }}</button>
          <button class="secondary-button" @click="deleteVoice">删除重录</button>
        </view>
      </view>
      <text class="hint">可口述从村道、山路、树木或石碑参照物到墓地的路线。</text>
    </view>

    <view class="panel">
      <view class="panel-head">
        <text class="panel-title">墓碑与环境照片</text>
        <text class="sample-count">{{ imagePaths.length }}/6</text>
      </view>
      <view class="image-grid">
        <view v-for="image in imagePaths" :key="image" class="image-tile">
          <image class="preview-image" :src="image" mode="aspectFill" />
          <button class="remove-image" @click="removeImage(image)">删除</button>
        </view>
        <button v-if="imagePaths.length < 6" class="add-image-button" @click="chooseImages">拍摄/选择</button>
      </view>
      <text class="hint">照片建议上传，但不是保存档案的必填项；网络不稳定时可先保存坐标和文字。</text>
    </view>

    <text v-if="saveProgress" class="save-progress">{{ saveProgress }}</text>
    <button class="submit-button" :loading="submitting" @click="submit">保存墓地档案</button>
  </view>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { onLoad, onShow, onUnload } from '@dcloudio/uni-app'
import { useFamilyStore } from '@/store/family'
import { useUserStore } from '@/store/user'
import { collectStableLocation, ensureLocationPermission, getCurrentLocation } from '@/utils/geo'
import { uploadWithPresignedUrl } from '@/utils/request'
import type { CreateGravePayload, GeoPoint } from '@/types/ancestor'

const familyStore = useFamilyStore()
const userStore = useUserStore()
const recorder = uni.getRecorderManager()
const voiceAudio = uni.createInnerAudioContext()
const DRAFT_KEY = 'GRAVE_ADD_DRAFT_V1'

type GraveAddDraft = {
  clientRequestId?: string
  form?: {
    ancestorName?: string
    birthYear?: string
    deathYear?: string
    lifeSummary?: string
  }
  manualLocation?: {
    latitude?: string
    longitude?: string
    altitude?: string
    accuracy?: string
  }
  lockedLocation?: GeoPoint
  locationSource?: '采样' | '地图' | '手动'
  updatedAt?: string
}

const form = reactive({
  ancestorName: '',
  birthYear: '',
  deathYear: '',
  lifeSummary: '',
})
const manualLocation = reactive({
  latitude: '',
  longitude: '',
  altitude: '',
  accuracy: '',
})

const locking = ref(false)
const submitting = ref(false)
const recording = ref(false)
const playingVoice = ref(false)
const samples = ref<GeoPoint[]>([])
const lockedLocation = ref<GeoPoint>()
const locationSource = ref<'采样' | '地图' | '手动'>('采样')
const imagePaths = ref<string[]>([])
const voicePath = ref('')
const voiceDuration = ref(0)
const recordStartedAt = ref(0)
const saveProgress = ref('')
const draftReady = ref(false)
const clientRequestId = ref('')

const sampleText = computed(() => {
  if (locking.value) {
    return `采样 ${samples.value.length}/8`
  }
  return lockedLocation.value ? '已锁定' : '未锁定'
})
const locationSourceText = computed(() => locationSource.value)
const voiceDurationText = computed(() => {
  if (!voiceDuration.value) {
    return ''
  }
  return `${voiceDuration.value} 秒`
})

const newClientRequestId = () => `grave_${Date.now()}_${Math.random().toString(36).slice(2, 10)}`

const loadDraft = () => {
  const draft = uni.getStorageSync(DRAFT_KEY) as GraveAddDraft | ''
  if (!draft || typeof draft !== 'object') {
    clientRequestId.value = newClientRequestId()
    draftReady.value = true
    return
  }

  clientRequestId.value = draft.clientRequestId || newClientRequestId()
  Object.assign(form, {
    ancestorName: draft.form?.ancestorName || '',
    birthYear: draft.form?.birthYear || '',
    deathYear: draft.form?.deathYear || '',
    lifeSummary: draft.form?.lifeSummary || '',
  })
  Object.assign(manualLocation, {
    latitude: draft.manualLocation?.latitude || '',
    longitude: draft.manualLocation?.longitude || '',
    altitude: draft.manualLocation?.altitude || '',
    accuracy: draft.manualLocation?.accuracy || '',
  })
  if (draft.lockedLocation) {
    lockedLocation.value = draft.lockedLocation
  }
  if (draft.locationSource) {
    locationSource.value = draft.locationSource
  }

  draftReady.value = true
  uni.showToast({
    title: '已恢复未提交草稿',
    icon: 'none',
  })
}

const saveDraft = () => {
  if (!draftReady.value || submitting.value) {
    return
  }
  const hasDraft =
    !!form.ancestorName.trim() ||
    !!form.birthYear.trim() ||
    !!form.deathYear.trim() ||
    !!form.lifeSummary.trim() ||
    !!manualLocation.latitude ||
    !!manualLocation.longitude ||
    !!lockedLocation.value

  if (!hasDraft) {
    uni.removeStorageSync(DRAFT_KEY)
    return
  }

  uni.setStorageSync(DRAFT_KEY, {
    clientRequestId: clientRequestId.value,
    form: { ...form },
    manualLocation: { ...manualLocation },
    lockedLocation: lockedLocation.value,
    locationSource: locationSource.value,
    updatedAt: new Date().toISOString(),
  } as GraveAddDraft)
}

const clearDraft = () => {
  uni.removeStorageSync(DRAFT_KEY)
}

const resetAfterSubmit = () => {
  Object.assign(form, {
    ancestorName: '',
    birthYear: '',
    deathYear: '',
    lifeSummary: '',
  })
  Object.assign(manualLocation, {
    latitude: '',
    longitude: '',
    altitude: '',
    accuracy: '',
  })
  lockedLocation.value = undefined
  imagePaths.value = []
  deleteVoice()
  clientRequestId.value = newClientRequestId()
  clearDraft()
}

onLoad((options) => {
  if (options?.family_id) {
    familyStore.setCurrentFamily(String(options.family_id))
  }
  loadDraft()
})

watch(
  () => [
    form.ancestorName,
    form.birthYear,
    form.deathYear,
    form.lifeSummary,
    manualLocation.latitude,
    manualLocation.longitude,
    manualLocation.altitude,
    manualLocation.accuracy,
    lockedLocation.value,
    locationSource.value,
  ],
  saveDraft,
  { deep: true },
)

onShow(async () => {
  await familyStore.fetchFamilies().catch(() => null)
})

recorder.onStop((result) => {
  recording.value = false
  voicePath.value = result.tempFilePath
  voiceDuration.value = Math.max(1, Math.round((Date.now() - recordStartedAt.value) / 1000))
})

recorder.onError(() => {
  recording.value = false
  uni.showToast({
    title: '录音失败，请检查权限',
    icon: 'none',
  })
})

onUnload(() => {
  if (recording.value) {
    recorder.stop()
  }
  voiceAudio.stop()
  voiceAudio.destroy()
})

voiceAudio.onEnded(() => {
  playingVoice.value = false
})

voiceAudio.onError(() => {
  playingVoice.value = false
  uni.showToast({
    title: '录音播放失败',
    icon: 'none',
  })
})

const fillManualLocation = (point: GeoPoint) => {
  manualLocation.latitude = String(point.latitude)
  manualLocation.longitude = String(point.longitude)
  manualLocation.altitude = point.altitude === undefined ? '' : String(point.altitude)
  manualLocation.accuracy = point.accuracy === undefined ? '' : String(point.accuracy)
}

const setLockedLocation = (point: GeoPoint, source: typeof locationSource.value) => {
  lockedLocation.value = point
  locationSource.value = source
  fillManualLocation(point)
}

const lockLocation = async () => {
  if (locking.value) {
    return
  }

  locking.value = true
  samples.value = []
  try {
    const point = await collectStableLocation(8, 900, (point) => {
      samples.value.push(point)
    })
    setLockedLocation(point, '采样')
    uni.showToast({
      title: '坐标已锁定',
      icon: 'success',
    })
  } catch {
    uni.showToast({
      title: '定位失败，请检查定位权限',
      icon: 'none',
    })
  } finally {
    locking.value = false
  }
}

const chooseMapLocation = async () => {
  try {
    await ensureLocationPermission()
    const basePoint = lockedLocation.value || (await getCurrentLocation().catch(() => undefined))
    const result = await new Promise<UniApp.ChooseLocationSuccess>((resolve, reject) => {
      uni.chooseLocation({
        latitude: basePoint?.latitude,
        longitude: basePoint?.longitude,
        success: resolve,
        fail: reject,
      })
    })
    setLockedLocation(
      {
        latitude: Number(result.latitude),
        longitude: Number(result.longitude),
        accuracy: 10,
        timestamp: Date.now(),
      },
      '地图',
    )
  } catch {
    uni.showToast({
      title: '地图选点失败，请先授权定位',
      icon: 'none',
    })
  }
}

const applyManualLocation = () => {
  const latitude = Number(manualLocation.latitude)
  const longitude = Number(manualLocation.longitude)
  const altitude = manualLocation.altitude === '' ? undefined : Number(manualLocation.altitude)
  const accuracy = manualLocation.accuracy === '' ? undefined : Number(manualLocation.accuracy)

  if (!Number.isFinite(latitude) || !Number.isFinite(longitude) || Math.abs(latitude) > 90 || Math.abs(longitude) > 180) {
    uni.showToast({
      title: '请输入有效经纬度',
      icon: 'none',
    })
    return
  }

  setLockedLocation(
    {
      latitude: Number(latitude.toFixed(7)),
      longitude: Number(longitude.toFixed(7)),
      altitude: Number.isFinite(altitude) ? altitude : undefined,
      accuracy: Number.isFinite(accuracy) ? accuracy : undefined,
      timestamp: Date.now(),
    },
    '手动',
  )
}

const startRecord = () => {
  if (playingVoice.value) {
    voiceAudio.stop()
    playingVoice.value = false
  }
  recordStartedAt.value = Date.now()
  recorder.start({
    duration: 120000,
    format: 'mp3',
  } as UniApp.RecorderManagerStartOptions)
  recording.value = true
}

const stopRecord = () => {
  recorder.stop()
}

const toggleVoice = () => {
  if (!voicePath.value) {
    return
  }
  if (playingVoice.value) {
    voiceAudio.pause()
    playingVoice.value = false
    return
  }
  voiceAudio.src = voicePath.value
  voiceAudio.play()
  playingVoice.value = true
}

const deleteVoice = () => {
  voiceAudio.stop()
  playingVoice.value = false
  voicePath.value = ''
  voiceDuration.value = 0
}

const chooseImages = () => {
  uni.chooseImage({
    count: 6 - imagePaths.value.length,
    sourceType: ['camera', 'album'],
    sizeType: ['compressed'],
    success(result) {
      const selectedPaths = Array.isArray(result.tempFilePaths)
        ? result.tempFilePaths
        : [result.tempFilePaths]
      imagePaths.value = [...imagePaths.value, ...selectedPaths].slice(0, 6)
    },
  })
}

const removeImage = (image: string) => {
  imagePaths.value = imagePaths.value.filter((item) => item !== image)
}

const validate = () => {
  if (!userStore.isLogined) {
    return '请先登录后再保存墓地档案'
  }
  if (familyStore.isOffline) {
    return '当前离线，无法上传保存墓地档案'
  }
  if (!familyStore.currentFamilyId || !familyStore.currentFamily) {
    return '请先选择或创建家族圈'
  }
  if (!form.ancestorName.trim()) {
    return '请输入先辈姓名'
  }
  if (!lockedLocation.value) {
    return '请先锁定空间坐标'
  }
  return ''
}

const getErrorMessage = (error: any) =>
  error?.message ||
  error?.errMsg ||
  '保存失败，请检查接口地址、登录状态和家族圈权限'

const submit = async () => {
  if (userStore.isLogined && familyStore.currentFamilyId && !familyStore.currentFamily) {
    await familyStore.fetchFamilies().catch(() => null)
  }

  const message = validate()
  if (message) {
    uni.showToast({
      title: message,
      icon: 'none',
    })
    return
  }

  submitting.value = true
  saveProgress.value = '准备保存...'
  try {
    const uploadedImages: string[] = []
    for (let index = 0; index < imagePaths.value.length; index += 1) {
      saveProgress.value = `上传照片 ${index + 1}/${imagePaths.value.length}`
      try {
        uploadedImages.push(await uploadWithPresignedUrl(imagePaths.value[index], 'grave-image'))
      } catch (error: any) {
        throw new Error(error?.message || '照片上传失败，请检查接口地址或删除照片后重试')
      }
    }

    saveProgress.value = voicePath.value ? '上传语音路引...' : '提交墓地档案...'
    let uploadedVoice: string | undefined
    if (voicePath.value) {
      try {
        uploadedVoice = await uploadWithPresignedUrl(voicePath.value, 'grave-voice')
      } catch (error: any) {
        throw new Error(error?.message || '语音上传失败，请检查接口地址或删除录音后重试')
      }
    }

    const grave: CreateGravePayload['grave'] = {
      latitude: lockedLocation.value!.latitude,
      longitude: lockedLocation.value!.longitude,
      lockedAt: new Date().toISOString(),
    }
    if (Number.isFinite(lockedLocation.value!.altitude)) {
      grave.altitude = lockedLocation.value!.altitude
    }
    if (Number.isFinite(lockedLocation.value!.accuracy)) {
      grave.accuracy = lockedLocation.value!.accuracy
    }

    const media: CreateGravePayload['media'] = {
      images: uploadedImages,
    }
    if (uploadedVoice) {
      media.voice = uploadedVoice
    }

    const payload: CreateGravePayload = {
      clientRequestId: clientRequestId.value,
      familyId: familyStore.currentFamilyId,
      ancestorName: form.ancestorName.trim(),
      birthYear: form.birthYear.trim(),
      deathYear: form.deathYear.trim(),
      lifeSummary: form.lifeSummary.trim(),
      grave,
      media,
    }

    saveProgress.value = '提交墓地档案...'
    const ancestor = await familyStore.submitGrave(payload)
    familyStore.setCurrentAncestor(ancestor.id)
    resetAfterSubmit()
    uni.showToast({
      title: '墓地档案已保存',
      icon: 'success',
    })
    uni.switchTab({
      url: '/pages/grave/radar',
    })
  } catch (error: any) {
    uni.showModal({
      title: '保存失败',
      content: getErrorMessage(error),
      showCancel: false,
    })
  } finally {
    submitting.value = false
    saveProgress.value = ''
  }
}

const goFamily = () => {
  uni.switchTab({
    url: '/pages/family/manager',
  })
}
</script>

<style lang="scss" scoped>
.page {
  min-height: 100vh;
  padding: 18px 16px 32px;
  background: linear-gradient(180deg, #eef4ee 0%, #f8f3ea 45%, #f4eadb 100%);
  box-sizing: border-box;
}

.header {
  padding: 18px 0 8px;
}

.eyebrow,
.title,
.desc,
.panel-title,
.sample-count,
.hint {
  display: block;
}

.warning-panel {
  border-color: rgba(142, 61, 36, 0.28);
}

.eyebrow {
  color: #9d6a38;
  font-size: 12px;
  font-weight: 700;
}

.title {
  margin-top: 8px;
  color: #30241c;
  font-size: 24px;
  font-weight: 800;
  line-height: 1.35;
}

.desc {
  margin-top: 10px;
  color: #7a6a5a;
  font-size: 13px;
  line-height: 1.7;
}

.panel {
  margin-top: 14px;
  padding: 16px;
  overflow: hidden;
  background: #fffaf2;
  border: 1px solid rgba(122, 86, 53, 0.12);
  border-radius: 8px;
}

.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.panel-title {
  min-width: 0;
  color: #38281e;
  font-size: 16px;
  font-weight: 800;
  line-height: 1.35;
}

.sample-count {
  flex: 0 0 auto;
  color: #9b836b;
  font-size: 12px;
  line-height: 1.4;
  white-space: nowrap;
}

.input,
.textarea {
  width: 100%;
  margin-top: 12px;
  padding: 0 12px;
  color: #35261d;
  font-size: 14px;
  background: #f7eddc;
  border-radius: 8px;
  box-sizing: border-box;
}

.input {
  height: 44px;
}

.textarea {
  height: 112px;
  padding-top: 10px;
  line-height: 1.6;
}

.years-row {
  display: flex;
  gap: 10px;
}

.year-input {
  flex: 1;
  min-width: 0;
}

.location-card {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-top: 14px;
  padding: 12px;
  color: #5e4936;
  font-size: 13px;
  background: #f7eddc;
  border-radius: 8px;
}

.location-card text {
  display: block;
  line-height: 1.45;
}

.location-actions,
.manual-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  margin-top: 12px;
}

.manual-grid .input {
  width: 100%;
  margin-top: 0;
}

.primary-button,
.secondary-button,
.submit-button {
  height: 44px;
  padding: 0 12px;
  border-radius: 8px;
  font-size: 14px;
  line-height: 1.3;
}

.primary-button,
.submit-button {
  width: 100%;
  margin-top: 14px;
  color: #fff8ed;
  background: #7a5635;
}

.record-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  margin-top: 14px;
}

.voice-card {
  margin-top: 12px;
  padding: 12px;
  color: #5e4936;
  font-size: 13px;
  background: #f7eddc;
  border-radius: 8px;
}

.secondary-button {
  width: 100%;
  margin: 0;
  color: #7a5635;
  background: #efe0c6;
}

.hint {
  margin-top: 10px;
  color: #8b7764;
  font-size: 12px;
  line-height: 1.6;
}

.image-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
  margin-top: 14px;
}

.image-tile,
.preview-image,
.add-image-button {
  width: 100%;
  height: 30vw;
  max-height: 112px;
  min-height: 88px;
  border-radius: 8px;
}

.image-tile {
  position: relative;
  overflow: hidden;
}

.preview-image {
  display: block;
  background: #efe0c6;
}

.remove-image {
  position: absolute;
  right: 5px;
  bottom: 5px;
  width: 44px;
  height: 24px;
  margin: 0;
  color: #fff8ed;
  font-size: 11px;
  line-height: 1;
  background: rgba(49, 35, 26, 0.68);
  border-radius: 6px;
}

.add-image-button {
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0;
  padding: 0 6px;
  color: #7a5635;
  font-size: 12px;
  line-height: 1.3;
  background: #f7eddc;
  border: 1px dashed rgba(122, 86, 53, 0.28);
}

.submit-button {
  margin-top: 18px;
}

.save-progress {
  display: block;
  margin-top: 14px;
  color: #806c58;
  font-size: 12px;
  text-align: center;
}
</style>
