<template>
  <div class="login-page">
    <el-card class="login-card">
      <template #header>
        <h2 class="title">内网聊天室</h2>
      </template>
      <el-form label-position="top">
        <el-form-item label="用户名">
          <el-input v-model="username" placeholder="请输入用户名" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="password" type="password" placeholder="请输入密码" show-password />
        </el-form-item>
        <el-button type="primary" class="submit" @click="onLogin">登录 / 注册（开发中）</el-button>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const username = ref('')
const password = ref('')

function onLogin() {
  // TODO: 接入后端登录接口（Phase 4）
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
</style>
