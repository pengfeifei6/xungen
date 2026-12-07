<template>
  <view class="xg-page add-page" :class="{ 'care-mode': uiStore.careMode }">
    <!-- 页面标题 -->
    <view class="page-header">
      <text class="page-title">{{ isEditMode ? '编辑先辈档案' : '录入先辈档案' }}</text>
      <text class="page-desc">
        {{
          isEditMode
            ? '修改信息或重新校准位置后保存，家族圈内成员可同步看到最新记录。'
            : '建议站在墓碑附近定位，记录山名备注、实景照与口述路引，方便后人寻路。'
        }}
      </text>
    </view>

    <!-- 编辑态提醒条 -->
    <view v-if="isEditMode" class="banner-strip edit-strip">
      <text class="banner-text">正在编辑：{{ form.ancestorName || '已有档案' }}</text>
      <button class="banner-btn" @click="cancelEdit">取消编辑</button>
    </view>

    <!-- 自动保存草稿条（仅新建模式且有草稿时展示） -->
    <view v-else-if="hasSavedDraft" class="banner-strip draft-strip">
      <text class="banner-text">内容已自动暂存草稿，切换页面不会丢失</text>
      <button class="banner-btn" @click="confirmClearDraft">清空</button>
    </view>

    <!-- 未选家族提示 -->
    <view v-if="!familyStore.currentFamilyId" class="xg-card warning-card">
      <text class="card-title">请先选择家族圈</text>
      <text class="card-hint">每份先辈档案都需要归属到一个家族圈，请先创建或加入家族。</text>
      <button class="xg-btn-primary mt-12" @click="goFamily">前往家族圈</button>
    </view>

    <!-- ① 先辈信息 -->
    <view class="xg-card step-card">
      <view class="step-head">
        <text class="step-badge">1</text>
        <text class="card-title">先辈信息</text>
      </view>

      <view class="field">
        <text class="field-label">先辈姓名 / 称谓 <text class="required">*</text></text>
        <input
          v-model="form.ancestorName"
          class="xg-input"
          placeholder="例如：曾祖父 沈公、外婆 李氏"
        />
      </view>

      <view class="field-row">
        <view class="field">
          <text class="field-label">生年（选填）</text>
          <input
            v-model="form.birthYear"
            class="xg-input"
            type="number"
            :maxlength="8"
            placeholder="如 1922"
          />
        </view>
        <view class="field">
          <text class="field-label">卒年（选填）</text>
          <input
            v-model="form.deathYear"
            class="xg-input"
            type="number"
            :maxlength="8"
            placeholder="如 1998"
          />
        </view>
      </view>

      <view class="field">
        <text class="field-label">墓地山名 / 地点简称（选填）</text>
        <input
          v-model="form.address"
          class="xg-input"
          placeholder="例如：乌石镇后山老松树旁"
        />
      </view>

      <view class="field">
        <view class="label-row">
          <text class="field-label">生平与走法备注（选填）</text>
          <text class="char-count">{{ form.lifeSummary.length }}/300</text>
        </view>
        <textarea
          v-model="form.lifeSummary"
          class="xg-textarea"
          :maxlength="300"
          placeholder="可记下先辈生平事迹、祖籍辈分，或从村口上山的参照物提示"
        />
      </view>
    </view>

    <!-- ② 墓地位置 -->
    <view class="xg-card step-card">
      <view class="step-head">
        <text class="step-badge">2</text>
        <text class="card-title">墓地位置 <text class="required">*</text></text>
        <text class="step-status" :class="{ ready: !!lockedLocation }">
          {{ locationStatusText }}
        </text>
      </view>

      <view v-if="lockedLocation" class="locked-box">
        <text class="locked-main">{{ accuracySummary }}</text>
        <text class="locked-sub">
          来源：{{ locationSource }} · {{ lockedLocation.latitude.toFixed(6) }},
          {{ lockedLocation.longitude.toFixed(6) }}
        </text>
      </view>

      <view v-if="locking" class="sampling-bar">
        <view class="sampling-head">
          <text class="sampling-text">正在为您稳定定位（{{ samples.length }}/{{ SAMPLE_TOTAL }}）...</text>
          <text class="cancel-link" @click="cancelSampling">停止</text>
        </view>
        <view class="progress-track">
          <view
            class="progress-fill"
            :style="{ width: `${Math.round((samples.length / SAMPLE_TOTAL) * 100)}%` }"
          />
        </view>
      </view>

      <view class="loc-actions">
        <button class="xg-btn-primary" :loading="locking" :disabled="locking" @click="lockLocation">
          {{ lockedLocation ? '重新定位当前位置' : '定位当前位置' }}
        </button>
        <button class="xg-btn-secondary" :disabled="locking" @click="chooseMapLocation">
          在地图上点选
        </button>
      </view>

      <!-- 进阶手动输入默认折叠，不给长辈增加干扰 -->
      <view class="fold-trigger" @click="showManualCoord = !showManualCoord">
        <text class="fold-label">手动输入经纬度（进阶校准）</text>
        <text class="fold-arrow">{{ showManualCoord ? '收起 ▴' : '展开 ▾' }}</text>
      </view>

      <view v-if="showManualCoord" class="manual-box">
        <view class="field-row">
          <input
            v-model="manualLocation.latitude"
            class="xg-input"
            type="digit"
            placeholder="纬度，如 27.8291"
          />
          <input
            v-model="manualLocation.longitude"
            class="xg-input"
            type="digit"
            placeholder="经度，如 112.9432"
          />
        </view>
        <view class="field-row mt-8">
          <input
            v-model="manualLocation.altitude"
            class="xg-input"
            type="digit"
            placeholder="海拔米（选填）"
          />
          <input
            v-model="manualLocation.accuracy"
            class="xg-input"
            type="digit"
            placeholder="误差米（选填）"
          />
        </view>
        <button class="xg-btn-outline mt-10" @click="applyManualLocation">应用手动坐标</button>
      </view>
    </view>

    <!-- ③ 语音路引 -->
    <view class="xg-card step-card">
      <view class="step-head">
        <text class="step-badge">3</text>
        <text class="card-title">语音路引（选填）</text>
        <text class="step-status" :class="{ ready: !!voicePath }">
          {{ recording ? `录音中 ${formatSeconds(recordingSeconds)}` : voicePath ? '已录制' : '未录制' }}
        </text>
      </view>

      <text class="card-hint">
        可对着手机讲一段进山路线，比如“从村口石桥往左走，过两棵大樟树右拐上坡”。
      </text>

      <view v-if="recording" class="recording-panel">
        <view class="recording-indicator">
          <view class="rec-dot" />
          <text class="rec-time">正在录音 {{ formatSeconds(recordingSeconds) }}</text>
        </view>
        <button class="xg-btn-danger" @click="stopRecord">完成录音</button>
      </view>

      <view v-else-if="voicePath" class="voice-ready-box">
        <view class="voice-summary">
          <text class="voice-label">
            {{ voiceDuration ? `已录制语音路引（约 ${voiceDuration} 秒）` : '已保存语音路引' }}
          </text>
        </view>
        <view class="voice-btns">
          <button class="xg-btn-secondary" @click="toggleVoice">
            {{ playingVoice ? '暂停试听' : '点击试听' }}
          </button>
          <button class="xg-btn-outline" @click="deleteVoice">删除重录</button>
        </view>
      </view>

      <button v-else class="xg-btn-secondary mt-12" @click="startRecord">开始录制语音路引</button>
    </view>

    <!-- ④ 墓碑与环境照片 -->
    <view class="xg-card step-card">
      <view class="step-head">
        <text class="step-badge">4</text>
        <text class="card-title">墓碑与周边实景照（选填）</text>
        <text class="step-status">{{ imagePaths.length }}/6</text>
      </view>

      <text class="card-hint">
        建议拍一张正对墓碑的照片（用于实景比对），再拍几张周边路口或树木参照物。
      </text>

      <view class="image-grid">
        <view v-for="(image, idx) in imagePaths" :key="`${image}-${idx}`" class="image-tile">
          <image
            class="preview-image"
            :src="image"
            mode="aspectFill"
            @click="previewImage(idx)"
          />
          <view class="remove-badge" @click.stop="removeImage(idx)">×</view>
        </view>
        <view v-if="imagePaths.length < 6" class="add-image-tile" @click="chooseImages">
          <text class="add-plus">+</text>
          <text class="add-label">拍照 / 相册</text>
        </view>
      </view>
    </view>

    <!-- 底部保存区 -->
    <view class="submit-area">
      <text v-if="saveProgress" class="save-progress">{{ saveProgress }}</text>
      <button class="xg-btn-primary submit-btn" :loading="submitting" @click="submit">
        {{ isEditMode ? '保存修改' : '保存先辈档案' }}
      </button>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { onHide, onLoad, onShow, onUnload } from '@dcloudio/uni-app'
