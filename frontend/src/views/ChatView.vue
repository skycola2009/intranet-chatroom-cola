<template>
  <el-container class="chat-layout">
    <!-- 侧栏：实色 #0a0a0a -->
    <el-aside width="272px" class="sidebar">
      <div class="sidebar-header">
        <div class="me-row">
          <div class="me-avatar" title="我的资料" @click="openProfile">
            <UserAvatar :src="auth.user?.avatar" :name="auth.user?.nickname || auth.user?.username" :size="38" />
          </div>
          <div class="me-info">
            <span class="me-name">{{ auth.user?.nickname || auth.user?.username }}</span>
            <span class="me-status" :class="{ online: chat.connected }">
              <span class="dot" :class="{ online: chat.connected }"></span>
              {{ chat.connected ? '在线' : '重连中' }}
            </span>
          </div>
        </div>
        <div class="header-actions">
          <el-button v-if="isAdmin" size="small" text @click="router.push({ name: 'admin' })" title="后台">
            <Shield :size="16" :stroke-width="1.5" />
          </el-button>
          <el-popover placement="bottom-end" :width="320" trigger="click">
            <template #reference>
              <el-badge :value="chat.unread" :hidden="chat.unread === 0" class="notif-badge">
                <el-button size="small" text title="通知"><Bell :size="16" :stroke-width="1.5" /></el-button>
              </el-badge>
            </template>
            <div class="notif-header">
              <span>通知</span>
              <el-button size="small" text @click="chat.markAllRead()">全部已读</el-button>
            </div>
            <div v-for="n in chat.notifications" :key="n.id" class="notif-item" @click="chat.markRead(n.id)">
              <div class="notif-title">{{ n.title }}</div>
              <div class="notif-content">{{ n.content }}</div>
              <div class="notif-time">{{ formatTime(n.createdAt) }}</div>
            </div>
            <el-empty v-if="!chat.notifications.length" :image-size="40" description="暂无通知" />
          </el-popover>
          <el-button size="small" text title="退出" @click="onLogout"><LogOut :size="16" :stroke-width="1.5" /></el-button>
        </div>
      </div>

      <el-tabs v-model="activeTab" class="sidebar-tabs">
        <el-tab-pane label="好友" name="friends">
          <div class="section">
            <div class="section-title">
              <span>好友申请</span>
              <span v-if="chat.requests.length" class="count-badge">{{ chat.requests.length }}</span>
            </div>
            <div v-for="r in chat.requests" :key="r.id" class="request-item">
              <span class="req-name">{{ r.fromUser?.nickname || r.fromUser?.username }}</span>
              <el-button size="small" type="primary" @click="chat.acceptFriend(r.id)">同意</el-button>
              <el-button size="small" @click="chat.rejectFriend(r.id)">拒绝</el-button>
            </div>
            <el-empty v-if="!chat.requests.length" :image-size="40" description="暂无申请" />
          </div>

          <div class="section">
            <div class="section-title">
              <span>好友</span>
              <el-button size="small" text @click="openAddDialog"><Plus :size="14" :stroke-width="1.5" /></el-button>
            </div>
            <div
              v-for="f in chat.friends"
              :key="f.id"
              class="list-item"
              :class="{ active: f.id === chat.selectedFriendId }"
              @click="onSelectFriend(f.id)"
            >
              <div class="list-avatar">
                <UserAvatar :src="f.avatar" :name="f.nickname || f.username" :size="28" />
                <span class="dot" :class="{ online: chat.onlineIds.has(f.id) }"></span>
              </div>
              <span class="name">{{ f.nickname || f.username }}</span>
            </div>
            <el-empty v-if="!chat.friends.length" :image-size="40" description="暂无好友" />
          </div>
        </el-tab-pane>

        <el-tab-pane label="群组" name="groups">
          <div class="section">
            <div class="section-title">
              <span>我的群组</span>
              <span class="group-actions">
                <el-button size="small" text @click="createGroupDialog = true">建群</el-button>
                <el-button size="small" text @click="openJoinGroup">加群</el-button>
              </span>
            </div>
            <div
              v-for="g in chat.groups"
              :key="g.id"
              class="list-item"
              :class="{ active: g.id === chat.selectedGroupId }"
              @click="onSelectGroup(g.id)"
            >
              <Users :size="16" :stroke-width="1.5" class="list-icon" />
              <span class="name">{{ g.name }}</span>
            </div>
            <el-empty v-if="!chat.groups.length" :image-size="40" description="暂无群组" />
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-aside>

    <el-main class="chat-main">
      <!-- 私聊 -->
      <template v-if="chat.selectedFriend">
        <div class="chat-header">
          <div class="room-title">
            <div class="list-avatar">
              <UserAvatar :src="chat.selectedFriend.avatar" :name="chat.selectedFriend.nickname || chat.selectedFriend.username" :size="30" />
              <span class="dot" :class="{ online: chat.onlineIds.has(chat.selectedFriend.id) }"></span>
            </div>
            <span class="room-name">{{ chat.selectedFriend.nickname || chat.selectedFriend.username }}</span>
          </div>
          <div class="room-actions">
            <el-button size="small" text @click="onDeleteFriend">删除好友</el-button>
          </div>
        </div>

        <div ref="msgListEl" class="messages" @scroll="onScroll">
          <div v-if="loadingHistory" class="skeleton-wrap">
            <div v-for="i in 4" :key="i" class="skeleton-row">
              <div class="skeleton-bubble" :class="{ mine: i % 2 === 0 }"></div>
            </div>
          </div>
          <template v-else>
            <div
              v-for="m in chat.messages[chat.selectedFriend.id] || []"
              :key="m.id"
              class="msg-row"
              :class="{ mine: m.senderId === auth.user?.id, recalled: m.recalled }"
            >
              <template v-if="m.recalled">
                <div class="recall-hint">{{ recallLabel(m) }} 撤回了一条消息</div>
              </template>
              <template v-else>
                <div class="msg-inner">
                  <UserAvatar :src="senderAvatar(m)" :name="senderName(m)" :size="34" class="msg-avatar" />
                  <div class="msg-body">
                    <div class="bubble">{{ m.content }}</div>
                    <div class="msg-meta">
                      <el-button v-if="canRecall(m)" size="small" text class="recall-btn" @click="doRecall(m)">撤回</el-button>
                      <span class="time">{{ formatTime(m.createdAt) }}</span>
                    </div>
                  </div>
                </div>
              </template>
            </div>
            <el-empty v-if="!(chat.messages[chat.selectedFriend.id] || []).length" :image-size="48" description="开始聊天吧" />
          </template>
        </div>

        <div class="composer">
          <div class="input-glass">
            <el-input v-model="draft" placeholder="输入消息" @keyup.enter="sendFriend" />
            <el-button type="primary" class="send-btn" @click="sendFriend">
              <Send :size="16" :stroke-width="1.8" />
              <span class="send-text">发送</span>
            </el-button>
          </div>
        </div>
      </template>

      <!-- 群聊 -->
      <template v-else-if="chat.selectedGroup">
        <div class="chat-header">
          <div class="room-title">
            <Users :size="18" :stroke-width="1.5" class="room-icon" />
            <span class="room-name">{{ chat.selectedGroup.name }}</span>
          </div>
          <div class="room-actions">
            <el-button size="small" text @click="openMembers">成员</el-button>
          </div>
        </div>

        <div ref="groupMsgEl" class="messages" @scroll="onScroll">
          <div v-if="loadingHistory" class="skeleton-wrap">
            <div v-for="i in 4" :key="i" class="skeleton-row">
              <div class="skeleton-bubble" :class="{ mine: i % 2 === 0 }"></div>
            </div>
          </div>
          <template v-else>
            <div
              v-for="m in chat.groupMessages[chat.selectedGroup.id] || []"
              :key="m.id"
              class="msg-row"
              :class="{ mine: m.senderId === auth.user?.id, recalled: m.recalled }"
            >
              <template v-if="m.recalled">
                <div class="recall-hint">{{ recallLabel(m) }} 撤回了一条消息</div>
              </template>
              <template v-else>
                <div class="msg-inner">
                  <UserAvatar :src="senderAvatar(m)" :name="senderName(m)" :size="34" class="msg-avatar" />
                  <div class="msg-body">
                    <div class="sender">{{ senderName(m) }}</div>
                    <div class="bubble">{{ m.content }}</div>
                    <div class="msg-meta">
                      <el-button v-if="canRecall(m)" size="small" text class="recall-btn" @click="doRecall(m)">撤回</el-button>
                      <span class="time">{{ formatTime(m.createdAt) }}</span>
                    </div>
                  </div>
                </div>
              </template>
            </div>
            <el-empty v-if="!(chat.groupMessages[chat.selectedGroup.id] || []).length" :image-size="48" description="开始聊天吧" />
          </template>
        </div>

        <div class="composer">
          <!-- 输入以 @ 开头时，在输入框上方显示可模糊筛选的成员气泡 -->
          <div v-if="typingMentionVisible" class="typing-mention-panel">
            <div
              v-for="m in typingMentionMatches"
              :key="m.uid"
              class="mention-item"
              @mousedown.prevent="pickTypingMention(m.uid, m.name)"
            >
              <span class="mention-at">@</span>{{ m.name }}
            </div>
          </div>
          <div class="input-glass">
            <el-popover
              v-model:visible="mentionVisible"
              placement="top-start"
              :width="220"
              trigger="manual"
              popper-class="mention-popper"
            >
              <template #reference>
                <span ref="atWrapRef" class="at-wrap">
                  <el-button class="at-btn" @click="toggleMention">@</el-button>
                </span>
              </template>
              <div class="mention-list">
                <div
                  v-for="m in memberList"
                  :key="m.uid"
                  class="mention-item"
                  @click="pickMention(m.uid, m.name)"
                >
                  <span class="mention-at">@</span>{{ m.name }}
                </div>
                <el-empty v-if="!memberList.length" :image-size="40" description="无成员" />
              </div>
            </el-popover>
            <el-input v-model="groupDraft" placeholder="输入消息，@提及成员" @keyup.enter="sendGroup" />
            <el-button type="primary" class="send-btn" @click="sendGroup">
              <Send :size="16" :stroke-width="1.8" />
              <span class="send-text">发送</span>
            </el-button>
          </div>
        </div>
      </template>

      <el-empty v-else description="选择好友或群组开始聊天" class="chat-empty" />
    </el-main>

    <!-- 添加好友 -->
    <el-dialog v-model="addDialog" title="添加好友" width="420px">
      <el-input v-model="searchKeyword" placeholder="搜索用户名或昵称" @keyup.enter="searchUsers" />
      <div class="search-results">
        <div v-for="u in searchResults" :key="u.id" class="search-item">
          <span>{{ u.nickname }}（{{ u.username }}）</span>
          <el-button size="small" type="primary" @click="addFriend(u.id)">加好友</el-button>
        </div>
        <el-empty v-if="searched && !searchResults.length" :image-size="40" description="未找到用户" />
      </div>
    </el-dialog>

    <!-- 创建群 -->
    <el-dialog v-model="createGroupDialog" title="创建群组" width="420px">
      <el-form label-position="top">
        <el-form-item label="群名称">
          <el-input v-model="groupName" placeholder="群名称" />
        </el-form-item>
        <el-form-item label="群简介">
          <el-input v-model="groupDesc" placeholder="可选" />
        </el-form-item>
        <el-button type="primary" class="dialog-submit" @click="onCreateGroup">创建</el-button>
      </el-form>
    </el-dialog>

    <!-- 加群 -->
    <el-dialog v-model="joinGroupDialog" title="加入群组" width="420px">
      <el-input v-model="groupSearchKeyword" placeholder="搜索群名称" @keyup.enter="searchGroups" />
      <div class="search-results">
        <div v-for="g in groupSearchResults" :key="g.id" class="search-item">
          <span>{{ g.name }}</span>
          <el-button size="small" type="primary" @click="joinGroup(g.id)">加入</el-button>
        </div>
        <el-empty v-if="groupSearched && !groupSearchResults.length" :image-size="40" description="未找到群组" />
      </div>
    </el-dialog>

    <!-- 群成员 -->
    <el-dialog v-model="membersDialog" title="群成员" width="440px">
      <div v-for="m in members" :key="m.userId" class="member-item">
        <span class="name">{{ m.user?.nickname || m.user?.username }}</span>
        <el-tag size="small" :type="roleTagType(m.role)">{{ roleLabel(m.role) }}</el-tag>
        <el-tag v-if="isMuted(m)" size="small" type="warning">已禁言</el-tag>
        <span class="member-actions">
          <el-button v-if="canSetAdmin(m)" size="small" text @click="toggleAdmin(m)">
            {{ m.role === 'admin' ? '取消管理' : '设管理' }}
          </el-button>
          <el-button v-if="canManage(m)" size="small" text @click="muteMember(m, 600)">禁言10分</el-button>
          <el-button v-if="canManage(m)" size="small" text @click="muteMember(m, 0)">永久禁言</el-button>
          <el-button v-if="canManage(m)" size="small" text type="danger" @click="kickMember(m)">踢出</el-button>
        </span>
      </div>
    </el-dialog>

    <!-- 我的资料 -->
    <el-dialog v-model="profileDialog" title="我的资料" width="360px">
      <div class="profile-wrap">
        <UserAvatar :src="auth.user?.avatar" :name="auth.user?.nickname || auth.user?.username" :size="88" />
        <input ref="fileInput" type="file" accept="image/*" style="display: none" @change="onAvatarFile" />
        <el-button class="avatar-upload-btn" :loading="uploading" @click="fileInput?.click()">更换头像</el-button>
        <p class="profile-tip">支持 jpg / png / gif / webp</p>
      </div>
    </el-dialog>
  </el-container>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Bell, Users, Send, Plus, LogOut, Shield } from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { useChatStore } from '@/stores/chat'
