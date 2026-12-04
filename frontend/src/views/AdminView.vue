<template>
  <el-container class="admin-layout">
    <el-aside width="200px" class="admin-aside">
      <div class="admin-brand">
        <span class="brand-dot"></span>
        <span class="brand-title">管理后台</span>
      </div>
      <el-menu :default-active="activeTab" class="admin-menu" @select="onSelectTab">
        <el-menu-item index="dashboard">统计大屏</el-menu-item>
        <el-menu-item index="users">用户管理</el-menu-item>
        <el-menu-item index="groups">群组管理</el-menu-item>
        <el-menu-item index="messages">消息管理</el-menu-item>
        <el-menu-item index="logs">操作日志</el-menu-item>
      </el-menu>
      <el-button class="back-btn" text @click="router.push({ name: 'chat' })">← 返回聊天</el-button>
    </el-aside>

    <el-main class="admin-main">
      <!-- 统计大屏 -->
      <template v-if="activeTab === 'dashboard'">
        <div class="stat-cards">
          <el-card shadow="never" class="stat-card">
            <div class="stat-num">{{ stats.users }}</div>
            <div class="stat-label">注册用户</div>
          </el-card>
          <el-card shadow="never" class="stat-card">
            <div class="stat-num online">{{ stats.onlineUsers }}</div>
            <div class="stat-label">在线用户</div>
          </el-card>
          <el-card shadow="never" class="stat-card">
            <div class="stat-num">{{ stats.groups }}</div>
            <div class="stat-label">群组数</div>
          </el-card>
          <el-card shadow="never" class="stat-card">
            <div class="stat-num">{{ stats.messages }}</div>
            <div class="stat-label">消息总数</div>
          </el-card>
        </div>
        <el-card shadow="never" class="chart-card">
          <template #header><span class="chart-title">近 7 天消息趋势</span></template>
          <div ref="chartEl" class="chart"></div>
        </el-card>
      </template>

      <!-- 用户管理 -->
      <template v-else-if="activeTab === 'users'">
        <div class="toolbar">
          <el-input v-model="userKeyword" placeholder="搜索用户名或昵称" style="width: 240px" @keyup.enter="loadUsers" />
          <el-button type="primary" @click="loadUsers">搜索</el-button>
        </div>
        <el-table :data="users" border>
          <el-table-column prop="id" label="ID" width="60" />
          <el-table-column prop="username" label="用户名" />
          <el-table-column prop="nickname" label="昵称" />
          <el-table-column prop="role" label="角色" width="110">
            <template #default="{ row }">{{ roleLabel(row.role) }}</template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="90">
            <template #default="{ row }">
              <el-tag :type="row.status === 'normal' ? 'success' : 'danger'">{{ row.status === 'normal' ? '正常' : '已封禁' }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="280">
            <template #default="{ row }">
              <el-button size="small" :type="row.status === 'normal' ? 'warning' : 'success'" @click="toggleStatus(row)">
                {{ row.status === 'normal' ? '封禁' : '解封' }}
              </el-button>
              <el-button size="small" @click="resetPwd(row)">重置密码</el-button>
              <el-button size="small" @click="setRole(row)">设角色</el-button>
            </template>
          </el-table-column>
        </el-table>
      </template>

      <!-- 群组管理 -->
      <template v-else-if="activeTab === 'groups'">
        <el-table :data="groups" border>
          <el-table-column prop="id" label="ID" width="60" />
          <el-table-column prop="name" label="群名称" />
          <el-table-column prop="ownerId" label="群主ID" width="90" />
          <el-table-column prop="description" label="简介" show-overflow-tooltip />
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button size="small" type="danger" @click="disbandGroup(row)">解散</el-button>
            </template>
          </el-table-column>
        </el-table>
      </template>

      <!-- 消息管理 -->
      <template v-else-if="activeTab === 'messages'">
        <div class="toolbar">
          <el-input v-model="msgKeyword" placeholder="搜索消息内容" style="width: 240px" @keyup.enter="loadMessages" />
          <el-button type="primary" @click="loadMessages">搜索</el-button>
        </div>
        <el-table :data="messages" border>
          <el-table-column prop="id" label="ID" width="70" />
          <el-table-column prop="type" label="类型" width="80">
            <template #default="{ row }">{{ row.type === 'private' ? '私聊' : '群聊' }}</template>
          </el-table-column>
          <el-table-column prop="senderId" label="发送者ID" width="90" />
          <el-table-column prop="content" label="内容" show-overflow-tooltip />
          <el-table-column label="操作" width="90">
            <template #default="{ row }">
              <el-button size="small" type="danger" @click="deleteMessage(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </template>

      <!-- 操作日志 -->
      <template v-else>
        <el-table :data="logs" border>
          <el-table-column prop="id" label="ID" width="60" />
          <el-table-column prop="adminId" label="管理员ID" width="90" />
          <el-table-column prop="action" label="操作" width="140">
            <template #default="{ row }">{{ actionLabel(row.action) }}</template>
          </el-table-column>
          <el-table-column prop="targetType" label="对象" width="90" />
          <el-table-column prop="targetId" label="对象ID" width="80" />
          <el-table-column prop="detail" label="详情" />
          <el-table-column label="时间" width="170">
            <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
          </el-table-column>
        </el-table>
      </template>
    </el-main>
  </el-container>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import * as echarts from 'echarts'
import { useAuthStore } from '@/stores/auth'
import {
  adminStatsApi,
  adminListUsersApi,
  adminSetUserStatusApi,
  adminResetPasswordApi,
  adminSetUserRoleApi,
  adminListGroupsApi,
  adminDisbandGroupApi,
  adminListMessagesApi,
  adminDeleteMessageApi,
  adminListLogsApi,
  type AdminStats
} from '@/api/admin'
import type { User, Group, Message, AdminLog } from '@/types'

const router = useRouter()
const auth = useAuthStore()

const activeTab = ref('dashboard')
const chartEl = ref<HTMLElement | null>(null)
let chart: echarts.ECharts | null = null

const stats = ref<AdminStats>({ users: 0, groups: 0, messages: 0, onlineUsers: 0, messageTrend: [] })
const users = ref<User[]>([])
const groups = ref<Group[]>([])
const messages = ref<Message[]>([])
const logs = ref<AdminLog[]>([])
const userKeyword = ref('')
const msgKeyword = ref('')

onMounted(async () => {
  try {
    await auth.fetchMe()
  } catch {
    // 拦截器已处理
  }
  if (auth.user?.role !== 'admin' && auth.user?.role !== 'super_admin') {
    router.push({ name: 'chat' })
    return
  }
  await loadDashboard()
  await Promise.all([loadUsers(), loadGroups(), loadMessages(), loadLogs()])
})

onBeforeUnmount(() => {
  chart?.dispose()
})

function onSelectTab(tab: string) {
  activeTab.value = tab
  if (tab === 'dashboard') nextTick(renderChart)
}

async function loadDashboard() {
  stats.value = await adminStatsApi()
  await nextTick()
  renderChart()
}

function renderChart() {
  if (!chartEl.value) return
  chart?.dispose()
  chart = echarts.init(chartEl.value)
  chart.setOption({
    tooltip: { trigger: 'axis' },
    grid: { left: 40, right: 16, top: 16, bottom: 32 },
    xAxis: {
      type: 'category',
      data: stats.value.messageTrend.map((t) => t.date),
      axisLine: { lineStyle: { color: 'rgba(31,27,22,0.12)' } },
      axisTick: { show: false },
      axisLabel: { color: '#8a8275' }
    },
    yAxis: {
      type: 'value',
      minInterval: 1,
      splitLine: { lineStyle: { color: 'rgba(31,27,22,0.06)' } },
      axisLabel: { color: '#8a8275' }
    },
    series: [
      {
        type: 'line',
        data: stats.value.messageTrend.map((t) => t.count),
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: { width: 2, color: '#356b5c' },
        itemStyle: { color: '#356b5c' },
        areaStyle: { color: 'rgba(53,107,92,0.10)' }
      }
    ]
  })
}

async function loadUsers() {
  const res = await adminListUsersApi({ q: userKeyword.value, limit: 100 })
  users.value = res.items
}

async function loadGroups() {
  const res = await adminListGroupsApi({ limit: 100 })
  groups.value = res.items
}

async function loadMessages() {
  const res = await adminListMessagesApi({ q: msgKeyword.value, limit: 100 })
  messages.value = res.items
}

async function loadLogs() {
  logs.value = await adminListLogsApi(50)
}

async function toggleStatus(row: User) {
  const status = row.status === 'normal' ? 'banned' : 'normal'
  await adminSetUserStatusApi(row.id, status)
  ElMessage.success('操作成功')
  await loadUsers()
}

async function resetPwd(row: User) {
  const { value } = await ElMessageBox.prompt('请输入新密码（至少 6 位）', `重置 ${row.username} 的密码`, {
    inputType: 'password',
    inputValidator: (v) => (v && v.length >= 6) || '密码至少 6 位'
  })
  await adminResetPasswordApi(row.id, value)
  ElMessage.success('密码已重置')
}

async function setRole(row: User) {
  const { value } = await ElMessageBox.prompt('输入新角色（user / admin / super_admin）', `设置 ${row.username} 的角色`, {
    inputValue: row.role,
    inputValidator: (v) => ['user', 'admin', 'super_admin'].includes(v) || '角色不合法'
  })
  await adminSetUserRoleApi(row.id, value)
  ElMessage.success('角色已更新')
  await loadUsers()
}

async function disbandGroup(row: Group) {
  await ElMessageBox.confirm(`确定解散群「${row.name}」？`, '提示', { type: 'warning' })
  await adminDisbandGroupApi(row.id)
  ElMessage.success('群已解散')
  await loadGroups()
}

async function deleteMessage(row: Message) {
  await ElMessageBox.confirm('确定删除该消息？', '提示', { type: 'warning' })
  await adminDeleteMessageApi(row.id)
  ElMessage.success('消息已删除')
  await loadMessages()
}

function roleLabel(role: string) {
  return role === 'super_admin' ? '超级管理员' : role === 'admin' ? '管理员' : '普通用户'
}

function actionLabel(action: string) {
  const map: Record<string, string> = {
    set_status: '封禁/解封',
    reset_password: '重置密码',
    set_role: '设置角色',
    disband_group: '解散群',
    delete_message: '删除消息'
  }
  return map[action] || action
}

function formatTime(ts: number) {
  const d = new Date(ts * 1000)
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}
</script>

<style scoped>
.admin-layout {
  height: 100vh;
}
.admin-aside {
  border-right: 1px solid var(--border);
  background: var(--surface);
  display: flex;
  flex-direction: column;
}
.admin-brand {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 20px 16px;
}
.brand-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: var(--online);
}
.brand-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
}
.admin-menu {
  flex: 1;
  border-right: none;
  background: transparent;
}
.admin-menu :deep(.el-menu-item) {
  height: 36px;
  line-height: 36px;
  color: var(--text-secondary);
}
.admin-menu :deep(.el-menu-item.is-active) {
  background: var(--accent-soft);
  color: var(--accent);
}
.back-btn {
  margin: 16px;
  color: var(--text-secondary);
}
.admin-main {
  padding: 24px;
  overflow-y: auto;
  background: var(--bg);
}
.stat-cards {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 16px;
}
.stat-card {
  border: 1px solid var(--border);
  border-radius: 12px;
  box-shadow: var(--shadow-sm);
}
.stat-num {
  font-size: 30px;
  font-weight: 500;
  color: var(--text-primary);
  font-variant-numeric: tabular-nums;
  line-height: 1;
}
.stat-num.online {
  color: var(--online);
}
.stat-label {
  color: var(--text-muted);
  margin-top: 8px;
  font-size: 13px;
}
.chart-card {
  border: 1px solid var(--border);
  border-radius: 12px;
  box-shadow: var(--shadow-sm);
}
.chart-title {
  color: var(--text-primary);
  font-weight: 500;
}
.chart {
  height: 320px;
}
.toolbar {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
}
</style>
