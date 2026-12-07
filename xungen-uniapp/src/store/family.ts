import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { get, post } from '@/utils/request'
import { storage } from '@/utils/storage'
import type {
  Ancestor,
  CreateCheckinPayload,
  CreateGravePayload,
  Family,
  GraveCheckin,
  GraveMedia,
  NetworkType,
  OfflineFamilyPacket,
  OfflineSyncState,
  UpdateGravePayload,
} from '@/types/ancestor'

type MediaJob = {
  url: string
  replace: (localPath: string) => void
}

const isRemoteUrl = (url?: string) => !!url && /^https?:\/\//.test(url)

const getFamilyId = (familyId?: string) => String(familyId || '')

const downloadFile = (url: string) =>
  new Promise<string>((resolve, reject) => {
    uni.downloadFile({
      url,
      success(response) {
        if (response.statusCode && response.statusCode >= 400) {
          reject(response)
          return
        }
        resolve(response.tempFilePath)
      },
      fail: reject,
    })
  })

const saveFile = (tempFilePath: string) =>
  new Promise<string>((resolve) => {
    uni.saveFile({
      tempFilePath,
      success(response) {
        resolve(response.savedFilePath)
      },
      fail() {
        resolve(tempFilePath)
      },
    })
  })

const downloadRemoteToLocal = async (url: string) => {
  if (!isRemoteUrl(url)) {
    return url
  }
  const tempPath = await downloadFile(url)
  return saveFile(tempPath)
}

const addMediaJobs = (media: GraveMedia | undefined, jobs: MediaJob[]) => {
  if (!media) {
    return
  }

  media.images?.forEach((url, index) => {
    if (isRemoteUrl(url)) {
      jobs.push({
        url,
        replace: (localPath) => {
          media.images[index] = localPath
        },
      })
    }
  })

  if (isRemoteUrl(media.voice)) {
    jobs.push({
      url: media.voice as string,
      replace: (localPath) => {
        media.voice = localPath
      },
    })
  }
}

const clonePacket = (packet: OfflineFamilyPacket): OfflineFamilyPacket =>
  JSON.parse(JSON.stringify(packet))

const getLocalPacketState = (family: Family, packet?: OfflineFamilyPacket): OfflineSyncState => {
  if (!packet) {
    return 'none'
  }
  if (
    family.updatedAt &&
    packet.updatedAt &&
    new Date(family.updatedAt) > new Date(packet.updatedAt)
  ) {
    return 'stale'
  }
  return 'localized'
}

