<template>
  <div class="chat-page">
    <div class="header">
      <span class="greet">你好，{{ auth.user?.nickname || auth.user?.username }}</span>
      <el-button size="small" @click="onLogout">退出登录</el-button>
    </div>
    <el-empty description="聊天界面开发中（Phase 6 接入 WebSocket 后实现）" />
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()

onMounted(async () => {
  try {
    await auth.fetchMe()
  } catch {
    // 拉取失败由拦截器处理
  }
})

function onLogout() {
  auth.clear()
  router.push({ name: 'login' })
}
</script>

<style scoped>
.chat-page {
  height: 100vh;
  display: flex;
  flex-direction: column;
}
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 20px;
  border-bottom: 1px solid #e4e7ed;
}
.greet {
  font-size: 16px;
}
</style>