import { useFamilyStore } from '@/store/family'
import { useUiStore } from '@/store/ui'
import { useUserStore } from '@/store/user'
import {
  collectStableLocation,
  ensureLocationPermission,
  getAccuracyLabel,
  getCurrentLocation,
} from '@/utils/geo'
import { uploadWithPresignedUrl } from '@/utils/request'
import type { CreateGravePayload, GeoPoint, UpdateGravePayload } from '@/types/ancestor'

const familyStore = useFamilyStore()
const userStore = useUserStore()
const uiStore = useUiStore()

const recorder = uni.getRecorderManager()
const voiceAudio = uni.createInnerAudioContext()
const DRAFT_KEY = 'GRAVE_ADD_DRAFT_V2'
const SAMPLE_TOTAL = 6

const isRemoteUrl = (url?: string) => !!url && /^https?:\/\//.test(url)

type GraveAddDraft = {
  clientRequestId?: string
  form?: {
    ancestorName?: string
    birthYear?: string
    deathYear?: string
    address?: string
    lifeSummary?: string
  }
  manualLocation?: {
    latitude?: string
    longitude?: string
    altitude?: string
    accuracy?: string
  }
  lockedLocation?: GeoPoint
  locationSource?: '当前定位' | '地图点选' | '手动输入'
}