import UserAvatar from '@/components/UserAvatar.vue'
import { searchUsersApi, uploadAvatarApi } from '@/api/user'
import { searchGroupsApi, listGroupMembersApi, kickMemberApi, muteMemberApi, setGroupAdminApi } from '@/api/group'
import type { User, Group, GroupMember, Message } from '@/types'

const router = useRouter()
const auth = useAuthStore()
const chat = useChatStore()

const activeTab = ref('friends')
const draft = ref('')
const groupDraft = ref('')
const groupMentions = ref<number[]>([])
const mentionVisible = ref(false)
const atWrapRef = ref<HTMLElement | null>(null)
const msgListEl = ref<HTMLElement | null>(null)
const groupMsgEl = ref<HTMLElement | null>(null)
const loadingHistory = ref(false)

const addDialog = ref(false)
const searchKeyword = ref('')
const searchResults = ref<User[]>([])
const searched = ref(false)

const createGroupDialog = ref(false)
const groupName = ref('')
const groupDesc = ref('')

const joinGroupDialog = ref(false)
const groupSearchKeyword = ref('')
const groupSearchResults = ref<Group[]>([])
const groupSearched = ref(false)

const membersDialog = ref(false)
const members = ref<GroupMember[]>([])
const myRole = ref('')

const profileDialog = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)
const uploading = ref(false)

