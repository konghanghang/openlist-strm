<template>
  <el-config-provider :locale="zhCn">
    <router-view v-if="route.meta.public" />
    <div v-else-if="authState.loaded" class="shell" :class="{ narrow: isNarrow }">
      <aside class="sidebar">
        <div class="brand">
          <span class="mark" aria-hidden="true"><i></i><i></i><i></i></span>
          <span v-if="!isNarrow" class="brand-name">OpenList-STRM</span>
        </div>

        <nav class="nav" aria-label="主导航">
          <router-link
            v-for="item in navItems"
            :key="item.path"
            :to="item.path"
            class="nav-link"
            :class="{ active: route.path === item.path }"
            :title="item.label"
          >
            <el-icon><component :is="item.icon" /></el-icon>
            <span v-if="!isNarrow">{{ item.label }}</span>
          </router-link>
        </nav>

        <div v-if="!isNarrow && mappingStore.list.length" class="libraries">
          <div class="libraries-title">媒体库</div>
          <router-link
            v-for="m in mappingStore.list"
            :key="m.id"
            to="/configs"
            class="library"
            :class="{ disabled: !m.enabled }"
            :style="mappingColorVars(m.id)"
            :title="m.enabled ? m.name : `${m.name}（已停用）`"
          >
            <span class="swatch"></span>
            <span class="library-name">{{ m.name }}</span>
          </router-link>
        </div>
      </aside>

      <div class="content">
        <header class="topbar">
          <h1 class="page-title">{{ pageTitle }}</h1>
          <div class="topbar-actions">
            <ApiTokenSetting v-if="!authState.enabled" />
            <el-dropdown v-if="authState.authenticated" trigger="click" @command="handleUserCommand">
              <el-button class="user-button">
                <el-icon><UserFilled /></el-icon>
                <span v-if="!isNarrow">{{ authState.username }}</span>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="logout">
                    <el-icon><SwitchButton /></el-icon>退出登录
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </header>
        <main class="main">
          <router-view />
        </main>
      </div>
    </div>
  </el-config-provider>
</template>

<script setup>
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Odometer, List, Setting, UserFilled, SwitchButton } from '@element-plus/icons-vue'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import ApiTokenSetting from './components/ApiTokenSetting.vue'
import { useNarrow } from './composables/useBreakpoint'
import { authState, logout } from './auth'
import { mappingStore, ensureMappings } from './stores/mappings'
import { mappingColorVars } from './utils/mappingColor'

const route = useRoute()
const router = useRouter()
const isNarrow = useNarrow()

const navItems = [
  { path: '/', label: '仪表盘', icon: Odometer },
  { path: '/configs', label: '映射配置', icon: Setting },
  { path: '/tasks', label: '任务', icon: List }
]

const pageTitle = computed(() => navItems.find(item => item.path === route.path)?.label || 'OpenList-STRM')

const handleUserCommand = async (command) => {
  if (command !== 'logout') return
  try {
    await logout()
    router.replace('/login')
  } catch (error) {
    ElMessage.error(`退出登录失败：${error.message}`)
  }
}

// 等路由解析到实际页面后再加载映射，避免在登录页或鉴权前发请求
watch(() => route.name, (name) => {
  if (name && !route.meta.public) {
    ensureMappings().catch(err => console.error('Failed to load mappings:', err))
  }
}, { immediate: true })
</script>

<style scoped>
.shell {
  display: grid;
  grid-template-columns: 208px minmax(0, 1fr);
  min-height: 100vh;
}

.shell.narrow {
  grid-template-columns: 60px minmax(0, 1fr);
}

/* ---------- 侧边栏 ---------- */
.sidebar {
  background: var(--panel);
  border-right: 1px solid var(--line);
  padding: 18px 12px;
  display: flex;
  flex-direction: column;
  gap: 18px;
  position: sticky;
  top: 0;
  height: 100vh;
  overflow-y: auto;
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 2px 8px;
  font-weight: 600;
  font-size: 15px;
  white-space: nowrap;
}

.narrow .brand {
  justify-content: center;
  padding: 2px 0;
}

/* 标志：三根高低不同的色条，对应映射颜色色板的前三色 */
.mark {
  display: inline-flex;
  align-items: flex-end;
  gap: 3px;
  height: 18px;
}

.mark i {
  display: block;
  width: 5px;
  border-radius: 2px;
}

.mark i:nth-child(1) { height: 10px; background: #0F9D8A; }
.mark i:nth-child(2) { height: 18px; background: #7A5AF8; }
.mark i:nth-child(3) { height: 13px; background: #D9850F; }

.nav {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.nav-link {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border-radius: var(--radius);
  color: var(--muted);
  text-decoration: none;
  font-size: 14px;
}

.narrow .nav-link {
  justify-content: center;
  padding: 10px 0;
}

.nav-link:hover {
  color: var(--text);
  background: var(--panel-subtle);
}

.nav-link.active {
  color: var(--brand);
  background: var(--brand-soft);
  font-weight: 600;
}

.libraries {
  display: flex;
  flex-direction: column;
  gap: 1px;
}

.libraries-title {
  font-size: 12px;
  color: var(--muted);
  padding: 0 10px 6px;
}

.library {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px 10px;
  border-radius: var(--radius);
  color: var(--text);
  text-decoration: none;
  font-size: 13px;
  min-width: 0;
}

.library:hover {
  background: var(--panel-subtle);
}

.library.disabled {
  color: var(--muted);
}

.swatch {
  width: 8px;
  height: 8px;
  border-radius: 2px;
  background: var(--hue);
  flex: none;
}

.library.disabled .swatch {
  opacity: 0.45;
}

.library-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* ---------- 内容区 ---------- */
.content {
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 18px 28px 0;
}

.page-title {
  font-size: 20px;
  font-weight: 600;
  margin: 0;
}

.topbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.user-button .el-icon + span {
  margin-left: 6px;
}

.main {
  padding: 18px 28px 32px;
  min-width: 0;
}

.narrow .topbar {
  padding: 14px 12px 0;
}

.narrow .page-title {
  font-size: 18px;
}

.narrow .main {
  padding: 14px 12px 24px;
}
</style>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}
</style>