const mergeCheckins = (ancestor: Ancestor): Ancestor => {
  const localCheckins = storage.getLocalCheckins(ancestor.id)
  const serverCheckins = ancestor.checkins || []
  if (!localCheckins.length) {
    return ancestor
  }

  const existingIds = new Set(serverCheckins.map((item) => item.id))
  const merged = [
    ...serverCheckins,
    ...localCheckins.filter((item) => !existingIds.has(item.id)),
  ].sort((a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime())

  return {
    ...ancestor,
    checkins: merged,
  }
}

const mergeLocalizedMedia = (ancestor: Ancestor, cachedAncestor?: Ancestor): Ancestor => {
  if (!cachedAncestor?.media) {
    return ancestor
  }

  const serverImages = ancestor.media?.images || []
  const cachedImages = cachedAncestor.media.images || []
  const resolvedImages =
    serverImages.length === cachedImages.length &&
    cachedImages.every((url) => url && !isRemoteUrl(url))
      ? cachedImages
      : serverImages

  const resolvedVoice =
    ancestor.media?.voice && cachedAncestor.media.voice && !isRemoteUrl(cachedAncestor.media.voice)
      ? cachedAncestor.media.voice
      : ancestor.media?.voice

  return {
    ...ancestor,
    media: {
      images: resolvedImages,
      voice: resolvedVoice,
    },
  }
}

export const useFamilyStore = defineStore('family', () => {
  const networkType = ref<NetworkType>(storage.getNetworkType())
  const families = ref<Family[]>([])
  const ancestorsByFamily = ref<Record<string, Ancestor[]>>({})
  const currentFamilyId = ref(storage.getCurrentFamilyId())
  const currentAncestorId = ref(storage.getCurrentAncestorId())
  const editingAncestorId = ref('')
  const offlinePackets = ref<Record<string, OfflineFamilyPacket>>({})
  const syncStates = ref<Record<string, OfflineSyncState>>({})
  const syncProgress = ref<Record<string, number>>({})
  const checkinRevision = ref(0)

  const isOffline = computed(() => networkType.value === 'none')

  const currentFamily = computed(() =>
    families.value.find((family) => family.id === currentFamilyId.value),
  )

  /**
   * 优先展示在线最新档案（保留本地已缓存的媒体路径），断网或未拉取时自动回退离线包。
   * 避免下载离线包后新增/修改的先辈档案被旧缓存覆盖。
   */
  const currentAncestors = computed(() => {
    void checkinRevision.value
    const familyId = currentFamilyId.value
    if (!familyId) {
      return []
    }

    const packetAncestors = offlinePackets.value[familyId]?.ancestors || []
    const onlineAncestors = ancestorsByFamily.value[familyId] || []

    if (isOffline.value || !onlineAncestors.length) {
      return packetAncestors.map(mergeCheckins)
    }

    const packetMap = new Map(packetAncestors.map((item) => [item.id, item]))
    return onlineAncestors.map((ancestor) =>
      mergeCheckins(mergeLocalizedMedia(ancestor, packetMap.get(ancestor.id))),
    )
  })

  const currentAncestor = computed(() => {
    if (!currentAncestorId.value) {
      return undefined
    }
    return getAncestorById(currentAncestorId.value)
  })

  const setNetworkType = (type: NetworkType) => {
    networkType.value = type || 'unknown'
    storage.setNetworkType(networkType.value)
  }

  const setCurrentFamily = (familyId: string) => {
    currentFamilyId.value = familyId
    storage.setCurrentFamilyId(familyId)
    hydrateOfflinePacket(familyId)
  }

  const setCurrentAncestor = (ancestorId: string) => {
    currentAncestorId.value = ancestorId
    storage.setCurrentAncestorId(ancestorId)
  }

  const setEditingAncestor = (ancestorId: string) => {
    editingAncestorId.value = ancestorId
  }

  const clearEditingAncestor = () => {
    editingAncestorId.value = ''
  }

  const hydrateOfflinePacket = (familyId: string) => {
    const id = getFamilyId(familyId)
    if (!id) {
      return undefined
    }

    const packet = storage.getOfflinePacket(id)
    if (packet) {
      offlinePackets.value[id] = packet
      const family = families.value.find((item) => item.id === id) || packet.family
      syncStates.value[id] = getLocalPacketState(family, packet)
      if (!ancestorsByFamily.value[id]?.length) {
        ancestorsByFamily.value[id] = packet.ancestors || []
      }
    }
    return packet
  }

  const hydrateAllOfflinePackets = () => {
    families.value.forEach((family) => {
      const packet = hydrateOfflinePacket(family.id)
      syncStates.value[family.id] = getLocalPacketState(family, packet)
    })
  }

  const fetchFamilies = async () => {
    if (isOffline.value) {
      const packet = hydrateOfflinePacket(currentFamilyId.value)
      if (packet && !families.value.some((family) => family.id === packet.family.id)) {
        families.value = [packet.family, ...families.value]
      }
      hydrateAllOfflinePackets()
      return families.value
    }

    const result = await get<Family[] | { list: Family[] }>('/api/v1/family/list', undefined, {
      hideErrorToast: true,
      timeout: 3500,
    }).catch(() => undefined)

    if (result === undefined) {
      hydrateAllOfflinePackets()
      return families.value
    }

    const list = Array.isArray(result) ? result : result?.list || []
    families.value = list.map((family) => ({
      ...family,
      id: String(family.id),
    }))

    if (families.value.length) {
      if (
        !currentFamilyId.value ||
        !families.value.some((item) => item.id === currentFamilyId.value)
      ) {
        setCurrentFamily(families.value[0].id)
      }
    } else {
      setCurrentFamily('')
    }

    hydrateAllOfflinePackets()
    return families.value
  }

  const fetchAncestors = async (familyId = currentFamilyId.value) => {
    const id = getFamilyId(familyId)
    if (!id) {
      return []
    }

    const localPacket = hydrateOfflinePacket(id)
    if (isOffline.value) {
      return (localPacket?.ancestors || []).map(mergeCheckins)
    }

    const result = await get<Ancestor[] | { list: Ancestor[] }>(
      '/api/v1/family/ancestors',
      {
        family_id: id,
      },
      {
        hideErrorToast: true,
        timeout: 4500,
      },
    ).catch(() => undefined)

    if (result === undefined) {
      return currentAncestors.value
    }

    const list = Array.isArray(result) ? result : result?.list || []
    ancestorsByFamily.value[id] = list.map((ancestor) => ({
      ...ancestor,
      id: String(ancestor.id),
      familyId: String(ancestor.familyId || id),
    }))

    return currentAncestors.value
  }

  const createFamily = async (name: string) => {
    const family = await post<Family>('/api/v1/family/create', { name })
    const normalizedFamily = {
      ...family,
      id: String(family.id),
    }
    families.value.unshift(normalizedFamily)
    setCurrentFamily(normalizedFamily.id)
    return normalizedFamily
  }

  const joinFamily = async (inviteCode: string) => {
    const family = await post<Family>('/api/v1/family/join', {
      invite_code: inviteCode.trim().toUpperCase(),
    })
    const normalizedFamily = {
      ...family,
      id: String(family.id),
    }

    const index = families.value.findIndex((item) => item.id === normalizedFamily.id)
    if (index >= 0) {
      families.value[index] = normalizedFamily
    } else {
      families.value.unshift(normalizedFamily)
    }

    setCurrentFamily(normalizedFamily.id)
    return normalizedFamily
  }

  const localizePacketMedia = async (
    packet: OfflineFamilyPacket,
    familyId: string,
    onProgress?: (finished: number, total: number) => void,
  ) => {
    const localizedPacket = clonePacket(packet)
    const jobs: MediaJob[] = []

    addMediaJobs(localizedPacket.media, jobs)
    localizedPacket.ancestors?.forEach((ancestor) => {
      addMediaJobs(ancestor.media, jobs)
    })

    if (!jobs.length) {
      syncProgress.value[familyId] = 100
      return localizedPacket
    }

    for (let index = 0; index < jobs.length; index += 1) {
      const job = jobs[index]
      try {
        const localPath = await downloadRemoteToLocal(job.url)
        job.replace(localPath)
      } catch {
        // 单个媒体文件下载失败时保留原链接，不阻断整体离线包
      }
      const finished = index + 1
      syncProgress.value[familyId] = Math.round((finished / jobs.length) * 100)
      onProgress?.(finished, jobs.length)
    }

    return localizedPacket
  }

  const downloadOfflinePacket = async (familyId = currentFamilyId.value) => {
    const id = getFamilyId(familyId)
    if (!id) {
      throw new Error('请先选择家族圈')
    }
    if (isOffline.value) {
      throw new Error('当前处于断网状态，无法下载离线包')
    }

    syncStates.value[id] = 'syncing'
    syncProgress.value[id] = 0

    try {
      const packet = await get<OfflineFamilyPacket>('/api/v1/family/offline-packet', {
        family_id: id,
      })
      const localizedPacket = await localizePacketMedia(
        {
          ...packet,
          family: {
            ...packet.family,
            id: String(packet.family.id),
          },
          syncedAt: new Date().toISOString(),
        },
        id,
      )

      offlinePackets.value[id] = localizedPacket
      ancestorsByFamily.value[id] = localizedPacket.ancestors || []
      syncStates.value[id] = 'localized'
      syncProgress.value[id] = 100
      storage.setOfflinePacket(id, localizedPacket)

      return localizedPacket
    } catch (error) {
      syncStates.value[id] = 'failed'
      throw error
    }
  }

  const getSyncState = (familyId: string) => {
    const id = getFamilyId(familyId)
    if (syncStates.value[id]) {
      return syncStates.value[id]
    }

    const family = families.value.find((item) => item.id === id)
    const packet = hydrateOfflinePacket(id)
    return family ? getLocalPacketState(family, packet) : packet ? 'localized' : 'none'
  }

  const getLastSyncedAt = (familyId: string) => {
    const id = getFamilyId(familyId)
    const packet = offlinePackets.value[id] || storage.getOfflinePacket(id)
    return packet?.syncedAt || packet?.updatedAt || ''
  }

  const getAncestorById = (ancestorId: string, familyId = currentFamilyId.value) => {
    void checkinRevision.value
    const id = getFamilyId(familyId)
    if (id === currentFamilyId.value) {
      const fromCurrent = currentAncestors.value.find((ancestor) => ancestor.id === ancestorId)
      if (fromCurrent) {
        return fromCurrent
      }
    }
    hydrateOfflinePacket(id)
    const found = (ancestorsByFamily.value[id] || offlinePackets.value[id]?.ancestors || []).find(
      (ancestor) => ancestor.id === ancestorId,
    )
    return found ? mergeCheckins(found) : undefined
  }

  const submitGrave = async (payload: CreateGravePayload) => {
    const ancestor = await post<Ancestor>('/api/v1/grave', payload)
    const familyId = payload.familyId
    const normalized = {
      ...ancestor,
      id: String(ancestor.id),
      familyId: String(ancestor.familyId || familyId),
    }
    ancestorsByFamily.value[familyId] = [
      normalized,
      ...(ancestorsByFamily.value[familyId] || []).filter((item) => item.id !== normalized.id),
    ]
    if (offlinePackets.value[familyId]) {
      syncStates.value[familyId] = 'stale'
    }
    return normalized
  }

  const updateGrave = async (payload: UpdateGravePayload) => {
    const ancestor = await post<Ancestor>('/api/v1/grave/update', payload)
    const familyId = payload.familyId
    const normalized = {
      ...ancestor,
      id: String(ancestor.id),
      familyId: String(ancestor.familyId || familyId),
    }
    ancestorsByFamily.value[familyId] = (ancestorsByFamily.value[familyId] || []).map((item) =>
      item.id === normalized.id ? normalized : item,
    )
    if (offlinePackets.value[familyId]) {
      offlinePackets.value[familyId] = {
        ...offlinePackets.value[familyId],
        ancestors: (offlinePackets.value[familyId].ancestors || []).map((item) =>
          item.id === normalized.id ? normalized : item,
        ),
      }
      storage.setOfflinePacket(familyId, offlinePackets.value[familyId])
      syncStates.value[familyId] = 'stale'
    }
    return normalized
  }

  const deleteGrave = async (ancestorId: string, familyId = currentFamilyId.value) => {
    const id = getFamilyId(familyId)
    await post('/api/v1/grave/delete', {
      ancestorId,
      familyId: id,
    })

    ancestorsByFamily.value[id] = (ancestorsByFamily.value[id] || []).filter(
      (item) => item.id !== ancestorId,
    )
    if (offlinePackets.value[id]) {
      offlinePackets.value[id] = {
        ...offlinePackets.value[id],
        ancestors: (offlinePackets.value[id].ancestors || []).filter(
          (item) => item.id !== ancestorId,
        ),
      }
      storage.setOfflinePacket(id, offlinePackets.value[id])
    }
    if (currentAncestorId.value === ancestorId) {
      setCurrentAncestor('')
    }
  }

  const addCheckin = async (payload: CreateCheckinPayload, userName?: string) => {
    let saved: GraveCheckin | undefined

    if (!isOffline.value) {
      saved = await post<GraveCheckin>('/api/v1/grave/checkin', payload, {
        hideErrorToast: true,
      }).catch(() => undefined)
    }

    if (saved) {
      const list = ancestorsByFamily.value[payload.familyId] || []
      ancestorsByFamily.value[payload.familyId] = list.map((item) =>
        item.id === payload.ancestorId
          ? {
              ...item,
              checkins: [saved as GraveCheckin, ...(item.checkins || [])],
            }
          : item,
      )
      checkinRevision.value += 1
      return saved
    }

    // 断网或旧版后端兼容：先落本地祭扫记录
    const localRecord: GraveCheckin = {
      id: `local_${Date.now()}`,
      userName: userName || '家人',
      createdAt: new Date().toISOString(),
      distanceMeter: payload.distanceMeter,
      note: payload.note?.trim() || '前来祭扫，寄托思念',
      localOnly: true,
    }
    const existing = storage.getLocalCheckins(payload.ancestorId)
    storage.setLocalCheckins(payload.ancestorId, [localRecord, ...existing])
    checkinRevision.value += 1
    return localRecord
  }

  return {
    networkType,
    isOffline,
    families,
    ancestorsByFamily,
    currentFamilyId,
    currentAncestorId,
    editingAncestorId,
    currentFamily,
    currentAncestors,
    currentAncestor,
    offlinePackets,
    syncStates,
    syncProgress,
    setNetworkType,
    setCurrentFamily,
    setCurrentAncestor,
    setEditingAncestor,
    clearEditingAncestor,
    hydrateOfflinePacket,
    fetchFamilies,
    fetchAncestors,
    createFamily,
    joinFamily,
    downloadOfflinePacket,
    getSyncState,
    getLastSyncedAt,
    getAncestorById,
    submitGrave,
    updateGrave,
    deleteGrave,
    addCheckin,
  }
})