const memberList = computed(() => {
  const g = chat.selectedGroup
  if (!g) return [] as { uid: number; name: string }[]
  const map = chat.memberNames[g.id] || {}
  return Object.entries(map).map(([uid, name]) => ({ uid: Number(uid), name }))
})

// 输入框以 @ 开头时，取 @ 后面的文字作为筛选词
const typingMentionQuery = computed(() => {
  if (!chat.selectedGroup) return null
  const t = groupDraft.value
  return t.startsWith('@') ? t.slice(1) : null
})

const typingMentionMatches = computed(() => {
  const q = typingMentionQuery.value
  if (q === null) return []
  const needle = q.trim().toLowerCase()
  if (!needle) return memberList.value
  return memberList.value.filter((m) => m.name.toLowerCase().includes(needle))
})

const typingMentionVisible = computed(
  () => typingMentionQuery.value !== null && typingMentionMatches.value.length > 0
)

const isAdmin = computed(() => auth.user?.role === 'admin' || auth.user?.role === 'super_admin')

onMounted(async () => {
  try {
    await auth.fetchMe()
  } catch {
    // 拦截器已处理
  }
  if ('Notification' in window && Notification.permission === 'default') {
    Notification.requestPermission()
  }
  chat.connect()
  document.addEventListener('mousemove', onDocMouseMove)
  await Promise.all([chat.fetchFriends(), chat.fetchRequests(), chat.fetchGroups(), chat.fetchNotifications()])
})

