<template>
  <view class="xg-page family-page" :class="{ 'care-mode': uiStore.careMode }">
    <view class="page-header">
      <text class="page-title">家族圈</text>
      <text class="page-desc">与亲友共享先辈档案与墓地位置，一起守护家族记忆。</text>
    </view>

    <view v-if="!isLogined" class="xg-card center-card">
      <text class="card-title">登录后管理家族圈</text>
      <text class="card-hint">微信登录后可创建专属家族圈，或凭邀请码加入家人建好的祠堂。</text>
      <button class="xg-btn-primary mt-16" @click="toLogin">前往登录</button>
    </view>

    <template v-else>
      <!-- 已有家族时：把最常用的当前家族与成员放首位 -->
      <template v-if="currentFamily">
        <view class="xg-card family-hero">
          <view class="hero-top">
            <view class="xg-seal family-seal">{{ getFamilySeal(currentFamily.name) }}</view>
            <view class="hero-info">
              <text class="family-name">{{ currentFamily.name }}</text>
              <text class="family-meta">
                {{ currentFamily.memberCount || familyMembers.length || 1 }} 位家人 ·
                {{ currentFamily.role === 'admin' ? '族长（管理员）' : '家族成员' }}
              </text>
            </view>
          </view>

          <view class="invite-box">
            <view class="invite-left">
              <text class="invite-label">6 位家族邀请码</text>
              <text class="invite-code">{{ formattedInviteCode }}</text>
            </view>
            <button class="copy-btn" :disabled="!currentFamily.inviteCode" @click="copyInviteCode">
              复制
            </button>
          </view>

          <button
            class="xg-btn-primary share-btn"
            open-type="share"
            :disabled="!currentFamily.inviteCode"
            @click="shareTip"
          >
            微信邀请家人加入
          </button>
        </view>

        <!-- 家族成员列表 -->
        <view class="xg-card">
          <view class="section-head">
            <text class="card-title">家族成员</text>
            <text class="count-text">{{ loadingMembers ? '加载中...' : `${familyMembers.length} 人` }}</text>
          </view>

          <view v-if="!familyMembers.length" class="empty-members">
            <text>{{ loadingMembers ? '正在加载家族成员...' : '暂无成员记录' }}</text>
          </view>

          <view v-else class="member-list">
            <view v-for="member in familyMembers" :key="member.userId" class="member-row">
              <image
                v-if="member.avatar"
                class="member-avatar"
                :src="member.avatar"
                mode="aspectFill"
              />
              <view v-else class="member-avatar placeholder">
                {{ getMemberInitial(member) }}
              </view>

              <view class="member-info">
                <text class="member-name">
                  {{ member.nickname || member.username || `家人 ${member.userId}` }}
                </text>
                <text class="member-role" :class="{ admin: member.role === 'admin' }">
                  {{ member.role === 'admin' ? '管理员' : '家人' }}
                </text>
              </view>

              <button
                v-if="canManageMembers && member.role !== 'admin'"
                class="remove-btn"
                @click="removeMember(member)"
              >
                移除
              </button>
            </view>
          </view>
        </view>

        <!-- 多个家族时展示切换列表 -->
        <view v-if="familyStore.families.length > 1" class="xg-card">
          <text class="card-title">切换家族圈</text>
          <view class="switch-list">
            <view
              v-for="family in familyStore.families"
              :key="family.id"
              class="switch-item"
              :class="{ active: family.id === familyStore.currentFamilyId }"
              @click="selectFamily(family.id)"
            >
              <view class="switch-main">
                <text class="switch-name">{{ family.name }}</text>
                <text class="switch-meta">
                  邀请码 {{ family.inviteCode || '--' }} ·
                  {{ family.role === 'admin' ? '管理员' : '成员' }}
                </text>
              </view>
              <text class="switch-check">
                {{ family.id === familyStore.currentFamilyId ? '当前' : '切换' }}
              </text>
            </view>
          </view>
        </view>
      </template>

      <!-- 创建或加入家族（统一选项卡，清爽不冗长） -->
      <view class="xg-card action-card">
        <view class="tab-switch">
          <view
            class="tab-item"
            :class="{ active: actionTab === 'create' }"
            @click="actionTab = 'create'"
          >
            创建新家族
          </view>
          <view
            class="tab-item"
            :class="{ active: actionTab === 'join' }"
            @click="actionTab = 'join'"
          >
            邀请码加入
          </view>
        </view>

        <view v-if="actionTab === 'create'" class="tab-panel">
          <text class="field-label">为家族圈起个名字</text>
          <input
            v-model="familyName"
            class="xg-input"
            placeholder="例如：湘潭沈氏家族、外婆家"
          />
          <button
            class="xg-btn-primary mt-14"
            :loading="creating"
            @click="createFamily"
          >
            创建家族圈
          </button>
        </view>

        <view v-else class="tab-panel">
          <text class="field-label">输入家人分享的 6 位邀请码</text>
          <input
            v-model="inviteCode"
            class="xg-input code-input"
            :maxlength="6"
            placeholder="例如 A8F3D2"
          />
          <button
            class="xg-btn-primary mt-14"
            :loading="joining"
            @click="joinFamily"
          >
            加入家族圈
          </button>
        </view>
      </view>
    </template>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad, onShareAppMessage, onShow } from '@dcloudio/uni-app'
