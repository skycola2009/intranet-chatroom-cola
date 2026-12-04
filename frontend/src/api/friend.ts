import request from './request'
import type { User, FriendRequest } from '@/types'

export async function listFriendsApi(): Promise<User[]> {
  const { data } = await request.get<User[]>('/friends')
  return data
}

export async function listFriendRequestsApi(): Promise<FriendRequest[]> {
  const { data } = await request.get<FriendRequest[]>('/friends/requests')
  return data
}

export async function sendFriendRequestApi(to: number, message: string) {
  await request.post('/friends/request', { to, message })
}

export async function acceptFriendApi(requestId: number) {
  await request.post('/friends/accept', { requestId })
}

export async function rejectFriendApi(requestId: number) {
  await request.post('/friends/reject', { requestId })
}

export async function deleteFriendApi(friendId: number) {
  await request.post('/friends/delete', { friendId })
}