onUnmounted(() => {
  document.removeEventListener('mousemove', onDocMouseMove)
})

// 平滑滚动到底部（新消息 & 切换会话）
watch(
  () => {
    const id = chat.selectedFriendId
    return id && chat.messages[id]?.length
  },
  async () => {
    await nextTick()
    scrollToBottom(msgListEl.value)
  }
)

watch(
  () => {
    const id = chat.selectedGroupId
    return id && chat.groupMessages[id]?.length
  },
  async () => {
    await nextTick()
    scrollToBottom(groupMsgEl.value)
  }
)

function scrollToBottom(el: HTMLElement | null) {
  el?.scrollTo({ top: el.scrollHeight, behavior: 'smooth' })
}

function onScroll() {
  // 预留：向上滚动分页加载历史消息
}

async function onSelectFriend(id: number) {
  loadingHistory.value = true
  try {
    await chat.selectFriend(id)
  } finally {
    loadingHistory.value = false
    await nextTick()
    scrollToBottom(msgListEl.value)
  }
}

async function onSelectGroup(id: number) {
  loadingHistory.value = true
  try {
    await chat.selectGroup(id)
  } finally {
    loadingHistory.value = false
    await nextTick()
    scrollToBottom(groupMsgEl.value)
  }
}

function sendFriend() {
  const content = draft.value.trim()
  const target = chat.selectedFriendId
  if (!content || !target) return
  chat.sendPrivate(target, content)
  draft.value = ''
}

