<template>
  <div class="login-page">
    <div class="login-glow"></div>
    <div class="login-card">
      <div class="brand">
        <div class="brand-mark">
          <img src="/favicon.ico" alt="logo" class="brand-logo" />
        </div>
        <div class="brand-text">
          <h1 class="brand-title">内网聊天室</h1>
          <p class="brand-sub">内网 · 打开浏览器即聊</p>
        </div>
      </div>

      <el-form label-position="top" @submit.prevent>
        <el-form-item label="用户名">
          <el-input v-model="username" placeholder="用户名" />
        </el-form-item>
        <el-form-item v-if="isRegister" label="昵称">
          <el-input v-model="nickname" placeholder="昵称（可选）" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="password" type="password" placeholder="密码至少 6 位" show-password />
        </el-form-item>
        <el-button type="primary" class="submit" :loading="loading" @click="onSubmit">
          {{ isRegister ? '注册' : '登录' }}
        </el-button>
        <el-button text class="toggle" @click="isRegister = !isRegister">
          {{ isRegister ? '已有账号？去登录' : '没有账号？去注册' }}
        </el-button>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()

const isRegister = ref(false)
const username = ref('')
const nickname = ref('')
const password = ref('')
const loading = ref(false)

async function onSubmit() {
  if (!username.value || !password.value) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    if (isRegister.value) {
      await auth.register(username.value, nickname.value, password.value)
      ElMessage.success('注册成功')
    } else {
      await auth.login(username.value, password.value)
      ElMessage.success('登录成功')
    }
    router.push({ name: 'chat' })
  } catch {
    // 错误已由请求拦截器统一提示
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  background: var(--bg-canvas);
  padding: 24px;
  overflow: hidden;
}
/* 克制的一束金色光晕，只作为空间感，不铺满 */
.login-glow {
  position: absolute;
  top: -20%;
  right: -10%;
  width: 480px;
  height: 480px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(255, 192, 0, 0.08) 0%, transparent 65%);
  pointer-events: none;
}
.login-card {
  position: relative;
  width: 380px;
  background: var(--surface);
  border: 1px solid var(--border-strong);
  border-radius: var(--radius-panel);
  padding: 32px;
  box-shadow: 0 24px 64px rgba(0, 0, 0, 0.7);
}
/* Art Deco：顶部金色细线 */
.login-card::before {
  content: '';
  position: absolute;
  top: -1px;
  left: 32px;
  right: 32px;
  height: 2px;
  background: linear-gradient(90deg, transparent, var(--gold) 20%, var(--gold) 80%, transparent);
  opacity: 0.7;
  border-radius: 2px;
}
.brand {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 28px;
}
.brand-mark {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  border-radius: var(--radius-button);
  border: 1px solid rgba(255, 192, 0, 0.35);
  background: rgba(255, 192, 0, 0.06);
  color: var(--gold);
  flex-shrink: 0;
  overflow: hidden;
}
.brand-logo {
  width: 26px;
  height: 26px;
  object-fit: contain;
}
.brand-title {
  font-size: 20px;
  font-weight: 600;
  margin: 0;
  color: var(--text);
  letter-spacing: 0.02em;
}
.brand-sub {
  color: var(--text-dim);
  font-size: 12px;
  margin: 4px 0 0;
}
.submit {
  width: 100%;
  margin-top: 4px;
  height: 42px;
}
.toggle {
  width: 100%;
  margin-left: 0;
  margin-top: 10px;
  color: var(--text-secondary);
  transition: color var(--dur-hover) var(--ease-productive);
}
.toggle:hover {
  color: var(--gold);
}

:deep(.el-form-item__label) {
  color: var(--text-secondary);
  font-size: 13px;
}
</style>
