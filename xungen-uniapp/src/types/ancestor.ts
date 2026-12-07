export type NetworkType =
  | 'wifi'
  | '2g'
  | '3g'
  | '4g'
  | '5g'
  | 'ethernet'
  | 'none'
  | 'unknown'

export type OfflineSyncState = 'none' | 'syncing' | 'localized' | 'stale' | 'failed'

export type FamilyRole = 'admin' | 'member'

export interface UserProfile {
  id?: number | string
  username?: string
  nickname?: string
  avatar?: string
  openid?: string
  token?: string
  role?: 'admin' | 'user' | string
}

export interface Family {
  id: string
  name: string
  inviteCode: string
  role: FamilyRole
  memberCount?: number
  updatedAt?: string
  cloudVersion?: string
}

export interface FamilyMember {
  userId: number
  username?: string
  nickname: string
  avatar?: string
  role: FamilyRole
  joinedAt?: string
}

export interface GeoPoint {
  latitude: number
  longitude: number
  altitude?: number
  accuracy?: number
  timestamp?: number
}

export interface GraveMedia {
  images: string[]
  voice?: string
}

export interface GraveInfo {
  latitude: number
  longitude: number
  altitude?: number
  accuracy?: number
  address?: string
  lockedAt?: string
}

export interface GraveCheckin {
  id: string
  userName?: string
  createdAt: string
  distanceMeter?: number
  note?: string
  localOnly?: boolean
}

export interface Ancestor {
  id: string
  familyId: string
  name: string
  lifeSummary: string
  birthYear?: string
  deathYear?: string
  grave?: GraveInfo
  media?: GraveMedia
  checkins?: GraveCheckin[]
  updatedAt?: string
}

export interface OfflineFamilyPacket {
  family: Family
  ancestors: Ancestor[]
  media?: GraveMedia
  version?: string
  updatedAt?: string
  syncedAt?: string
}

export interface CreateGravePayload {
  clientRequestId?: string
  familyId: string
  ancestorName: string
  lifeSummary: string
  birthYear?: string
  deathYear?: string
  grave: GraveInfo
  media: GraveMedia
}

export interface UpdateGravePayload {
  ancestorId: string
  familyId: string
  ancestorName: string
  lifeSummary: string
  birthYear?: string
  deathYear?: string
  grave: GraveInfo
  media: GraveMedia
}

export interface CreateCheckinPayload {
  ancestorId: string
  familyId: string
  distanceMeter?: number
  note?: string
}

export interface OssSignResult {
  uploadUrl: string
  fileUrl?: string
  resourceUrl?: string
  headers?: Record<string, string>
  formData?: Record<string, string>
}