import { useFamilyStore } from '@/store/family'
import { useUiStore } from '@/store/ui'
import { useUserStore } from '@/store/user'
import { get, post } from '@/utils/request'
import type { FamilyMember } from '@/types/ancestor'

const userStore = useUserStore()
const familyStore = useFamilyStore()
const uiStore = useUiStore()

const actionTab = ref<'create' | 'join'>('create')
const familyName = ref('')
const inviteCode = ref('')
const creating = ref(false)
const joining = ref(false)
const shouldAutoJoin = ref(false)
const loadingMembers = ref(false)
const familyMembers = ref<FamilyMember[]>([])

const isLogined = computed(() => userStore.isLogined)
const currentFamily = computed(() => familyStore.currentFamily)
const canManageMembers = computed(() => currentFamily.value?.role === 'admin')

const formattedInviteCode = computed(() => {
  const code = (currentFamily.value?.inviteCode || '').trim()
  if (code.length === 6) {
    return `${code.slice(0, 3)} ${code.slice(3)}`
  }
  return code || '--'
})

onLoad((options) => {
  if (options?.family_id) {
    familyStore.setCurrentFamily(String(options.family_id))
  }
  if (options?.invite_code) {
    inviteCode.value = String(options.invite_code).toUpperCase()
    actionTab.value = 'join'
    shouldAutoJoin.value = true
  }
})

onShow(async () => {
  if (isLogined.value) {
    await familyStore.fetchFamilies()
    if (shouldAutoJoin.value && inviteCode.value) {
      shouldAutoJoin.value = false
      await joinFamily()
    }
    await fetchMembers()
  }
})

onShareAppMessage(() => {
  const family = currentFamily.value
  return {
    title: family?.inviteCode
      ? `邀请你加入「${family.name}」共同守护家族记忆，邀请码 ${family.inviteCode}`
      : '邀请你加入我的家族圈',
    path: family
      ? `/pages/family/manager?family_id=${family.id}&invite_code=${family.inviteCode}`
      : '/pages/family/manager',
  }
})

const getFamilySeal = (name?: string) => {
  const clean = (name || '').trim()
  return clean ? clean.slice(0, 1) : '家'
}

const getMemberInitial = (member: FamilyMember) => {
  const label = (member.nickname || member.username || '家').trim()
  return label.slice(0, 1)
}

const copyInviteCode = () => {
  const code = currentFamily.value?.inviteCode
  if (!code) {
    return
  }
  uni.setClipboardData({
    data: code,
    success() {
      uni.showToast({
        title: `邀请码 ${code} 已复制`,
        icon: 'success',
      })
    },
  })
}