function sendGroup() {
  const content = groupDraft.value.trim()
  const target = chat.selectedGroupId
  if (!content || !target) return
  chat.sendGroup(target, content, groupMentions.value)
  groupDraft.value = ''
  groupMentions.value = []
}

function pickMention(uid: number, name: string) {
  groupDraft.value += '@' + name + ' '
  if (!groupMentions.value.includes(uid)) groupMentions.value.push(uid)
  mentionVisible.value = false
}

function toggleMention() {
  mentionVisible.value = !mentionVisible.value
}

function pickTypingMention(uid: number, name: string) {
  groupDraft.value = '@' + name + ' '
  if (!groupMentions.value.includes(uid)) groupMentions.value.push(uid)
}

// 鼠标移出「@按钮 + 气泡」周围留白范围后，自动关闭气泡
function onDocMouseMove(e: MouseEvent) {
  if (!mentionVisible.value) return
  const pad = 28
  const inRect = (el: Element | null) => {
    if (!el) return false
    const r = el.getBoundingClientRect()
    return (
      e.clientX >= r.left - pad &&
      e.clientX <= r.right + pad &&
      e.clientY >= r.top - pad &&
      e.clientY <= r.bottom + pad
    )
  }
  const wrap = atWrapRef.value
  const popper = document.querySelector('.mention-popper')
  if (inRect(wrap) || inRect(popper)) return
  mentionVisible.value = false
}

function senderAvatar(m: Message): string {
  if (m.senderId === auth.user?.id) return auth.user?.avatar || ''
  if (chat.selectedFriend) return chat.selectedFriend.avatar || ''
  if (chat.selectedGroup) return chat.memberAvatars[chat.selectedGroup.id]?.[m.senderId] || ''
  return ''
}

function senderName(m: Message): string {
  if (m.senderId === auth.user?.id) return auth.user?.nickname || auth.user?.username || '我'
  if (chat.selectedFriend) return chat.selectedFriend.nickname || chat.selectedFriend.username
  if (chat.selectedGroup) return chat.memberNames[chat.selectedGroup.id]?.[m.senderId] || '成员'
  return '成员'
}

function canRecall(m: Message): boolean {
  return m.senderId === auth.user?.id && !m.recalled && Date.now() / 1000 - m.createdAt < 180
}

function recallLabel(m: Message): string {
  if (m.senderId === auth.user?.id) return '你'
  if (chat.selectedFriend) return chat.selectedFriend.nickname || chat.selectedFriend.username
  if (chat.selectedGroup) return chat.memberNames[chat.selectedGroup.id]?.[m.senderId] || '成员'
  return '对方'
}

function doRecall(m: Message) {
  chat.recallMessage(m.id)
}

function openProfile() {
  profileDialog.value = true
}

async function onAvatarFile(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  uploading.value = true
  try {
    const avatar = await uploadAvatarApi(file)
    if (auth.user) auth.user.avatar = avatar
    ElMessage.success('头像已更新')
    await auth.fetchMe()
  } catch {
    // 拦截器已处理
  } finally {
    uploading.value = false
    input.value = ''
  }
}

function onLogout() {
  chat.disconnect()
  auth.clear()
  router.push({ name: 'login' })
}

function onDeleteFriend() {
  if (chat.selectedFriend) chat.deleteFriend(chat.selectedFriend.id)
}

function openAddDialog() {
  addDialog.value = true
  searchKeyword.value = ''
  searchResults.value = []
  searched.value = false
}

async function searchUsers() {
  const q = searchKeyword.value.trim()
  if (!q) return
  searched.value = true
  searchResults.value = await searchUsersApi(q)
}

async function addFriend(id: number) {
  await chat.sendFriendRequest(id, '')
  addDialog.value = false
}

async function onCreateGroup() {
  const name = groupName.value.trim()
  if (!name) {
    ElMessage.warning('请输入群名称')
    return
  }
  await chat.createGroup(name, groupDesc.value.trim())
  createGroupDialog.value = false
  groupName.value = ''
  groupDesc.value = ''
}

function openJoinGroup() {
  joinGroupDialog.value = true
  groupSearchKeyword.value = ''
  groupSearchResults.value = []
  groupSearched.value = false
}

async function searchGroups() {
  const q = groupSearchKeyword.value.trim()
  if (!q) return
  groupSearched.value = true
  groupSearchResults.value = await searchGroupsApi(q)
}