const form = reactive({
  ancestorName: '',
  birthYear: '',
  deathYear: '',
  address: '',
  lifeSummary: '',
})
const manualLocation = reactive({
  latitude: '',
  longitude: '',
  altitude: '',
  accuracy: '',
})

const editingId = ref('')
const locking = ref(false)
const cancelLockFlag = ref(false)
const submitting = ref(false)
const recording = ref(false)
const recordingSeconds = ref(0)
const recordTimer = ref<number>()
const playingVoice = ref(false)
const showManualCoord = ref(false)
const samples = ref<GeoPoint[]>([])
const lockedLocation = ref<GeoPoint>()
const locationSource = ref<'当前定位' | '地图点选' | '手动输入'>('当前定位')
const imagePaths = ref<string[]>([])
const voicePath = ref('')
const voiceDuration = ref(0)
const recordStartedAt = ref(0)
const saveProgress = ref('')
const draftReady = ref(false)
const hasSavedDraft = ref(false)
const clientRequestId = ref('')

const isEditMode = computed(() => Boolean(editingId.value))

const locationStatusText = computed(() => {
  if (locking.value) {
    return `定位中 ${samples.value.length}/${SAMPLE_TOTAL}`
  }
  return lockedLocation.value ? '已定位' : '待定位'
})

const accuracySummary = computed(() => getAccuracyLabel(lockedLocation.value?.accuracy))

const formatSeconds = (sec: number) => {
  const m = Math.floor(sec / 60)
  const s = sec % 60
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
}

const newClientRequestId = () => `grave_${Date.now()}_${Math.random().toString(36).slice(2, 10)}`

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

const clearFormFields = () => {
  Object.assign(form, {
    ancestorName: '',
    birthYear: '',
    deathYear: '',
    address: '',
    lifeSummary: '',
  })
  Object.assign(manualLocation, {
    latitude: '',
    longitude: '',
    altitude: '',
    accuracy: '',
  })
  lockedLocation.value = undefined
  locationSource.value = '当前定位'
  imagePaths.value = []
  deleteVoice()
  showManualCoord.value = false
}

const loadDraft = () => {
  const draft = uni.getStorageSync(DRAFT_KEY) as GraveAddDraft | ''
  if (!draft || typeof draft !== 'object') {
    clientRequestId.value = newClientRequestId()
    hasSavedDraft.value = false
    draftReady.value = true
    return
  }

  clientRequestId.value = draft.clientRequestId || newClientRequestId()
  Object.assign(form, {
    ancestorName: draft.form?.ancestorName || '',
    birthYear: draft.form?.birthYear || '',
    deathYear: draft.form?.deathYear || '',
    address: draft.form?.address || '',
    lifeSummary: draft.form?.lifeSummary || '',
  })
  Object.assign(manualLocation, {
    latitude: draft.manualLocation?.latitude || '',
    longitude: draft.manualLocation?.longitude || '',
    altitude: draft.manualLocation?.altitude || '',
    accuracy: draft.manualLocation?.accuracy || '',
  })
  lockedLocation.value = draft.lockedLocation
  locationSource.value = draft.locationSource || '当前定位'
  hasSavedDraft.value = true
  draftReady.value = true
}

