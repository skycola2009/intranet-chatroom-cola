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
import { privateHistoryApi } from '@/api/message'
import type { User, Message, FriendRequest, ServerMessage } from '@/types'

export const useChatStore = defineStore('chat', () => {
  const auth = useAuthStore()

  const socket = ref<ChatSocket | null>(null)
  const onlineIds = ref<Set<number>>(new Set())
  const friends = ref<User[]>([])
  const requests = ref<FriendRequest[]>([])
  const messages = ref<Record<number, Message[]>>({})
  const selectedFriendId = ref<number | null>(null)

  const selectedFriend = computed(
    () => friends.value.find((f) => f.id === selectedFriendId.value) || null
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
    if (!myId || m.type !== 'private') return
    const peer = m.senderId === myId ? m.targetId : m.senderId
    if (!messages.value[peer]) messages.value[peer] = []
    messages.value[peer].push(m)
  }

  function sendPrivate(to: number, content: string) {
    socket.value?.send({ type: 'private_message', data: { to, content, contentType: 'text' } })
  }

  async function fetchFriends() {
    friends.value = await listFriendsApi()
  }

  async function fetchRequests() {
    requests.value = await listFriendRequestsApi()
  }

  async function selectFriend(id: number) {
    selectedFriendId.value = id
    if (!messages.value[id]) {
      messages.value[id] = await privateHistoryApi(id)
    }
  }

  async function sendFriendRequest(to: number, message: string) {
    await sendFriendRequestApi(to, message)
    ElMessage.success('好友申请已发送')
  }

  async function acceptFriend(requestId: number) {
    await acceptFriendApi(requestId)
    ElMessage.success('已同意')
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

  return {
    onlineIds,
    friends,
    requests,
    messages,
    selectedFriendId,
    selectedFriend,
    connect,
    disconnect,
    sendPrivate,
    fetchFriends,
    fetchRequests,
    selectFriend,
    sendFriendRequest,
    acceptFriend,
    rejectFriend,
    deleteFriend
  }
})