async function joinGroup(id: number) {
  await chat.joinGroup(id)
  joinGroupDialog.value = false
}

async function openMembers() {
  const gid = chat.selectedGroupId
  if (!gid) return
  members.value = await listGroupMembersApi(gid)
  myRole.value = members.value.find((m) => m.userId === auth.user?.id)?.role || ''
  membersDialog.value = true
}

function roleLabel(role: string) {
  return role === 'owner' ? '群主' : role === 'admin' ? '管理员' : '成员'
}

function roleTagType(role: string) {
  return role === 'owner' ? 'danger' : role === 'admin' ? 'warning' : 'info'
}

function isMuted(m: GroupMember) {
  return m.mutedUntil > Date.now() / 1000
}

function canManage(m: GroupMember): boolean {
  if (myRole.value !== 'owner' && myRole.value !== 'admin') return false
  if (m.userId === auth.user?.id) return false
  if (m.role === 'owner') return false
  if (myRole.value === 'admin' && m.role !== 'member') return false
  return true
}

function canSetAdmin(m: GroupMember): boolean {
  return myRole.value === 'owner' && m.role !== 'owner' && m.userId !== auth.user?.id
}

async function toggleAdmin(m: GroupMember) {
  const gid = chat.selectedGroupId
  if (!gid) return
  await setGroupAdminApi(gid, m.userId, m.role !== 'admin')
  await refreshMembers()
}

async function muteMember(m: GroupMember, duration: number) {
  const gid = chat.selectedGroupId
  if (!gid) return
  await muteMemberApi(gid, m.userId, duration)
  await refreshMembers()
}

async function kickMember(m: GroupMember) {
  const gid = chat.selectedGroupId
  if (!gid) return
  await kickMemberApi(gid, m.userId)
  await refreshMembers()
}

async function refreshMembers() {
  const gid = chat.selectedGroupId
  if (!gid) return
  members.value = await listGroupMembersApi(gid)
}

function formatTime(ts: number) {
  const d = new Date(ts * 1000)
  const hh = String(d.getHours()).padStart(2, '0')
  const mm = String(d.getMinutes()).padStart(2, '0')
  return `${hh}:${mm}`
}
</script>

<style scoped>
.chat-layout {
  height: 100vh;
  background: var(--bg-canvas);
}

/* ---------- 侧栏 ---------- */
.sidebar {
  border-right: 1px solid var(--border);
  background: var(--bg-alt);
  display: flex;
  flex-direction: column;
}
.sidebar-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px;
  border-bottom: 1px solid var(--border);
}
.me-row {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}
.avatar {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: var(--radius-avatar);
  background: rgba(255, 192, 0, 0.1);
  border: 1px solid rgba(255, 192, 0, 0.3);
  color: var(--gold);
  font-weight: 600;
  font-size: 14px;
  flex-shrink: 0;
}
.me-info {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.me-name {
  font-weight: 600;
  font-size: 14px;
  color: var(--text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.me-status {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  color: var(--text-dim);
}
.header-actions {
  display: flex;
  align-items: center;
  gap: 2px;
}
.notif-badge {
  margin: 0 2px;
}
.sidebar-tabs {
  flex: 1;
  overflow-y: auto;
}
.sidebar-tabs :deep(.el-tabs__header) {
  padding: 0 16px;
  margin: 0;
}
.sidebar-tabs :deep(.el-tabs__content) {
  overflow-y: auto;
}
.sidebar-tabs :deep(.el-tabs__nav-wrap::after) {
  background-color: var(--border);
}
.sidebar-tabs :deep(.el-tabs__item) {
  color: var(--text-dim);
  font-size: 13px;
}
.sidebar-tabs :deep(.el-tabs__item.is-active) {
  color: var(--gold);
}
.sidebar-tabs :deep(.el-tabs__active-bar) {
  background-color: var(--gold);
}

/* ---------- 通用小元素 ---------- */
.section {
  padding: 16px;
  border-bottom: 1px solid var(--border);
}
.section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  color: var(--text-dim);
  margin-bottom: 10px;
  letter-spacing: 0.02em;
}
.count-badge {
  min-width: 18px;
  height: 18px;
  padding: 0 6px;
  border-radius: 9px;
  background: rgba(255, 192, 0, 0.12);
  color: var(--gold);
  font-size: 11px;
  line-height: 18px;
  text-align: center;
}
.request-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 0;
}
.req-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--text-secondary);
  font-size: 13px;
}