const saveDraft = () => {
  if (!draftReady.value || submitting.value || isEditMode.value) {
    return
  }
  const hasContent =
    !!form.ancestorName.trim() ||
    !!form.birthYear.trim() ||
    !!form.deathYear.trim() ||
    !!form.address.trim() ||
    !!form.lifeSummary.trim() ||
    !!manualLocation.latitude ||
    !!manualLocation.longitude ||
    !!lockedLocation.value

  if (!hasContent) {
    uni.removeStorageSync(DRAFT_KEY)
    hasSavedDraft.value = false
    return
  }

  uni.setStorageSync(DRAFT_KEY, {
    clientRequestId: clientRequestId.value,
    form: { ...form },
    manualLocation: { ...manualLocation },
    lockedLocation: lockedLocation.value,
    locationSource: locationSource.value,
  } as GraveAddDraft)
  hasSavedDraft.value = true
}

const clearDraft = () => {
  uni.removeStorageSync(DRAFT_KEY)
  hasSavedDraft.value = false
}

const confirmClearDraft = () => {
  uni.showModal({
    title: '清空当前草稿',
    content: '确认清空已填写的内容，重新开始录入吗？',
    success(res) {
      if (res.confirm) {
        clearFormFields()
        clearDraft()
        clientRequestId.value = newClientRequestId()
      }
    },
  })
}

const loadEditingTarget = (ancestorId: string) => {
  const target = familyStore.getAncestorById(ancestorId)
  if (!target) {
    familyStore.clearEditingAncestor()
    editingId.value = ''
    return
  }
  draftReady.value = false
  editingId.value = target.id
  Object.assign(form, {
    ancestorName: target.name || '',
    birthYear: target.birthYear || '',
    deathYear: target.deathYear || '',
    address: target.grave?.address || '',
    lifeSummary: target.lifeSummary || '',
  })
  if (target.grave) {
    setLockedLocation(
      {
        latitude: target.grave.latitude,
        longitude: target.grave.longitude,
        altitude: target.grave.altitude,
        accuracy: target.grave.accuracy,
      },
      '当前定位',
    )
  } else {
    lockedLocation.value = undefined
  }
  imagePaths.value = [...(target.media?.images || [])]
  voicePath.value = target.media?.voice || ''
  voiceDuration.value = 0
  uni.setNavigationBarTitle({ title: '编辑先辈档案' })
  draftReady.value = true
}

const cancelEdit = () => {
  editingId.value = ''
  familyStore.clearEditingAncestor()
  uni.setNavigationBarTitle({ title: '录入先辈档案' })
  clearFormFields()
  loadDraft()
}

onLoad((options) => {
  if (options?.family_id) {
    familyStore.setCurrentFamily(String(options.family_id))
  }
  if (!familyStore.editingAncestorId) {
    loadDraft()
  }
})

onShow(async () => {
  await familyStore.fetchFamilies().catch(() => null)
  if (familyStore.editingAncestorId) {
    if (editingId.value !== familyStore.editingAncestorId) {
      loadEditingTarget(familyStore.editingAncestorId)
    }
  } else if (editingId.value) {
    cancelEdit()
  } else {
    uni.setNavigationBarTitle({ title: '录入先辈档案' })
  }
})

