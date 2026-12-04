<template>
  <el-container class="chat-layout">
    <el-aside width="260px" class="sidebar">
      <div class="sidebar-header">
        <span class="me">{{ auth.user?.nickname || auth.user?.username }}</span>
        <span class="header-actions">
          <el-button v-if="isAdmin" size="small" text type="primary" @click="router.push({ name: 'admin' })">后台</el-button>
          <el-popover placement="bottom" :width="320" trigger="click">
            <template #reference>
              <el-badge :value="chat.unread" :hidden="chat.unread === 0" class="notif-badge">
                <el-button size="small" text><el-icon :size="18"><Bell /></el-icon></el-button>
              </el-badge>
            </template>
            <div class="notif-header">
              <span>通知</span>
              <el-button size="small" text type="primary" @click="chat.markAllRead()">全部已读</el-button>
            </div>
            <div v-for="n in chat.notifications" :key="n.id" class="notif-item" @click="chat.markRead(n.id)">
              <div class="notif-title">{{ n.title }}</div>
              <div class="notif-content">{{ n.content }}</div>
              <div class="notif-time">{{ formatTime(n.createdAt) }}</div>
            </div>
            <el-empty v-if="!chat.notifications.length" :image-size="40" description="暂无通知" />
          </el-popover>
          <el-button size="small" text @click="onLogout">退出</el-button>
        </span>
      </div>

      <el-tabs v-model="activeTab" class="sidebar-tabs">
        <el-tab-pane label="好友" name="friends">
          <div class="section">
            <div class="section-title">
              <span>好友申请</span>
              <el-badge v-if="chat.requests.length" :value="chat.requests.length" class="req-badge" />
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
              <el-button size="small" text type="primary" @click="openAddDialog">添加</el-button>
            </div>
            <div
              v-for="f in chat.friends"
              :key="f.id"
              class="list-item"
              :class="{ active: f.id === chat.selectedFriendId }"
              @click="chat.selectFriend(f.id)"
            >
              <span class="dot" :class="{ online: chat.onlineIds.has(f.id) }"></span>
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
                <el-button size="small" text type="primary" @click="createGroupDialog = true">建群</el-button>
                <el-button size="small" text type="primary" @click="openJoinGroup">加群</el-button>
              </span>
            </div>
            <div
              v-for="g in chat.groups"
              :key="g.id"
              class="list-item"
              :class="{ active: g.id === chat.selectedGroupId }"
              @click="chat.selectGroup(g.id)"
            >
              <el-icon class="group-icon" :size="16"><ChatDotRound /></el-icon>
              <span class="name">{{ g.name }}</span>
            </div>
            <el-empty v-if="!chat.groups.length" :image-size="40" description="暂无群组" />
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-aside>

    <el-main class="chat-main">
      <!-- 私聊窗口 -->
      <template v-if="chat.selectedFriend">
        <div class="chat-header">
          <span class="dot" :class="{ online: chat.onlineIds.has(chat.selectedFriend.id) }"></span>
          <span class="name">{{ chat.selectedFriend.nickname || chat.selectedFriend.username }}</span>
          <el-button size="small" text type="danger" @click="onDeleteFriend">删除好友</el-button>
        </div>
        <div ref="msgListEl" class="messages">
          <div
            v-for="m in chat.messages[chat.selectedFriend.id] || []"
            :key="m.id"
            class="msg-row"
            :class="{ mine: m.senderId === auth.user?.id }"
          >
            <div class="bubble">
              <div v-if="m.recalled" class="recalled">消息已撤回</div>
              <template v-else>{{ m.content }}</template>
            </div>
            <div class="msg-meta">
              <el-button v-if="canRecall(m)" size="small" text class="recall-btn" @click="doRecall(m)">撤回</el-button>
              <span class="time">{{ formatTime(m.createdAt) }}</span>
            </div>
          </div>
        </div>
        <div class="input-area">
          <el-input v-model="draft" placeholder="输入消息" @keyup.enter="sendFriend" />
          <el-button type="primary" @click="sendFriend">发送</el-button>
        </div>
      </template>

      <!-- 群聊窗口 -->
      <template v-else-if="chat.selectedGroup">
        <div class="chat-header">
          <el-icon class="group-icon" :size="16"><ChatDotRound /></el-icon>
          <span class="name">{{ chat.selectedGroup.name }}</span>
          <el-button size="small" text type="primary" @click="openMembers">成员</el-button>
        </div>
        <div ref="groupMsgEl" class="messages">
          <div
            v-for="m in chat.groupMessages[chat.selectedGroup.id] || []"
            :key="m.id"
            class="msg-row"
            :class="{ mine: m.senderId === auth.user?.id }"
          >
            <div class="sender">{{ m.senderId === auth.user?.id ? '我' : (chat.memberNames[chat.selectedGroup.id]?.[m.senderId] || '成员') }}</div>
            <div class="bubble">
              <div v-if="m.recalled" class="recalled">消息已撤回</div>
              <template v-else>{{ m.content }}</template>
            </div>
            <div class="msg-meta">
              <el-button v-if="canRecall(m)" size="small" text class="recall-btn" @click="doRecall(m)">撤回</el-button>
              <span class="time">{{ formatTime(m.createdAt) }}</span>
            </div>
          </div>
        </div>
        <div class="input-area">
          <el-popover v-model:visible="mentionVisible" placement="top" :width="200" trigger="click">
            <template #reference>
              <el-button @click="mentionVisible = !mentionVisible">@</el-button>
            </template>
            <div class="mention-list">
              <div v-for="(name, uid) in currentMembers" :key="uid" class="mention-item" @click="pickMention(Number(uid), name)">
                {{ name }}
              </div>
              <el-empty v-if="!Object.keys(currentMembers).length" :image-size="40" description="无成员" />
            </div>
          </el-popover>
          <el-input v-model="groupDraft" placeholder="输入消息" @keyup.enter="sendGroup" />
          <el-button type="primary" @click="sendGroup">发送</el-button>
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
        <el-button type="primary" style="width: 100%" @click="onCreateGroup">创建</el-button>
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
    <el-dialog v-model="membersDialog" title="群成员" width="420px">
      <div v-for="m in members" :key="m.userId" class="member-item">
        <span class="name">{{ m.user?.nickname || m.user?.username }}</span>
        <el-tag size="small" :type="roleTagType(m.role)">{{ roleLabel(m.role) }}</el-tag>
        <el-tag v-if="isMuted(m)" size="small" type="warning">已禁言</el-tag>
        <span class="member-actions">
          <el-button v-if="canSetAdmin(m)" size="small" text type="primary" @click="toggleAdmin(m)">
            {{ m.role === 'admin' ? '取消管理' : '设管理' }}
          </el-button>
          <el-button v-if="canManage(m)" size="small" text @click="muteMember(m, 600)">禁言10分</el-button>
          <el-button v-if="canManage(m)" size="small" text type="warning" @click="muteMember(m, 0)">永久禁言</el-button>
          <el-button v-if="canManage(m)" size="small" text type="danger" @click="kickMember(m)">踢出</el-button>
        </span>
      </div>
    </el-dialog>
  </el-container>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Bell, ChatDotRound } from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import { useChatStore } from '@/stores/chat'
