import { createRouter, createWebHistory } from 'vue-router'
import Dashboard from '../views/Dashboard.vue'
import Tasks from '../views/Tasks.vue'
import Configs from '../views/Configs.vue'
import Login from '../views/Login.vue'
import { authState, refreshAuthStatus, safeRedirect } from '../auth'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: Login,
    meta: { public: true }
  },
  {
    path: '/',
    name: 'Dashboard',
    component: Dashboard
  },
  {
    path: '/tasks',
    name: 'Tasks',
    component: Tasks
  },
  {
    path: '/configs',
    name: 'Configs',
    component: Configs
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 首次导航时查询登录状态；启用登录且未登录时跳转登录页
router.beforeEach(async (to) => {
  if (!authState.loaded) {
    try {
      await refreshAuthStatus()
    } catch (error) {
      console.error('Failed to load auth status:', error)
      authState.loaded = true
    }
  }

  const needLogin = authState.enabled && !authState.authenticated
  if (to.meta.public) {
    return needLogin ? true : safeRedirect(to.query.redirect)
  }
  if (needLogin) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  return true
})

export default router