watch(
  () => [
    form.ancestorName,
    form.birthYear,
    form.deathYear,
    form.address,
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

const stopRecordTimer = () => {
  if (recordTimer.value) {
    clearInterval(recordTimer.value)
    recordTimer.value = undefined
  }
}

recorder.onStop((result) => {
  recording.value = false
  stopRecordTimer()
  if (result.tempFilePath) {
    voicePath.value = result.tempFilePath
    voiceDuration.value = Math.max(1, Math.round((Date.now() - recordStartedAt.value) / 1000))
  }
})

recorder.onError(() => {
  recording.value = false
  stopRecordTimer()
  uni.showToast({
    title: '录音失败，请检查麦克风权限',
    icon: 'none',
  })
})

const stopMediaOnLeave = () => {
  cancelLockFlag.value = true
  if (recording.value) {
    recorder.stop()
  }
  stopRecordTimer()
  if (playingVoice.value) {
    voiceAudio.stop()
    playingVoice.value = false
  }
}

onHide(() => {
  stopMediaOnLeave()
})

onUnload(() => {
  stopMediaOnLeave()
  voiceAudio.destroy()
})

voiceAudio.onEnded(() => {
  playingVoice.value = false
})

voiceAudio.onError(() => {
  playingVoice.value = false
  uni.showToast({
    title: '语音播放失败',
    icon: 'none',
  })
})

const lockLocation = async () => {
  if (locking.value) {
    return
  }

  locking.value = true
  cancelLockFlag.value = false
  samples.value = []
  try {
    const point = await collectStableLocation(
      SAMPLE_TOTAL,
      750,
      (sample) => {
        samples.value.push(sample)
      },
      () => cancelLockFlag.value,
    )
    setLockedLocation(point, '当前定位')
    uni.showToast({
      title: '位置已记录',
      icon: 'success',
    })
  } catch {
    uni.showToast({
      title: '定位失败，请检查手机位置权限',
      icon: 'none',
    })
  } finally {
    locking.value = false
  }
}

const cancelSampling = () => {
  cancelLockFlag.value = true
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
      '地图点选',
    )
    if (!form.address.trim() && (result.name || result.address)) {
      form.address = (result.name || result.address || '').trim()
    }
    uni.showToast({
      title: '已选定地图位置',
      icon: 'success',
    })
  } catch (error: any) {
    if (error?.errMsg?.includes('cancel')) {
      return
    }
    uni.showToast({
      title: '地图选点未完成，请确认定位权限',
      icon: 'none',
    })
  }
}

