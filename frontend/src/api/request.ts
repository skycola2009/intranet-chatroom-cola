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

// 响应拦截：统一错误提示与登录失效处理。
request.interceptors.response.use(
  (resp) => resp,
  (error) => {
    const status = error?.response?.status
    const msg = error?.response?.data?.error || '请求失败，请稍后重试'
    if (status === 401) {
      localStorage.removeItem('token')
      if (!window.location.pathname.startsWith('/login')) {
        window.location.href = '/login'
      }
    } else {
      ElMessage.error(msg)
    }
    return Promise.reject(error)
  }
)

export default request
