<template>
  <view class="page">
    <view class="header">
      <text class="eyebrow">家族圈共建</text>
      <text class="title">让家人一起补全祖先的位置</text>
      <text class="desc">每个家族圈拥有独立 6 位邀请码，可邀请晚辈共同录入、校对和下载离线包。</text>
    </view>

    <view v-if="!isLogined" class="panel center">
      <text class="panel-title">登录后管理家族圈</text>
      <button class="primary-button" @click="toLogin">微信登录</button>
    </view>

    <template v-else>
      <view class="panel">
        <text class="panel-title">创建我的家族</text>
        <input v-model="familyName" class="input" placeholder="例如：湘潭沈氏家族" />
        <button class="primary-button" :loading="creating" @click="createFamily">创建家族圈</button>
      </view>

      <view class="panel">
        <text class="panel-title">输入邀请码加入家族</text>
        <input
          v-model="inviteCode"
          class="input code-input"
          :maxlength="6"
          placeholder="A8F3D2"
        />
        <button class="secondary-button" :loading="joining" @click="joinFamily">加入家族</button>
      </view>

      <view v-if="currentFamily" class="panel family-card">
        <view class="family-card-head">
          <view>
            <text class="family-name">{{ currentFamily.name }}</text>
            <text class="family-meta">
              {{ currentFamily.memberCount || 1 }} 位成员 ·
              {{ currentFamily.role === 'admin' ? '管理员' : '成员' }}
            </text>
          </view>
          <text class="invite-code">{{ currentFamily.inviteCode || '--' }}</text>
        </view>

        <button
          class="share-button"
          open-type="share"
          :disabled="!currentFamily.inviteCode"
          @click="shareTip"
        >
          邀请家人
        </button>
      </view>

      <view v-if="currentFamily" class="panel">
        <view class="panel-head">
          <text class="panel-title">家族成员</text>
          <text class="member-count">{{ loadingMembers ? '加载中' : `${familyMembers.length} 人` }}</text>
        </view>
        <view v-if="!familyMembers.length" class="empty-members">
          <text>{{ loadingMembers ? '正在加载成员...' : '暂无成员数据' }}</text>
        </view>
        <view v-for="member in familyMembers" :key="member.userId" class="member-item">
          <view class="member-main">
            <text class="member-name">{{ member.nickname || member.username || `用户 ${member.userId}` }}</text>
            <text class="member-meta">
              {{ member.role === 'admin' ? '管理员' : '成员' }} · ID {{ member.userId }}
            </text>
          </view>
          <button
            v-if="canManageMembers && member.role !== 'admin'"
            class="remove-member-button"
            @click="removeMember(member)"
          >
            移除
          </button>
        </view>
      </view>

      <view class="family-list">
        <text class="list-title">我的家族圈</text>
        <view
          v-for="family in familyStore.families"
          :key="family.id"
          class="family-item"
          :class="{ active: family.id === familyStore.currentFamilyId }"
          @click="selectFamily(family.id)"
        >
          <view>
            <text class="family-item-name">{{ family.name }}</text>
            <text class="family-item-code">邀请码 {{ family.inviteCode || '--' }}</text>
          </view>
          <text class="family-item-role">{{ family.role === 'admin' ? '管理' : '成员' }}</text>
        </view>
      </view>
    </template>
  </view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { onLoad, onShareAppMessage, onShow } from '@dcloudio/uni-app'
import { useFamilyStore } from '@/store/family'
import { useUserStore } from '@/store/user'
import { get, post } from '@/utils/request'
import type { FamilyMember } from '@/types/ancestor'

const userStore = useUserStore()
const familyStore = useFamilyStore()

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

onLoad((options) => {
  if (options?.family_id) {
    familyStore.setCurrentFamily(String(options.family_id))
  }
  if (options?.invite_code) {
    inviteCode.value = String(options.invite_code).toUpperCase()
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
      ? `邀请你加入「${family.name}」，邀请码 ${family.inviteCode}`
      : '邀请你加入我的家族圈',
    path: family
      ? `/pages/family/manager?family_id=${family.id}&invite_code=${family.inviteCode}`
      : '/pages/family/manager',
  }
})

const createFamily = async () => {
  const name = familyName.value.trim()
  if (!name) {
    uni.showToast({
      title: '请输入家族名称',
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
      title: error?.message || '创建失败',
      icon: 'none',
    })
  } finally {
    creating.value = false
  }
}

