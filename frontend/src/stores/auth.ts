import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { loginApi, registerApi, meApi } from '@/api/auth'
import type { User } from '@/types'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string>(localStorage.getItem('token') || '')
  const user = ref<User | null>(null)

  const isLoggedIn = computed(() => !!token.value)

  function setToken(t: string) {
    token.value = t
    localStorage.setItem('token', t)
  }

  function clear() {
    token.value = ''
    user.value = null
    localStorage.removeItem('token')
  }

  async function login(username: string, password: string, captchaId?: string, captchaAnswer?: string) {
    const res = await loginApi(username, password, captchaId, captchaAnswer)
    setToken(res.token)
    user.value = res.user
  }

  async function register(
    username: string,
    nickname: string,
    password: string,
    captchaId: string,
    captchaAnswer: string
  ) {
    const res = await registerApi(username, nickname, password, captchaId, captchaAnswer)
    setToken(res.token)
    user.value = res.user
  }

  async function fetchMe() {
    user.value = await meApi()
  }

  return { token, user, isLoggedIn, login, register, fetchMe, clear }
})
