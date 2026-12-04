import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { ElMessage } from 'element-plus'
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
import type { User, Message, FriendRequest, Group, ServerMessage } from '@/types'

export const useChatStore = defineStore('chat', () => {
  const auth = useAuthStore()

  const socket = ref<ChatSocket | null>(null)
  const onlineIds = ref<Set<number>>(new Set())
  const friends = ref<User[]>([])
  const requests = ref<FriendRequest[]>([])
  const messages = ref<Record<number, Message[]>>({})
  const selectedFriendId = ref<number | null>(null)

  const groups = ref<Group[]>([])
  const groupMessages = ref<Record<number, Message[]>>({})
  const memberNames = ref<Record<number, Record<number, string>>>({})
  const selectedGroupId = ref<number | null>(null)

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
    socket.value.connect()
  }

  function disconnect() {
    socket.value?.close()
    socket.value = null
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

  function sendPrivate(to: number, content: string) {
    socket.value?.send({ type: 'private_message', data: { to, content, contentType: 'text' } })
  }

  function sendGroup(groupId: number, content: string) {
    socket.value?.send({ type: 'group_message', data: { groupId, content, contentType: 'text' } })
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

  async function selectFriend(id: number) {
    selectedFriendId.value = id
    selectedGroupId.value = null
    if (!messages.value[id]) {
      messages.value[id] = await privateHistoryApi(id)
    }
  }

  async function selectGroup(id: number) {
    selectedGroupId.value = id
    selectedFriendId.value = null
    if (!groupMessages.value[id]) {
      groupMessages.value[id] = await groupHistoryApi(id)
    }
    if (!memberNames.value[id]) {
      const members = await listGroupMembersApi(id)
      const map: Record<number, string> = {}
      members.forEach((m) => {
        if (m.user) map[m.userId] = m.user.nickname || m.user.username
      })
      memberNames.value[id] = map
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

  return {
    onlineIds,
    friends,
    requests,
    messages,
    selectedFriendId,
    selectedFriend,
    groups,
    groupMessages,
    memberNames,
    selectedGroupId,
    selectedGroup,
    connect,
    disconnect,
    sendPrivate,
    sendGroup,
    fetchFriends,
    fetchRequests,
    fetchGroups,
    selectFriend,
    selectGroup,
    sendFriendRequest,
    acceptFriend,
    rejectFriend,
    deleteFriend,
    createGroup,
    joinGroup
  }
})
