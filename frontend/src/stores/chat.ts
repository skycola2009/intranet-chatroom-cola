import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { ElMessage, ElNotification } from 'element-plus'
import { ChatSocket } from '@/utils/chat-socket'
import { useAuthStore } from './auth'
import {
  listFriendsApi,
  listFriendRequestsApi,
  sendFriendRequestApi,
  acceptFriendApi,
  rejectFriendApi,
  deleteFriendApi
} from '@/api/friend'
import { privateHistoryApi, groupHistoryApi } from '@/api/message'
import { listMyGroupsApi, createGroupApi, joinGroupApi, listGroupMembersApi } from '@/api/group'
import { listNotificationsApi, unreadCountApi, markReadApi, markAllReadApi } from '@/api/notification'
import type { User, Message, FriendRequest, Group, Notification, ServerMessage } from '@/types'

export const useChatStore = defineStore('chat', () => {
  const auth = useAuthStore()

  const socket = ref<ChatSocket | null>(null)
  const connected = ref(false)
  const onlineIds = ref<Set<number>>(new Set())
  const friends = ref<User[]>([])
  const requests = ref<FriendRequest[]>([])
  const messages = ref<Record<number, Message[]>>({})
  const selectedFriendId = ref<number | null>(null)

  const groups = ref<Group[]>([])
  const groupMessages = ref<Record<number, Message[]>>({})
  const memberNames = ref<Record<number, Record<number, string>>>({})
  const memberAvatars = ref<Record<number, Record<number, string>>>({})
  const selectedGroupId = ref<number | null>(null)

  // 记录已拉取过历史的会话，避免消息先到时跳过历史加载
  const loadedHistory = ref<Set<number>>(new Set())
  const loadedGroupHistory = ref<Set<number>>(new Set())

  const notifications = ref<Notification[]>([])
  const unread = ref(0)

  const selectedFriend = computed(
    () => friends.value.find((f) => f.id === selectedFriendId.value) || null
  )
  const selectedGroup = computed(
    () => groups.value.find((g) => g.id === selectedGroupId.value) || null
  )

  function connect() {
    if (!auth.token) return
    disconnect()
    socket.value = new ChatSocket(auth.token)
    socket.value.onMessage(handleMessage)
    socket.value.onStatus((s) => {
      connected.value = s === 'open'
    })
    socket.value.connect()
  }

  function disconnect() {
    socket.value?.close()
    socket.value = null
    connected.value = false
  }

  function handleMessage(msg: ServerMessage) {
    switch (msg.type) {
      case 'online_list':
        onlineIds.value = new Set(msg.data)
        break
      case 'presence':
        if (msg.data.online) onlineIds.value.add(msg.data.userId)
        else onlineIds.value.delete(msg.data.userId)
        break
      case 'message':
        onIncomingMessage(msg.data as Message)
        break
      case 'recall':
        onRecall(msg.data)
        break
      case 'notify':
        onNotify(msg.data as Notification)
        break
      case 'friend_request':
        // 收到好友申请，实时刷新申请列表
        fetchRequests()
        break
      case 'friend_update':
        // 好友关系变化（同意/拒绝/删除），双方实时刷新
        fetchFriends()
        fetchRequests()
        break
      case 'account_banned':
        onBanned()
        break
      case 'error':
        ElMessage.error(msg.data?.message || '操作失败')
        break
      default:
        break
    }
  }

  function onIncomingMessage(m: Message) {
    const myId = auth.user?.id
    if (!myId) return
    if (m.type === 'private') {
      const peer = m.senderId === myId ? m.targetId : m.senderId
      if (!messages.value[peer]) messages.value[peer] = []
      messages.value[peer].push(m)
    } else if (m.type === 'group') {
      const gid = m.targetId
      if (!groupMessages.value[gid]) groupMessages.value[gid] = []
      groupMessages.value[gid].push(m)
    }
  }

  function onRecall(d: { id: number; type: string; senderId: number; targetId: number }) {
    const myId = auth.user?.id
    if (!myId) return
    if (d.type === 'private') {
      const peer = d.senderId === myId ? d.targetId : d.senderId
      const m = messages.value[peer]?.find((x) => x.id === d.id)
      if (m) m.recalled = true
    } else if (d.type === 'group') {
      const m = groupMessages.value[d.targetId]?.find((x) => x.id === d.id)
      if (m) m.recalled = true
    }
  }

  function onNotify(n: Notification) {
    notifications.value.unshift(n)
    unread.value++
    if ('Notification' in window && Notification.permission === 'granted') {
      new Notification(n.title, { body: n.content })
    }
    ElNotification({ title: n.title, message: n.content, type: 'info' })
  }

  // 账号被封禁：强制退出并提示
  function onBanned() {
    ElMessage.error('账户已被封禁，请联系管理员')
    disconnect()
    auth.clear()
    setTimeout(() => {
      window.location.href = '/login'
    }, 1000)
  }

  function sendPrivate(to: number, content: string) {
    socket.value?.send({ type: 'private_message', data: { to, content, contentType: 'text' } })
  }

  function sendGroup(groupId: number, content: string, mentions: number[] = []) {
    socket.value?.send({ type: 'group_message', data: { groupId, content, contentType: 'text', mentions } })
  }

  function recallMessage(messageId: number) {
    socket.value?.send({ type: 'recall', data: { messageId } })
  }

  async function fetchFriends() {
    friends.value = await listFriendsApi()
  }

  async function fetchRequests() {
    requests.value = await listFriendRequestsApi()
  }

  async function fetchGroups() {
    groups.value = await listMyGroupsApi()
  }

  async function fetchNotifications() {
    notifications.value = await listNotificationsApi()
    unread.value = await unreadCountApi()
  }

  async function selectFriend(id: number) {
    selectedFriendId.value = id
    selectedGroupId.value = null
    if (!loadedHistory.value.has(id)) {
      messages.value[id] = await privateHistoryApi(id)
      loadedHistory.value.add(id)
    }
  }

  async function selectGroup(id: number) {
    selectedGroupId.value = id
    selectedFriendId.value = null
    if (!loadedGroupHistory.value.has(id)) {
      groupMessages.value[id] = await groupHistoryApi(id)
      loadedGroupHistory.value.add(id)
    }
    if (!memberNames.value[id]) {
      const members = await listGroupMembersApi(id)
      const names: Record<number, string> = {}
      const avatars: Record<number, string> = {}
      members.forEach((m) => {
        if (m.user) {
          names[m.userId] = m.user.nickname || m.user.username
          if (m.user.avatar) avatars[m.userId] = m.user.avatar
        }
      })
      memberNames.value[id] = names
      memberAvatars.value[id] = avatars
    }
  }

  async function sendFriendRequest(to: number, message: string) {
    await sendFriendRequestApi(to, message)
    ElMessage.success('好友申请已发送')
  }

  async function acceptFriend(requestId: number) {
    await acceptFriendApi(requestId)
    await Promise.all([fetchFriends(), fetchRequests()])
  }

  async function rejectFriend(requestId: number) {
    await rejectFriendApi(requestId)
    await fetchRequests()
  }

  async function deleteFriend(friendId: number) {
    await deleteFriendApi(friendId)
    if (selectedFriendId.value === friendId) selectedFriendId.value = null
    await fetchFriends()
    ElMessage.success('已删除好友')
  }

  async function createGroup(name: string, description: string) {
    await createGroupApi(name, description)
    await fetchGroups()
    ElMessage.success('群创建成功')
  }

  async function joinGroup(groupId: number) {
    await joinGroupApi(groupId)
    await fetchGroups()
    ElMessage.success('已加入群')
  }

  async function markRead(id: number) {
    await markReadApi(id)
    await fetchNotifications()
  }

  async function markAllRead() {
    await markAllReadApi()
    unread.value = 0
    notifications.value.forEach((n) => (n.isRead = true))
  }

  return {
    connected,
    onlineIds,
    friends,
    requests,
    messages,
    selectedFriendId,
    selectedFriend,
    groups,
    groupMessages,
    memberNames,
    memberAvatars,
    selectedGroupId,
    selectedGroup,
    notifications,
    unread,
    connect,
    disconnect,
    sendPrivate,
    sendGroup,
    recallMessage,
    fetchFriends,
    fetchRequests,
    fetchGroups,
    fetchNotifications,
    selectFriend,
    selectGroup,
    sendFriendRequest,
    acceptFriend,
    rejectFriend,
    deleteFriend,
    createGroup,
    joinGroup,
    markRead,
    markAllRead
  }
})