const createFamily = async () => {
  const name = familyName.value.trim()
  if (!name) {
    uni.showToast({
      title: '请先输入家族名称',
      icon: 'none',
    })
    return
  }

  creating.value = true
  try {
    await familyStore.createFamily(name)
    await fetchMembers()
    familyName.value = ''
    uni.showToast({
      title: '家族圈已创建',
      icon: 'success',
    })
  } catch (error: any) {
    uni.showToast({
      title: error?.message || '创建失败，请稍后重试',
      icon: 'none',
    })
  } finally {
    creating.value = false
  }
}

const joinFamily = async () => {
  const code = inviteCode.value.replace(/\s+/g, '').toUpperCase()
  if (!/^[A-Z0-9]{6}$/.test(code)) {
    uni.showToast({
      title: '请输入完整的 6 位邀请码',
      icon: 'none',
    })
    return
  }

  joining.value = true
  try {
    await familyStore.joinFamily(code)
    await fetchMembers()
    inviteCode.value = ''
    uni.showToast({
      title: '已加入家族圈',
      icon: 'success',
    })
  } catch (error: any) {
    uni.showToast({
      title: error?.message || '邀请码无效或加入失败',
      icon: 'none',
    })
  } finally {
    joining.value = false
  }
}

const selectFamily = async (familyId: string) => {
  familyStore.setCurrentFamily(familyId)
  await fetchMembers()
  uni.showToast({
    title: '已切换当前家族',
    icon: 'none',
  })
}

const fetchMembers = async () => {
  if (!currentFamily.value || familyStore.isOffline) {
    familyMembers.value = []
    return
  }
  loadingMembers.value = true
  try {
    familyMembers.value = await get<FamilyMember[]>(
      '/api/v1/family/members',
      {
        family_id: currentFamily.value.id,
      },
      { hideErrorToast: true },
    )
  } catch {
    familyMembers.value = []
  } finally {
    loadingMembers.value = false
  }
}

const removeMember = async (member: FamilyMember) => {
  if (!currentFamily.value || member.role === 'admin') {
    return
  }
  const confirmed = await new Promise<boolean>((resolve) => {
    uni.showModal({
      title: '移除家族成员',
      content: `确认将「${member.nickname || member.username || member.userId}」移出当前家族圈吗？`,
      confirmColor: '#A93F2E',
      confirmText: '确认移除',
      success(result) {
        resolve(result.confirm)
      },
      fail() {
        resolve(false)
      },
    })
  })
  if (!confirmed) {
    return
  }

  try {
    await post('/api/v1/family/member/remove', {
      familyId: currentFamily.value.id,
      userId: member.userId,
    })
    await familyStore.fetchFamilies()
    await fetchMembers()
    uni.showToast({
      title: '已移除该成员',
      icon: 'success',
    })
  } catch (error: any) {
    uni.showToast({
      title: error?.message || '移除失败',
      icon: 'none',
    })
  }
}

const shareTip = () => {
  if (!currentFamily.value?.inviteCode) {
    uni.showToast({
      title: '当前家族暂无邀请码',
      icon: 'none',
    })
  }
}

const toLogin = () => {
  uni.navigateTo({
    url: '/pages/auth/login',
  })
}
</script>

<style lang="scss" scoped>
.family-page {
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
}

.page-desc {
  margin-top: 6px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-sm);
  line-height: 1.6;
}

.center-card {
  padding: 26px 20px;
  text-align: center;
}

.card-title {
  display: block;
  color: var(--xg-ink);
  font-size: var(--xg-fs-md);
  font-weight: 700;
}

.card-hint {
  display: block;
  margin-top: 8px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-sm);
  line-height: 1.65;
}

.mt-14 {
  margin-top: 14px;
}

.mt-16 {
  margin-top: 16px;
}

/* 当前家族主卡 */
.hero-top {
  display: flex;
  align-items: center;
  gap: 14px;
}

.family-seal {
  flex: 0 0 50px;
  width: 50px;
  height: 50px;
  font-size: 24px;
  border-radius: 12px;
}

.hero-info {
  flex: 1;
  min-width: 0;
}

.family-name,
.family-meta {
  display: block;
}

