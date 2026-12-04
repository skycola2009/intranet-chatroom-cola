import axios from 'axios'

// 统一的 axios 实例，开发环境经 Vite 代理转发到 Go 后端。
const request = axios.create({
  baseURL: '/api',
  timeout: 10000
})

export default request
