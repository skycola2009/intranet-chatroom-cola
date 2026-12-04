<template>
  <el-container class="admin-layout">
    <el-aside width="216px" class="admin-aside">
      <div class="admin-brand">
        <div class="brand-mark"><img src="/favicon.ico" alt="logo" class="brand-logo" /></div>
        <span class="brand-title">管理后台</span>
      </div>
      <el-menu :default-active="activeTab" class="admin-menu" @select="onSelectTab">
        <el-menu-item index="dashboard">
          <BarChart3 :size="16" :stroke-width="1.5" class="menu-icon" />
          <span>统计大屏</span>
        </el-menu-item>
        <el-menu-item index="users">
          <Users :size="16" :stroke-width="1.5" class="menu-icon" />
          <span>用户管理</span>
        </el-menu-item>
        <el-menu-item index="groups">
          <MessagesSquare :size="16" :stroke-width="1.5" class="menu-icon" />
          <span>群组管理</span>
        </el-menu-item>
        <el-menu-item index="messages">
          <MessageSquare :size="16" :stroke-width="1.5" class="menu-icon" />
          <span>消息管理</span>
        </el-menu-item>
        <el-menu-item index="logs">
          <ScrollText :size="16" :stroke-width="1.5" class="menu-icon" />
          <span>操作日志</span>
        </el-menu-item>
      </el-menu>
      <el-button class="back-btn" text @click="openPasswordDialog">
        <Lock :size="15" :stroke-width="1.5" />
        <span>修改密码</span>
      </el-button>
      <el-button class="back-btn" text @click="router.push({ name: 'chat' })">
        <ArrowLeft :size="15" :stroke-width="1.5" />
        <span>返回聊天</span>
      </el-button>
    </el-aside>

    <el-main class="admin-main">
      <!-- 统计大屏 -->
      <template v-if="activeTab === 'dashboard'">
        <div class="stat-cards">
          <div class="stat-card">
            <div class="stat-label">注册用户</div>
            <div class="stat-num">{{ stats.users }}</div>
          </div>
          <div class="stat-card">
            <div class="stat-label">在线用户</div>
            <div class="stat-num gold">{{ stats.onlineUsers }}</div>
          </div>
          <div class="stat-card">
            <div class="stat-label">群组数</div>
            <div class="stat-num">{{ stats.groups }}</div>
          </div>
          <div class="stat-card">
            <div class="stat-label">消息总数</div>
            <div class="stat-num">{{ stats.messages }}</div>
          </div>
        </div>
        <div class="chart-card">
          <div class="chart-title">近 7 天消息趋势</div>
          <div ref="chartEl" class="chart"></div>
        </div>
      </template>

      <!-- 用户管理 -->
      <template v-else-if="activeTab === 'users'">
        <div class="toolbar">
          <el-input v-model="userKeyword" placeholder="搜索用户名或昵称" style="width: 240px" @keyup.enter="loadUsers" />
          <el-button type="primary" @click="loadUsers">搜索</el-button>
        </div>
        <el-table :data="users" border>
          <el-table-column prop="id" label="ID" width="60" />
          <el-table-column label="用户名" min-width="150">
            <template #default="{ row }">
              <span>{{ row.username }}</span>
              <el-tag v-if="row.isSystem" size="small" type="warning" class="sys-tag">系统账号</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="nickname" label="昵称" min-width="100" />
          <el-table-column label="角色" width="110">
            <template #default="{ row }">{{ roleLabel(row.role) }}</template>
          </el-table-column>
          <el-table-column label="在线" width="80">
            <template #default="{ row }">
              <el-tag :type="row.online ? 'success' : 'info'" size="small">{{ row.online ? '在线' : '离线' }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="90">
            <template #default="{ row }">
              <el-tag :type="row.status === 'normal' ? 'success' : 'danger'" size="small">{{ row.status === 'normal' ? '正常' : '已封禁' }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="最近登录IP" width="130">
            <template #default="{ row }">{{ row.lastLoginIp || '—' }}</template>
          </el-table-column>
          <el-table-column label="操作" width="340">
            <template #default="{ row }">
              <template v-if="!row.isSystem">
                <el-button size="small" :type="row.status === 'normal' ? 'warning' : 'success'" @click="toggleStatus(row)">
                  {{ row.status === 'normal' ? '封禁' : '解封' }}
                </el-button>
                <el-button size="small" @click="resetPwd(row)">重置密码</el-button>
                <el-button size="small" @click="setRole(row)">设角色</el-button>
                <el-button size="small" type="danger" @click="deleteUser(row)">删除</el-button>
              </template>
              <span v-else class="sys-hint">系统账号不可操作</span>
            </template>
          </el-table-column>
        </el-table>
      </template>

      <!-- 群组管理 -->
      <template v-else-if="activeTab === 'groups'">
        <el-table :data="groups" border>
          <el-table-column prop="id" label="ID" width="60" />
          <el-table-column prop="name" label="群名称" min-width="140" />
          <el-table-column prop="ownerId" label="群主ID" width="90" />
          <el-table-column prop="description" label="简介" show-overflow-tooltip />
          <el-table-column label="操作" width="160">
            <template #default="{ row }">
              <el-button size="small" @click="openGroupMembers(row)">成员</el-button>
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

    <!-- 群成员 -->
    <el-dialog v-model="groupMembersDialog" title="群成员" width="440px">
      <div v-for="m in groupMembers" :key="m.userId" class="member-row">
        <UserAvatar :src="m.user?.avatar" :name="m.user?.nickname || m.user?.username" :size="28" />
        <span class="member-name">{{ m.user?.nickname || m.user?.username }}</span>
        <el-tag size="small" :type="m.role === 'owner' ? 'danger' : m.role === 'admin' ? 'warning' : 'info'">
          {{ memberRoleLabel(m.role) }}
        </el-tag>
        <el-tag v-if="m.mutedUntil > Date.now() / 1000" size="small" type="warning">已禁言</el-tag>
      </div>
      <el-empty v-if="!groupMembers.length" :image-size="40" description="暂无成员" />
    </el-dialog>

    <!-- 修改自己的密码（系统超级管理员也在此修改） -->
    <el-dialog v-model="passwordDialog" title="修改我的密码" width="380px">
      <el-form label-position="top">
        <el-form-item label="原密码">
          <el-input v-model="oldPwd" type="password" show-password placeholder="当前密码" />
        </el-form-item>
        <el-form-item label="新密码">
          <el-input v-model="newPwd" type="password" show-password placeholder="至少 6 位" />
        </el-form-item>
        <el-form-item label="确认新密码">
          <el-input v-model="confirmPwd" type="password" show-password placeholder="再次输入新密码" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="passwordDialog = false">取消</el-button>
        <el-button type="primary" @click="submitPassword">确定</el-button>
      </template>
    </el-dialog>
  </el-container>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import * as echarts from 'echarts'
import { BarChart3, Users, MessagesSquare, MessageSquare, ScrollText, ArrowLeft, Lock } from 'lucide-vue-next'
import UserAvatar from '@/components/UserAvatar.vue'
import { useAuthStore } from '@/stores/auth'
import { changePasswordApi } from '@/api/auth'
import { listGroupMembersApi } from '@/api/group'
import {
  adminStatsApi,
  adminListUsersApi,
  adminSetUserStatusApi,
  adminResetPasswordApi,
  adminSetUserRoleApi,
  adminDeleteUserApi,
  adminListGroupsApi,
  adminDisbandGroupApi,
  adminListMessagesApi,
  adminDeleteMessageApi,
  adminListLogsApi,
  type AdminStats,
  type AdminUser
} from '@/api/admin'
import type { Group, Message, AdminLog, GroupMember } from '@/types'

const router = useRouter()
const auth = useAuthStore()

const activeTab = ref('dashboard')
const chartEl = ref<HTMLElement | null>(null)
let chart: echarts.ECharts | null = null

const stats = ref<AdminStats>({ users: 0, groups: 0, messages: 0, onlineUsers: 0, messageTrend: [] })
const users = ref<AdminUser[]>([])
const groups = ref<Group[]>([])
const messages = ref<Message[]>([])
const logs = ref<AdminLog[]>([])
const userKeyword = ref('')
const msgKeyword = ref('')
const groupMembersDialog = ref(false)
const groupMembers = ref<GroupMember[]>([])

const passwordDialog = ref(false)
const oldPwd = ref('')
const newPwd = ref('')
const confirmPwd = ref('')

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
    backgroundColor: 'transparent',
    tooltip: { trigger: 'axis', backgroundColor: '#1a1a1a', borderColor: '#2a2a2a', textStyle: { color: '#ffffff' } },
    grid: { left: 40, right: 20, top: 20, bottom: 32 },
    xAxis: {
      type: 'category',
      data: stats.value.messageTrend.map((t) => t.date),
      axisLine: { lineStyle: { color: '#1f1f1f' } },
      axisTick: { show: false },
      axisLabel: { color: '#6a6a6a' }
    },
    yAxis: {
      type: 'value',
      minInterval: 1,
      splitLine: { lineStyle: { color: '#1f1f1f' } },
      axisLabel: { color: '#6a6a6a' }
    },
    series: [
      {
        type: 'line',
        data: stats.value.messageTrend.map((t) => t.count),
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        lineStyle: { width: 2, color: '#ffc000' },
        itemStyle: { color: '#ffc000', borderColor: '#1a1a1a', borderWidth: 2 },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(255,192,0,0.22)' },
            { offset: 1, color: 'rgba(255,192,0,0.01)' }
          ])
        }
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

async function toggleStatus(row: AdminUser) {
  const status = row.status === 'normal' ? 'banned' : 'normal'
  await adminSetUserStatusApi(row.id, status)
  ElMessage.success('操作成功')
  await loadUsers()
}

async function resetPwd(row: AdminUser) {
  const { value } = await ElMessageBox.prompt('请输入新密码（至少 6 位）', `重置 ${row.username} 的密码`, {
    inputType: 'password',
    inputValidator: (v) => (v && v.length >= 6) || '密码至少 6 位'
  })
  await adminResetPasswordApi(row.id, value)
  ElMessage.success('密码已重置')
}

async function setRole(row: AdminUser) {
  const { value } = await ElMessageBox.prompt('输入新角色（user / admin / super_admin）', `设置 ${row.username} 的角色`, {
    inputValue: row.role,
    inputValidator: (v) => ['user', 'admin', 'super_admin'].includes(v) || '角色不合法'
  })
  await adminSetUserRoleApi(row.id, value)
  ElMessage.success('角色已更新')
  await loadUsers()
}

async function deleteUser(row: AdminUser) {
  await ElMessageBox.confirm(
    `确定删除用户「${row.username}」？会同时清理其好友、群成员、消息等数据，且不可恢复。`,
    '删除账号',
    { type: 'warning' }
  )
  await adminDeleteUserApi(row.id)
  ElMessage.success('账号已删除')
  await loadUsers()
}

async function openGroupMembers(row: Group) {
  groupMembers.value = await listGroupMembersApi(row.id)
  groupMembersDialog.value = true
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

function memberRoleLabel(role: string) {
  return role === 'owner' ? '群主' : role === 'admin' ? '管理员' : '成员'
}

function openPasswordDialog() {
  oldPwd.value = ''
  newPwd.value = ''
  confirmPwd.value = ''
  passwordDialog.value = true
}

async function submitPassword() {
  if (!oldPwd.value) {
    ElMessage.warning('请输入原密码')
    return
  }
  if (newPwd.value.length < 6) {
    ElMessage.warning('新密码至少 6 位')
    return
  }
  if (newPwd.value !== confirmPwd.value) {
    ElMessage.warning('两次输入的新密码不一致')
    return
  }
  await changePasswordApi(oldPwd.value, newPwd.value)
  ElMessage.success('密码已修改')
  passwordDialog.value = false
}

function actionLabel(action: string) {
  const map: Record<string, string> = {
    set_status: '封禁/解封',
    reset_password: '重置密码',
    set_role: '设置角色',
    disband_group: '解散群',
    delete_message: '删除消息',
    delete_user: '删除账号'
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
  background: var(--bg-canvas);
}
.admin-aside {
  border-right: 1px solid var(--border);
  background: var(--bg-alt);
  display: flex;
  flex-direction: column;
}
.admin-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 20px 16px;
  border-bottom: 1px solid var(--border);
}
.brand-mark {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: 8px;
  border: 1px solid rgba(255, 192, 0, 0.3);
  background: rgba(255, 192, 0, 0.06);
  color: var(--gold);
  overflow: hidden;
}
.brand-logo {
  width: 22px;
  height: 22px;
  object-fit: contain;
}
.brand-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--text);
  letter-spacing: 0.02em;
}
.admin-menu {
  flex: 1;
  border-right: none;
  background: transparent;
}
.admin-menu :deep(.el-menu-item) {
  height: 40px;
  line-height: 40px;
  margin: 2px 8px;
  border-radius: 8px;
  color: var(--text-secondary);
}
.admin-menu :deep(.el-menu-item:hover) {
  background: var(--surface);
  color: var(--text);
}
.admin-menu :deep(.el-menu-item.is-active) {
  background: rgba(255, 192, 0, 0.08);
  color: var(--gold);
}
.admin-menu :deep(.el-menu-item.is-active)::before {
  content: '';
  position: absolute;
  left: 8px;
  top: 10px;
  bottom: 10px;
  width: 2px;
  border-radius: 2px;
  background: var(--gold);
}
.menu-icon {
  margin-right: 10px;
}
.back-btn {
  margin: 12px 16px 16px;
  color: var(--text-secondary);
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.admin-main {
  padding: 24px;
  overflow-y: auto;
  background: var(--bg-canvas);
}
.stat-cards {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 16px;
}
.stat-card {
  padding: 20px;
  border-radius: var(--radius-panel);
  background: var(--surface);
  border: 1px solid var(--border);
}
.stat-label {
  font-size: 12px;
  color: var(--text-dim);
  letter-spacing: 0.02em;
}
.stat-num {
  margin-top: 10px;
  font-size: 30px;
  font-weight: 500;
  line-height: 1;
  color: var(--text);
  font-variant-numeric: tabular-nums;
}
.stat-num.gold {
  color: var(--gold);
}
.chart-card {
  padding: 20px;
  border-radius: var(--radius-panel);
  background: var(--surface);
  border: 1px solid var(--border);
}
.chart-title {
  font-size: 13px;
  color: var(--text-secondary);
  margin-bottom: 12px;
  letter-spacing: 0.02em;
}
.chart {
  height: 320px;
}
.toolbar {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
}
.sys-tag {
  margin-left: 6px;
}
.sys-hint {
  color: var(--text-dim);
  font-size: 12px;
}
.member-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 0;
  color: var(--text-secondary);
}
.member-name {
  flex: 1;
}
</style>
