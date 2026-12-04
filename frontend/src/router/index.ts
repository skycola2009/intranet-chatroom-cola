import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'landing',
      component: () => import('@/views/LandingView.vue')
    },
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/LoginView.vue')
    },
    {
      path: '/chat',
      name: 'chat',
      component: () => import('@/views/ChatView.vue')
    },
    {
      path: '/admin',
      name: 'admin',
      component: () => import('@/views/AdminView.vue')
    }
  ]
})

// 路由守卫：首屏与登录页公开；其余页面未登录跳转登录页。
// 已登录访问登录页时直接进入聊天页。
router.beforeEach((to) => {
  const token = localStorage.getItem('token')
  const isPublic = to.name === 'landing' || to.name === 'login'
  if (!isPublic && !token) {
    return { name: 'login' }
  }
  if (to.name === 'login' && token) {
    return { name: 'chat' }
  }
})

export default router
