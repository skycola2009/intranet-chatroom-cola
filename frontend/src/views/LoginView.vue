<template>
  <div class="login-page">
    <el-card class="login-card">
      <template #header>
        <h2 class="title">内网聊天室</h2>
      </template>
      <el-form label-position="top" @submit.prevent>
        <el-form-item label="用户名">
          <el-input v-model="username" placeholder="请输入用户名" />
        </el-form-item>
        <el-form-item v-if="isRegister" label="昵称">
          <el-input v-model="nickname" placeholder="昵称（可选，默认同用户名）" />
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
    </el-card>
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
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100vh;
  background: #f0f2f5;
}
.login-card {
  width: 360px;
}
.title {
  margin: 0;
  text-align: center;
}
.submit {
  width: 100%;
}
.toggle {
  width: 100%;
  margin-left: 0;
}
</style>