/* 列表项：金色左侧 2px 滑入标记，无金色填充块 */
.list-item {
  position: relative;
  display: flex;
  align-items: center;
  gap: 10px;
  height: 38px;
  padding: 0 12px;
  border-radius: 8px;
  cursor: pointer;
  color: var(--text-secondary);
  transition: color var(--dur-hover) var(--ease-productive),
    background-color var(--dur-hover) var(--ease-productive);
}
.list-item::before {
  content: '';
  position: absolute;
  left: 0;
  top: 9px;
  bottom: 9px;
  width: 2px;
  border-radius: 2px;
  background: var(--gold-deep);
  transform: scaleY(0);
  transform-origin: center;
  transition: transform var(--dur-panel) var(--ease-productive);
}
.list-item:hover {
  background: var(--surface);
  color: var(--text);
}
.list-item.active {
  color: var(--text);
}
.list-item.active::before {
  transform: scaleY(1);
}
.list-icon {
  color: var(--text-dim);
  flex-shrink: 0;
}
.list-item.active .list-icon {
  color: var(--gold);
}
.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #3a3a3a;
  flex-shrink: 0;
  transition: background-color var(--dur-hover) var(--ease-productive);
}
.dot.online {
  background: var(--gold);
  box-shadow: 0 0 6px rgba(255, 192, 0, 0.5);
}
.list-avatar {
  position: relative;
  flex-shrink: 0;
  display: flex;
}
.list-avatar .dot {
  position: absolute;
  right: -1px;
  bottom: -1px;
  width: 9px;
  height: 9px;
  border: 2px solid var(--bg-alt);
}
.me-avatar {
  cursor: pointer;
}
.profile-wrap {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
}
.avatar-upload-btn {
  width: 100%;
}
.profile-tip {
  font-size: 12px;
  color: var(--text-dim);
  margin: 0;
}
.name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
  font-size: 13px;
}

/* ---------- 聊天主区 ---------- */
.chat-main {
  display: flex;
  flex-direction: column;
  padding: 0;
  background: var(--bg-canvas);
}
.chat-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  border-bottom: 1px solid var(--border);
  background: var(--bg-alt);
}
.room-title {
  display: flex;
  align-items: center;
  gap: 8px;
}
.room-icon {
  color: var(--gold-deep);
}
.room-name {
  color: var(--text);
  font-weight: 600;
  font-size: 15px;
}
.room-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #3a3a3a;
}
.room-dot.online {
  background: var(--gold-deep);
  box-shadow: 0 0 6px rgba(255, 192, 0, 0.35);
}

