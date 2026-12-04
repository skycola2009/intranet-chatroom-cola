<template>
  <el-container class="chat-layout">
    <el-aside width="260px" class="sidebar">
      <div class="sidebar-header">
        <span class="me">{{ auth.user?.nickname || auth.user?.username }}</span>
        <el-button size="small" text @click="onLogout">退出</el-button>
      </div>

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
          class="friend-item"
          :class="{ active: f.id === chat.selectedFriendId }"
          @click="chat.selectFriend(f.id)"
        >
          <span class="dot" :class="{ online: chat.onlineIds.has(f.id) }"></span>
          <span class="name">{{ f.nickname || f.username }}</span>
        </div>
        <el-empty v-if="!chat.friends.length" :image-size="40" description="暂无好友" />
      </div>
    </el-aside>

    <el-main class="chat-main">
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
            <div class="time">{{ formatTime(m.createdAt) }}</div>
          </div>
        </div>
        <div class="input-area">
          <el-input v-model="draft" placeholder="输入消息，回车发送" @keyup.enter="send" />
          <el-button type="primary" @click="send">发送</el-button>
        </div>
      </template>
      <el-empty v-else description="选择好友开始聊天" class="chat-empty" />
    </el-main>

    <el-dialog v-model="addDialog" title="添加好友" width="420px">
      <el-input v-model="searchKeyword" placeholder="输入用户名/昵称搜索" @keyup.enter="searchUsers" />
      <div class="search-results">
        <div v-for="u in searchResults" :key="u.id" class="search-item">
          <span>{{ u.nickname }}（{{ u.username }}）</span>
          <el-button size="small" type="primary" @click="addFriend(u.id)">加好友</el-button>
        </div>
        <el-empty v-if="searched && !searchResults.length" :image-size="40" description="未找到用户" />
      </div>
    </el-dialog>
  </el-container>
</template>

<script setup lang="ts">
import { ref, onMounted, watch, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useChatStore } from '@/stores/chat'
import { searchUsersApi } from '@/api/user'
import type { User } from '@/types'

const router = useRouter()
const auth = useAuthStore()
const chat = useChatStore()

const draft = ref('')
const msgListEl = ref<HTMLElement | null>(null)
const addDialog = ref(false)
const searchKeyword = ref('')
const searchResults = ref<User[]>([])
const searched = ref(false)

onMounted(async () => {
  try {
    await auth.fetchMe()
  } catch {
    // 拦截器已处理
  }
  chat.connect()
  await Promise.all([chat.fetchFriends(), chat.fetchRequests()])
})

// 新消息时滚动到底部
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

function send() {
  const content = draft.value.trim()
  const target = chat.selectedFriendId
  if (!content || !target) return
  chat.sendPrivate(target, content)
  draft.value = ''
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
  border-right: 1px solid #e4e7ed;
  display: flex;
  flex-direction: column;
}
.sidebar-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 16px;
  border-bottom: 1px solid #e4e7ed;
}
.me {
  font-weight: 600;
}
.section {
  padding: 12px;
  border-bottom: 1px solid #e4e7ed;
  overflow-y: auto;
}
.section-title {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
  color: #909399;
  margin-bottom: 8px;
}
.req-badge {
  margin-right: 8px;
}
.request-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 0;
}
.req-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.friend-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px;
  border-radius: 6px;
  cursor: pointer;
}
.friend-item:hover {
  background: #f5f7fa;
}
.friend-item.active {
  background: #ecf5ff;
}
.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #c0c4cc;
  flex-shrink: 0;
}
.dot.online {
  background: #67c23a;
}
.name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.chat-main {
  display: flex;
  flex-direction: column;
  padding: 0;
}
.chat-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  border-bottom: 1px solid #e4e7ed;
}
.chat-header .name {
  flex: 1;
}
.messages {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
  background: #f5f7fa;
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
.bubble {
  max-width: 60%;
  padding: 8px 12px;
  border-radius: 8px;
  background: #fff;
  word-break: break-word;
}
.msg-row.mine .bubble {
  background: #409eff;
  color: #fff;
}
.recalled {
  color: #909399;
  font-style: italic;
}
.time {
  font-size: 11px;
  color: #c0c4cc;
  margin-top: 2px;
}
.input-area {
  display: flex;
  gap: 8px;
  padding: 12px 16px;
  border-top: 1px solid #e4e7ed;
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
}
</style>