const joinFamily = async () => {
  const code = inviteCode.value.trim().toUpperCase()
  if (!/^[A-Z0-9]{6}$/.test(code)) {
    uni.showToast({
      title: '请输入 6 位邀请码',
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
      title: error?.message || '加入失败',
      icon: 'none',
    })
  } finally {
    joining.value = false
  }
}

const selectFamily = async (familyId: string) => {
  familyStore.setCurrentFamily(familyId)
  await fetchMembers()
}

const fetchMembers = async () => {
  if (!currentFamily.value) {
    familyMembers.value = []
    return
  }
  loadingMembers.value = true
  try {
    familyMembers.value = await get<FamilyMember[]>('/api/v1/family/members', {
      family_id: currentFamily.value.id,
    })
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
      title: '移除成员',
      content: `确认将 ${member.nickname || member.username || member.userId} 移出当前家族圈？`,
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
      title: '成员已移除',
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
.page {
  min-height: 100vh;
  padding: 18px 16px 28px;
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
.family-name,
.family-meta,
.list-title,
.family-item-name,
.family-item-code {
  display: block;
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

.panel.center {
  text-align: center;
}

.panel-title {
  color: #38281e;
  font-size: 16px;
  font-weight: 800;
}

.input {
  width: 100%;
  height: 44px;
  margin-top: 14px;
  padding: 0 12px;
  color: #35261d;
  font-size: 14px;
  background: #f7eddc;
  border-radius: 8px;
  box-sizing: border-box;
}

.code-input {
  font-size: 20px;
  font-weight: 800;
  letter-spacing: 0;
  text-align: center;
}

.primary-button,
.secondary-button,
.share-button {
  width: 100%;
  height: 44px;
  margin-top: 14px;
  border-radius: 8px;
  font-size: 14px;
}

.primary-button,
.share-button {
  color: #fff8ed;
  background: #7a5635;
}

.secondary-button {
  color: #7a5635;
  background: #efe0c6;
}

.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.member-count {
  flex: 0 0 auto;
  color: #927e69;
  font-size: 12px;
}

.empty-members {
  margin-top: 12px;
  padding: 14px;
  color: #927e69;
  font-size: 13px;
  text-align: center;
  background: #f7eddc;
  border-radius: 8px;
}

.member-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 10px;
  padding: 12px;
  background: #f7eddc;
  border-radius: 8px;
}

.member-main {
  flex: 1;
  min-width: 0;
}

.member-name,
.member-meta {
  display: block;
}

.member-name {
  overflow: hidden;
  color: #38281e;
  font-size: 14px;
  font-weight: 800;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.member-meta {
  margin-top: 4px;
  color: #927e69;
  font-size: 12px;
}

.remove-member-button {
  flex: 0 0 58px;
  height: 32px;
  margin: 0;
  color: #8e3d24;
  font-size: 12px;
  background: #fffaf2;
  border: 1px solid rgba(142, 61, 36, 0.2);
  border-radius: 8px;
}

.family-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
}

.family-card-head > view {
  flex: 1;
  min-width: 0;
}

.family-name {
  overflow: hidden;
  color: #2f241d;
  font-size: 18px;
  font-weight: 800;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.family-meta {
  margin-top: 6px;
  color: #8d7b68;
  font-size: 12px;
  line-height: 1.5;
}

.invite-code {
  flex: 0 0 auto;
  max-width: 116px;
  padding: 8px 10px;
  overflow: hidden;
  color: #8e3d24;
  font-size: 17px;
  font-weight: 800;
  line-height: 1.2;
  text-align: center;
  text-overflow: ellipsis;
  white-space: nowrap;
  background: #f7eddc;
  border-radius: 8px;
}

.family-list {
  margin-top: 20px;
}

.list-title {
  color: #30241c;
  font-size: 17px;
  font-weight: 800;
}

.family-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  margin-top: 10px;
  padding: 14px;
  background: #fffaf2;
  border: 1px solid transparent;
  border-radius: 8px;
}

.family-item > view {
  flex: 1;
  min-width: 0;
}

.family-item.active {
  border-color: rgba(122, 86, 53, 0.38);
}

.family-item-name {
  overflow: hidden;
  color: #38281e;
  font-size: 15px;
  font-weight: 800;
  line-height: 1.35;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.family-item-code {
  margin-top: 5px;
  overflow: hidden;
  color: #927e69;
  font-size: 12px;
  line-height: 1.45;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.family-item-role {
  flex: 0 0 auto;
  color: #7a5635;
  font-size: 12px;
  line-height: 1.4;
  white-space: nowrap;
}
</style>
