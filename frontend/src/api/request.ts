import axios from 'axios'
import { ElMessage } from 'element-plus'

// 统一的 axios 实例，开发环境经 Vite 代理转发到 Go 后端。
const request = axios.create({
  baseURL: '/api',
  timeout: 10000
})

// 请求拦截：自动携带 token。
request.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// 响应拦截：统一错误提示 + 登录失效/封禁处理。
request.interceptors.response.use(
  (resp) => resp,
  (error) => {
    const status = error?.response?.status
    const data = error?.response?.data
    const msg = data?.error || '请求失败，请稍后重试'

    // 统一展示错误信息（含登录失败、验证码错误、账号封禁等）
    ElMessage.error(msg)

    if (status === 401) {
      localStorage.removeItem('token')
      // 非登录页的 401：提示后强制回登录页
      if (!window.location.pathname.startsWith('/login')) {
        setTimeout(() => {
          window.location.href = '/login'
        }, 900)
      }
    }
    return Promise.reject(error)
  }
)

export default request
