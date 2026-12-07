import type { NetworkType, OfflineFamilyPacket, UserProfile } from '@/types/ancestor'

export const STORAGE_KEYS = {
  USER_TOKEN: 'USER_TOKEN',
  USER_INFO: 'USER_INFO',
  NETWORK_TYPE: 'NETWORK_TYPE',
  CURRENT_FAMILY_ID: 'CURRENT_FAMILY_ID',
  CURRENT_ANCESTOR_ID: 'CURRENT_ANCESTOR_ID',
  API_BASE_URL: 'API_BASE_URL',
  offlineFamilyData: (familyId: string) => `OFFLINE_FAMILY_DATA_${familyId}`,
}

export const storage = {
  get<T>(key: string, fallback?: T): T | undefined {
    const value = uni.getStorageSync(key)
    if (value === '' || value === null || value === undefined) {
      return fallback
    }
    return value as T
  },

  set<T>(key: string, value: T) {
    uni.setStorageSync(key, value)
  },

  remove(key: string) {
    uni.removeStorageSync(key)
  },

  getToken() {
    return storage.get<string>(STORAGE_KEYS.USER_TOKEN, '') || ''
  },

  setToken(token: string) {
    storage.set(STORAGE_KEYS.USER_TOKEN, token)
  },

  getUser() {
    return storage.get<UserProfile>(STORAGE_KEYS.USER_INFO)
  },

  setUser(user: UserProfile) {
    storage.set(STORAGE_KEYS.USER_INFO, user)
  },

  clearAuth() {
    storage.remove(STORAGE_KEYS.USER_TOKEN)
    storage.remove(STORAGE_KEYS.USER_INFO)
  },

  clearFamilySelection() {
    storage.remove(STORAGE_KEYS.CURRENT_FAMILY_ID)
    storage.remove(STORAGE_KEYS.CURRENT_ANCESTOR_ID)
  },

  getApiBaseUrl() {
    return storage.get<string>(STORAGE_KEYS.API_BASE_URL, '') || ''
  },

  setApiBaseUrl(baseUrl: string) {
    storage.set(STORAGE_KEYS.API_BASE_URL, baseUrl)
  },

  getNetworkType() {
    return storage.get<NetworkType>(STORAGE_KEYS.NETWORK_TYPE, 'unknown') || 'unknown'
  },

  setNetworkType(type: NetworkType) {
    storage.set(STORAGE_KEYS.NETWORK_TYPE, type)
  },

  getCurrentFamilyId() {
    return storage.get<string>(STORAGE_KEYS.CURRENT_FAMILY_ID, '') || ''
  },

  setCurrentFamilyId(familyId: string) {
    storage.set(STORAGE_KEYS.CURRENT_FAMILY_ID, familyId)
  },

  getCurrentAncestorId() {
    return storage.get<string>(STORAGE_KEYS.CURRENT_ANCESTOR_ID, '') || ''
  },

  setCurrentAncestorId(ancestorId: string) {
    storage.set(STORAGE_KEYS.CURRENT_ANCESTOR_ID, ancestorId)
  },

  getOfflinePacket(familyId: string) {
    return storage.get<OfflineFamilyPacket>(STORAGE_KEYS.offlineFamilyData(familyId))
  },

  setOfflinePacket(familyId: string, packet: OfflineFamilyPacket) {
    storage.set(STORAGE_KEYS.offlineFamilyData(familyId), packet)
  },
}