/* 消息列表 */
.messages {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
  scroll-behavior: smooth;
}
.msg-row {
  display: flex;
  flex-direction: column;
  margin-bottom: 14px;
  align-items: flex-start;
  animation: msg-in var(--dur-message) var(--ease-expressive) both;
}
.msg-row.mine {
  align-items: flex-end;
}
.msg-inner {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  max-width: 78%;
}
.msg-row.mine .msg-inner {
  flex-direction: row-reverse;
}
.msg-avatar {
  margin-top: 2px;
}
.msg-body {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  min-width: 0;
}
.msg-row.mine .msg-body {
  align-items: flex-end;
}
@keyframes msg-in {
  from {
    opacity: 0;
    transform: translateY(8px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
.sender {
  font-size: 11px;
  color: var(--text-dim);
  margin: 0 6px 4px;
}
.bubble {
  max-width: 100%;
  padding: 10px 14px;
  border-radius: var(--radius-bubble);
  border-bottom-left-radius: var(--radius-bubble-tail);
  background: var(--surface);
  border: 1px solid var(--border);
  color: var(--text);
  word-break: break-word;
  line-height: 1.55;
  transition: border-color var(--dur-hover) var(--ease-productive);
}
.msg-row.mine .bubble {
  background: rgba(255, 192, 0, 0.08);
  border-color: rgba(255, 192, 0, 0.22);
  border-bottom-left-radius: var(--radius-bubble);
  border-bottom-right-radius: var(--radius-bubble-tail);
}
.bubble:hover {
  border-color: rgba(255, 192, 0, 0.4);
}
.msg-row.recalled {
  align-items: center;
}
.recall-hint {
  font-size: 12px;
  color: var(--text-dim);
  padding: 4px 0;
}
.msg-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 4px;
}
.recall-btn {
  font-size: 11px;
  color: var(--text-dim);
  padding: 0 2px;
  min-height: auto;
}
.time {
  font-size: 11px;
  color: var(--text-dim);
  font-variant-numeric: tabular-nums;
}

/* 骨架屏：深色底 + 低透明金色 shimmer */
.skeleton-wrap {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.skeleton-row {
  display: flex;
  justify-content: flex-start;
}
.skeleton-row:nth-child(even) {
  justify-content: flex-end;
}
.skeleton-bubble {
  width: 42%;
  height: 40px;
  border-radius: var(--radius-bubble);
  background: linear-gradient(90deg, #141414 0%, #1a1a1a 50%, #141414 100%);
  background-size: 200% 100%;
  animation: shimmer 1.4s var(--ease-productive) infinite;
}
.skeleton-bubble.mine {
  background: linear-gradient(90deg, rgba(255, 192, 0, 0.05) 0%, rgba(255, 192, 0, 0.1) 50%, rgba(255, 192, 0, 0.05) 100%);
  background-size: 200% 100%;
}
@keyframes shimmer {
  0% {
    background-position: 200% 0;
  }
  100% {
    background-position: -200% 0;
  }
}

/* 输入区：玻璃态 20px 容器 */
.composer {
  position: relative;
  padding: 0 20px 20px;
  background: var(--bg-canvas);
}
/* 输入以 @ 开头时的成员选择气泡：浮动在输入框上方 */
.typing-mention-panel {
  position: absolute;
  left: 20px;
  right: 20px;
  bottom: calc(100% + 8px);
  max-height: 220px;
  overflow-y: auto;
  padding: 6px;
  background: var(--surface-raised);
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-overlay);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.5);
  z-index: 20;
}
.at-wrap {
  display: inline-flex;
  flex-shrink: 0;
}
.mention-at {
  color: var(--gold);
  margin-right: 4px;
}
.input-glass {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 8px 8px 16px;
  background: var(--glass-bg);
  backdrop-filter: var(--glass-blur);
  -webkit-backdrop-filter: var(--glass-blur);
  border: 1px solid var(--glass-border);
  border-radius: var(--radius-input);
  transition: border-color 200ms var(--ease-productive);
}
.input-glass:focus-within {
  border-color: rgba(255, 192, 0, 0.35);
}
.input-glass :deep(.el-input__wrapper) {
  background: transparent !important;
  box-shadow: none !important;
  padding: 0;
}
.input-glass :deep(.el-input__wrapper.is-focus) {
  box-shadow: none !important;
}
.input-glass :deep(.el-input__inner) {
  height: 32px;
}
.at-btn {
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  padding: 0;
  border-radius: 8px;
  color: var(--gold-deep);
  border: 1px solid transparent;
}
.at-btn:hover {
  color: var(--gold);
  border-color: rgba(255, 192, 0, 0.25);
  background: rgba(255, 192, 0, 0.06);
}
.send-btn {
  flex-shrink: 0;
  height: 36px;
  padding: 0 16px;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  transition: transform 80ms var(--ease-productive),
    background-color var(--dur-hover) var(--ease-productive),
    box-shadow var(--dur-hover) var(--ease-productive);
}
.send-btn:hover {
  transform: scale(1.02);
}
.send-btn:active {
  transform: scale(0.97);
}
.send-text {
  font-size: 13px;
  font-weight: 600;
}

/* 空状态 / 弹层内容 */
.chat-empty {
  margin: auto;
}
.mention-list {
  max-height: 200px;
  overflow-y: auto;
}
.mention-item {
  padding: 8px;
  cursor: pointer;
  border-radius: 8px;
  color: var(--text-secondary);
  transition: background-color var(--dur-hover) var(--ease-productive),
    color var(--dur-hover) var(--ease-productive);
}
.mention-item:hover {
  background: rgba(255, 192, 0, 0.06);
  color: var(--gold);
}
.search-results {
  margin-top: 12px;
}
.search-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 0;
  color: var(--text-secondary);
}
.member-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 0;
  color: var(--text-secondary);
}
.member-item .name {
  flex: 1;
}
.member-actions {
  display: flex;
  gap: 2px;
}
.notif-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--border);
  margin-bottom: 8px;
  color: var(--text);
  font-size: 13px;
  font-weight: 600;
}
.notif-item {
  padding: 8px 0;
  border-bottom: 1px solid var(--border);
  cursor: pointer;
}
.notif-title {
  font-size: 13px;
  font-weight: 500;
  color: var(--text);
}
.notif-content {
  font-size: 12px;
  color: var(--text-secondary);
}
.notif-time {
  font-size: 11px;
  color: var(--text-dim);
  margin-top: 2px;
}
.dialog-submit {
  width: 100%;
}
</style>