import { searchUsersApi } from '@/api/user'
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
const msgListEl = ref<HTMLElement | null>(null)
const groupMsgEl = ref<HTMLElement | null>(null)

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

const currentMembers = computed(() => {
  const g = chat.selectedGroup
  return g ? chat.memberNames[g.id] || {} : {}
})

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
  await Promise.all([chat.fetchFriends(), chat.fetchRequests(), chat.fetchGroups(), chat.fetchNotifications()])
})

watch(
  () => {
    const id = chat.selectedFriendId
    return id && chat.messages[id]?.length
  },
  async () => {
    await nextTick()
    msgListEl.value?.scrollTo({ top: msgListEl.value.scrollHeight })
  }
)

watch(
  () => {
    const id = chat.selectedGroupId
    return id && chat.groupMessages[id]?.length
  },
  async () => {
    await nextTick()
    groupMsgEl.value?.scrollTo({ top: groupMsgEl.value.scrollHeight })
  }
)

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

function canRecall(m: Message): boolean {
  return m.senderId === auth.user?.id && !m.recalled && Date.now() / 1000 - m.createdAt < 120
}

function doRecall(m: Message) {
  chat.recallMessage(m.id)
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
}
.sidebar {
  border-right: 1px solid var(--border);
  background: var(--surface);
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
.me {
  font-weight: 600;
  color: var(--text-primary);
}
.header-actions {
  display: flex;
  align-items: center;
  gap: 4px;
}
.notif-badge {
  margin-right: 4px;
}
.notif-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--border);
  margin-bottom: 8px;
}
.notif-item {
  padding: 8px 0;
  border-bottom: 1px solid var(--border);
  cursor: pointer;
}
.notif-title {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-primary);
}
.notif-content {
  font-size: 12px;
  color: var(--text-secondary);
}
.notif-time {
  font-size: 11px;
  color: var(--text-muted);
  margin-top: 2px;
}
.sidebar-tabs {
  flex: 1;
  overflow-y: auto;
}
.sidebar-tabs :deep(.el-tabs__content) {
  overflow-y: auto;
}
.section {
  padding: 16px;
  border-bottom: 1px solid var(--border);
}
.section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  color: var(--text-muted);
  margin-bottom: 8px;
}
.req-badge {
  margin-right: 8px;
}
.request-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 0;
}
.req-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--text-primary);
}
.list-item {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 36px;
  padding: 0 8px;
  border-radius: 8px;
  cursor: pointer;
  color: var(--text-primary);
}
.list-item:hover {
  background: var(--surface-raised);
}
.list-item.active {
  background: var(--accent-soft);
  color: var(--accent);
}
.group-icon {
  color: var(--text-muted);
  flex-shrink: 0;
}
.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--offline);
  flex-shrink: 0;
}
.dot.online {
  background: var(--online);
}
.name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
}
.chat-main {
  display: flex;
  flex-direction: column;
  padding: 0;
  background: var(--bg);
}
.chat-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
  background: var(--surface);
}
.chat-header .name {
  flex: 1;
}
.messages {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
}
.msg-row {
  display: flex;
  flex-direction: column;
  margin-bottom: 12px;
  align-items: flex-start;
}
.msg-row.mine {
  align-items: flex-end;
}
.sender {
  font-size: 12px;
  color: var(--text-muted);
  margin: 0 4px 2px;
}
.bubble {
  max-width: 60%;
  padding: 8px 12px;
  border-radius: 12px;
  background: var(--surface);
  border: 1px solid var(--border);
  color: var(--text-primary);
  word-break: break-word;
  line-height: 1.5;
}
.msg-row.mine .bubble {
  background: var(--accent);
  border-color: var(--accent);
  color: #fff;
}
.recalled {
  color: var(--text-muted);
  font-style: normal;
}
.msg-meta {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 2px;
}
.recall-btn {
  font-size: 11px;
  color: var(--text-muted);
}
.time {
  font-size: 11px;
  color: var(--text-muted);
  font-variant-numeric: tabular-nums;
}
.input-area {
  display: flex;
  gap: 8px;
  padding: 12px 16px;
  border-top: 1px solid var(--border);
  background: var(--surface);
}
.mention-list {
  max-height: 200px;
  overflow-y: auto;
}
.mention-item {
  padding: 6px 8px;
  cursor: pointer;
  border-radius: 6px;
  color: var(--text-primary);
}
.mention-item:hover {
  background: var(--surface-raised);
}
.chat-empty {
  margin: auto;
}
.search-results {
  margin-top: 12px;
}
.search-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 0;
  color: var(--text-primary);
}
.member-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 0;
  color: var(--text-primary);
}
.member-item .name {
  flex: 1;
}
.member-actions {
  display: flex;
  gap: 4px;
}
</style>