.family-name {
  overflow: hidden;
  color: var(--xg-ink);
  font-size: var(--xg-fs-lg);
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.family-meta {
  margin-top: 4px;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
}

.invite-box {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 16px;
  padding: 14px 16px;
  background: var(--xg-surface-muted);
  border-radius: var(--xg-radius-sm);
}

.invite-label,
.invite-code {
  display: block;
}

.invite-label {
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
}

.invite-code {
  margin-top: 3px;
  color: var(--xg-seal);
  font-size: 24px;
  font-weight: 700;
  letter-spacing: 3px;
  line-height: 1.2;
}

.copy-btn {
  flex: 0 0 auto;
  height: 38px;
  margin: 0;
  padding: 0 16px;
  color: var(--xg-primary);
  font-size: var(--xg-fs-sm);
  background: var(--xg-surface);
  border: 1px solid var(--xg-border-strong);
  border-radius: 8px;
}

.share-btn {
  margin-top: 12px;
}

/* 成员列表 */
.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.count-text {
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
}

.empty-members {
  margin-top: 12px;
  padding: 14px;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-sm);
  text-align: center;
  background: var(--xg-surface-muted);
  border-radius: var(--xg-radius-sm);
}

.member-list {
  display: flex;
  flex-direction: column;
  margin-top: 10px;
}

.member-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 0;
  border-bottom: 1px solid var(--xg-border);
}

.member-row:last-child {
  padding-bottom: 0;
  border-bottom: 0;
}

.member-avatar {
  flex: 0 0 42px;
  width: 42px;
  height: 42px;
  border-radius: 10px;
  background: var(--xg-surface-muted);
}

.member-avatar.placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--xg-primary);
  font-size: 17px;
  font-weight: 700;
  background: var(--xg-primary-soft);
}

.member-info {
  flex: 1;
  min-width: 0;
}

.member-name {
  display: block;
  overflow: hidden;
  color: var(--xg-ink);
  font-size: var(--xg-fs-base);
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.member-role {
  display: inline-block;
  margin-top: 3px;
  padding: 1px 8px;
  color: var(--xg-ink-3);
  font-size: 12px;
  background: var(--xg-surface-muted);
  border-radius: 999px;
}

.member-role.admin {
  color: var(--xg-primary);
  background: var(--xg-primary-soft);
}

.remove-btn {
  flex: 0 0 auto;
  height: 34px;
  margin: 0;
  padding: 0 12px;
  color: var(--xg-seal);
  font-size: var(--xg-fs-xs);
  background: var(--xg-seal-soft);
  border-radius: 8px;
}

/* 切换家族 */
.switch-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-top: 12px;
}

.switch-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 14px;
  background: var(--xg-surface-muted);
  border: 1.5px solid transparent;
  border-radius: var(--xg-radius-sm);
}

.switch-item.active {
  background: var(--xg-surface-tint);
  border-color: var(--xg-primary);
}

.switch-main {
  flex: 1;
  min-width: 0;
}

.switch-name,
.switch-meta {
  display: block;
}

.switch-name {
  overflow: hidden;
  color: var(--xg-ink);
  font-size: var(--xg-fs-base);
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.switch-meta {
  margin-top: 3px;
  color: var(--xg-ink-3);
  font-size: var(--xg-fs-xs);
}

.switch-check {
  flex: 0 0 auto;
  color: var(--xg-primary);
  font-size: var(--xg-fs-xs);
  font-weight: 700;
}

/* 创建与加入选项卡 */
.tab-switch {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px;
  padding: 4px;
  background: var(--xg-surface-muted);
  border-radius: var(--xg-radius-sm);
}

.tab-item {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 40px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-sm);
  font-weight: 600;
  border-radius: 8px;
}

.tab-item.active {
  color: var(--xg-white);
  background: var(--xg-primary);
}

.tab-panel {
  margin-top: 16px;
}

.field-label {
  display: block;
  margin-bottom: 8px;
  color: var(--xg-ink-2);
  font-size: var(--xg-fs-sm);
  font-weight: 600;
}

.code-input {
  font-size: 20px;
  font-weight: 700;
  letter-spacing: 4px;
  text-align: center;
}
</style>