const applyManualLocation = () => {
  const latitude = Number(manualLocation.latitude)
  const longitude = Number(manualLocation.longitude)
  const altitude = manualLocation.altitude === '' ? undefined : Number(manualLocation.altitude)
  const accuracy = manualLocation.accuracy === '' ? undefined : Number(manualLocation.accuracy)

  if (
    !Number.isFinite(latitude) ||
    !Number.isFinite(longitude) ||
    Math.abs(latitude) > 90 ||
    Math.abs(longitude) > 180
  ) {
    uni.showToast({
      title: '请输入有效的纬度与经度',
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
    '手动输入',
  )
  uni.showToast({
    title: '已应用手动坐标',
    icon: 'success',
  })
}

const startRecord = () => {
  if (playingVoice.value) {
    voiceAudio.stop()
    playingVoice.value = false
  }
  recordStartedAt.value = Date.now()
  recordingSeconds.value = 0
  stopRecordTimer()
  recordTimer.value = setInterval(() => {
    recordingSeconds.value = Math.floor((Date.now() - recordStartedAt.value) / 1000)
  }, 500) as unknown as number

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
  if (playingVoice.value) {
    voiceAudio.stop()
    playingVoice.value = false
  }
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

const previewImage = (index: number) => {
  uni.previewImage({
    current: imagePaths.value[index],
    urls: imagePaths.value,
  })
}

const removeImage = (index: number) => {
  imagePaths.value = imagePaths.value.filter((_, idx) => idx !== index)
}

const validate = () => {
  if (!userStore.isLogined) {
    return '请先登录后再保存档案'
  }
  if (familyStore.isOffline) {
    return '当前无网络，暂不能提交保存，内容已帮您保留在草稿中'
  }
  if (!familyStore.currentFamilyId || !familyStore.currentFamily) {
    return '请先选择或创建家族圈'
  }
  if (!form.ancestorName.trim()) {
    return '请填写先辈姓名或称谓'
  }
  if (!lockedLocation.value) {
    return '请先定位当前位置或在地图上点选墓地位置'
  }
  return ''
}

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
  saveProgress.value = '正在准备保存...'
  try {
    const finalImages: string[] = []
    for (let index = 0; index < imagePaths.value.length; index += 1) {
      const path = imagePaths.value[index]
      if (isRemoteUrl(path)) {
        finalImages.push(path)
        continue
      }
      saveProgress.value = `正在上传照片 (${index + 1}/${imagePaths.value.length})...`
      try {
        finalImages.push(await uploadWithPresignedUrl(path, 'grave-image'))
      } catch (error: any) {
        throw new Error(error?.message || '照片上传失败，请检查网络后重试')
      }
    }

    let finalVoice: string | undefined
    if (voicePath.value) {
      if (isRemoteUrl(voicePath.value)) {
        finalVoice = voicePath.value
      } else {
        saveProgress.value = '正在上传语音路引...'
        try {
          finalVoice = await uploadWithPresignedUrl(voicePath.value, 'grave-voice')
        } catch (error: any) {
          throw new Error(error?.message || '语音上传失败，请检查网络后重试')
        }
      }
    }

    const grave: CreateGravePayload['grave'] = {
      latitude: lockedLocation.value!.latitude,
      longitude: lockedLocation.value!.longitude,
      address: form.address.trim() || undefined,
      lockedAt: new Date().toISOString(),
    }
    if (Number.isFinite(lockedLocation.value!.altitude)) {
      grave.altitude = lockedLocation.value!.altitude
    }
    if (Number.isFinite(lockedLocation.value!.accuracy)) {
      grave.accuracy = lockedLocation.value!.accuracy
    }

    const media: CreateGravePayload['media'] = {
      images: finalImages,
      ...(finalVoice ? { voice: finalVoice } : {}),
    }

    saveProgress.value = isEditMode.value ? '正在保存修改...' : '正在提交先辈档案...'
    let savedAncestorId = ''

    if (isEditMode.value) {
      const updatePayload: UpdateGravePayload = {
        ancestorId: editingId.value,
        familyId: familyStore.currentFamilyId,
        ancestorName: form.ancestorName.trim(),
        birthYear: form.birthYear.trim(),
        deathYear: form.deathYear.trim(),
        lifeSummary: form.lifeSummary.trim(),
        grave,
        media,
      }
      const updated = await familyStore.updateGrave(updatePayload)
      savedAncestorId = updated.id
      editingId.value = ''
      familyStore.clearEditingAncestor()
      uni.setNavigationBarTitle({ title: '录入先辈档案' })
      clearFormFields()
    } else {
      const createPayload: CreateGravePayload = {
        clientRequestId: clientRequestId.value,
        familyId: familyStore.currentFamilyId,
        ancestorName: form.ancestorName.trim(),
        birthYear: form.birthYear.trim(),
        deathYear: form.deathYear.trim(),
        lifeSummary: form.lifeSummary.trim(),
        grave,
        media,
      }
      const created = await familyStore.submitGrave(createPayload)
      savedAncestorId = created.id
      clearFormFields()
      clearDraft()
      clientRequestId.value = newClientRequestId()
    }

    familyStore.setCurrentAncestor(savedAncestorId)
    uni.showToast({
      title: '档案已保存',
      icon: 'success',
    })
    uni.navigateTo({
      url: `/pages/grave/detail?ancestor_id=${encodeURIComponent(savedAncestorId)}`,
    })
  } catch (error: any) {
    uni.showModal({
      title: '保存未完成',
      content: error?.message || '请检查网络连接或稍后再试',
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
.add-page {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.page-header {
  padding: 4px 2px 4px;
}

.page-title,
.page-desc {
  display: block;
}

.page-title {
  color: var(--xg-ink);
  font-size: var(--xg-fs-xl);
  font-weight: 700;
  line-height: 1.25;
}

.page-desc {
  margin-top: 6px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-sm);
  line-height: 1.65;
}

.banner-strip {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 14px;
  border-radius: var(--xg-radius-sm);
}

.edit-strip {
  background: var(--xg-primary-soft);
  border: 1px solid rgba(45, 82, 68, 0.2);
}

.draft-strip {
  background: var(--xg-gold-soft);
  border: 1px solid rgba(155, 112, 52, 0.2);
}

.banner-text {
  flex: 1;
  min-width: 0;
  color: var(--xg-ink);
  font-size: var(--xg-fs-xs);
  font-weight: 600;
}

.banner-btn {
  flex: 0 0 auto;
  height: 32px;
  margin: 0;
  padding: 0 12px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-xs);
  background: var(--xg-surface);
  border: 1px solid var(--xg-border-strong);
  border-radius: 8px;
}

.warning-card {
  border-color: rgba(169, 63, 46, 0.28);
}

.step-head {
  display: flex;
  align-items: center;
  gap: 10px;
}

.step-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 26px;
  width: 26px;
  height: 26px;
  color: var(--xg-white);
  font-size: 13px;
  font-weight: 700;
  background: var(--xg-primary);
  border-radius: 50%;
}

.card-title {
  flex: 1;
  min-width: 0;
  color: var(--xg-ink);
  font-size: var(--xg-fs-md);
  font-weight: 700;
}

.required {
  color: var(--xg-seal);
}

.step-status {
  flex: 0 0 auto;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
  font-weight: 600;
}

.step-status.ready {
  color: var(--xg-primary);
}

.card-hint {
  display: block;
  margin-top: 8px;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
  line-height: 1.6;
}

.field {
  margin-top: 14px;
}

.field-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.label-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.field-label {
  display: block;
  margin-bottom: 6px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-sm);
  font-weight: 600;
}

.char-count {
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
}

.locked-box {
  margin-top: 14px;
  padding: 12px 14px;
  background: var(--xg-surface-tint);
  border: 1px solid rgba(45, 82, 68, 0.2);
  border-radius: var(--xg-radius-sm);
}

.locked-main,
.locked-sub {
  display: block;
}

.locked-main {
  color: var(--xg-primary);
  font-size: var(--xg-fs-sm);
  font-weight: 700;
}

.locked-sub {
  margin-top: 4px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-xs);
}

.sampling-bar {
  margin-top: 14px;
  padding: 12px;
  background: var(--xg-surface-muted);
  border-radius: var(--xg-radius-sm);
}

.sampling-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.sampling-text {
  color: var(--xg-ink);
  font-size: var(--xg-fs-sm);
  font-weight: 600;
}

.cancel-link {
  color: var(--xg-seal);
  font-size: var(--xg-fs-sm);
  font-weight: 600;
  padding: 2px 6px;
}

.progress-track {
  width: 100%;
  height: 6px;
  margin-top: 10px;
  overflow: hidden;
  background: #dfd7cb;
  border-radius: 999px;
}

.progress-fill {
  height: 100%;
  background: var(--xg-primary);
  border-radius: 999px;
  transition: width 0.25s ease;
}

.loc-actions {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-top: 14px;
}

.fold-trigger {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid var(--xg-border);
}

.fold-label,
.fold-arrow {
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
}

.manual-box {
  margin-top: 12px;
}

.mt-8 {
  margin-top: 8px;
}

.mt-10 {
  margin-top: 10px;
}

.mt-12 {
  margin-top: 12px;
}

/* 语音录制 */
.recording-panel {
  margin-top: 14px;
  padding: 14px;
  background: var(--xg-seal-soft);
  border-radius: var(--xg-radius-sm);
}

.recording-indicator {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  margin-bottom: 12px;
}

.rec-dot {
  width: 10px;
  height: 10px;
  background: var(--xg-seal);
  border-radius: 50%;
}

.rec-time {
  color: var(--xg-seal);
  font-size: var(--xg-fs-md);
  font-weight: 700;
}

.voice-ready-box {
  margin-top: 14px;
  padding: 12px;
  background: var(--xg-surface-muted);
  border-radius: var(--xg-radius-sm);
}

.voice-label {
  display: block;
  margin-bottom: 10px;
  color: var(--xg-ink);
  font-size: var(--xg-fs-sm);
  font-weight: 600;
}

.voice-btns {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

/* 照片网格 */
.image-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
  margin-top: 14px;
}

.image-tile,
.add-image-tile {
  position: relative;
  width: 100%;
  height: 98px;
  border-radius: var(--xg-radius-sm);
  overflow: hidden;
}

.preview-image {
  width: 100%;
  height: 100%;
  background: var(--xg-surface-muted);
}

.remove-badge {
  position: absolute;
  top: 6px;
  right: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  color: #fff;
  font-size: 16px;
  font-weight: 700;
  line-height: 1;
  background: rgba(32, 28, 24, 0.72);
  border-radius: 50%;
}

.add-image-tile {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  color: var(--xg-primary);
  background: var(--xg-primary-soft);
  border: 1px dashed rgba(45, 82, 68, 0.35);
}

.add-plus {
  font-size: 24px;
  font-weight: 400;
  line-height: 1;
}

.add-label {
  font-size: var(--xg-fs-xs);
  font-weight: 600;
}

.submit-area {
  margin-top: 6px;
}

.save-progress {
  display: block;
  margin-bottom: 10px;
  color: var(--xg-primary);
  font-size: var(--xg-fs-sm);
  font-weight: 600;
  text-align: center;
}

.submit-btn {
  height: 52px;
  font-size: var(--xg-fs-md);
}
</style>
