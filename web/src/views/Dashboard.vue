<template>
  <div class="dashboard">
    <div class="readings">
      <router-link to="/configs" class="reading link">
        <div class="value">{{ enabledCount }}<span class="of"> / {{ mappings.length }}</span></div>
        <div class="label">启用的映射</div>
      </router-link>
      <router-link to="/tasks" class="reading link">
        <div class="value" :class="{ live: runningCount > 0 }">{{ runningCount }}</div>
        <div class="label">运行中</div>
      </router-link>
      <router-link to="/tasks" class="reading link">
        <div class="value">{{ taskTotal.toLocaleString('zh-CN') }}</div>
        <div class="label">累计任务</div>
      </router-link>
      <div class="reading">
        <div class="value">{{ uptime }}</div>
        <div class="label">运行时间　{{ version }}</div>
      </div>
    </div>

    <section class="block">
      <div class="block-head">
        <h2>媒体库</h2>
        <router-link to="/configs" class="more">管理映射</router-link>
      </div>
      <div class="libraries">
        <router-link
          v-for="m in mappings"
          :key="m.id"
          to="/configs"
          class="library"
          :class="{ off: !m.enabled }"
          :style="mappingColorVars(m.id)"
        >
          <span class="hue-bar" aria-hidden="true"></span>
          <div class="lib-main">
            <div class="lib-name">{{ m.name }}</div>
            <div class="lib-last">{{ lastRunText(m) }}</div>
          </div>
          <RunBars :runs="m.recent_runs || []" />
        </router-link>
        <el-empty v-if="mappingsLoaded && !mappings.length" description="暂无配置">
          <el-button type="primary" @click="$router.push('/configs')">新增映射</el-button>
        </el-empty>
      </div>
    </section>

    <section class="block">
      <div class="block-head">
        <h2>最近任务</h2>
        <router-link to="/tasks" class="more">全部任务</router-link>
      </div>
      <div class="panel">
        <el-table :data="recentTasks" style="width: 100%" @row-click="() => $router.push('/tasks')">
          <el-table-column label="映射" min-width="130">
            <template #default="scope">
              <span class="who" :style="colorByName(scope.row.config_name)">
                <span class="swatch"></span>{{ scope.row.config_name }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="模式" width="80">
            <template #default="scope">{{ modeText(scope.row.mode) }}</template>
          </el-table-column>
          <el-table-column label="状态" width="110">
            <template #default="scope">
              <el-tag :type="taskStatus(scope.row).type" size="small">{{ taskStatus(scope.row).text }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="文件" min-width="220">
            <template #default="scope">
              <TaskFileStats :task="scope.row" />
            </template>
          </el-table-column>
          <el-table-column label="开始时间" width="170">
            <template #default="scope">{{ formatTime(scope.row.started_at) }}</template>
          </el-table-column>
          <el-table-column label="耗时" width="90">
            <template #default="scope">{{ calculateDuration(scope.row.started_at, scope.row.completed_at) }}</template>
          </el-table-column>
          <template #empty>
            <el-empty description="暂无任务记录" />
          </template>
        </el-table>
      </div>
    </section>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import api from '../api'
import RunBars from '../components/RunBars.vue'
import TaskFileStats from '../components/TaskFileStats.vue'
import { useAutoRefresh } from '../composables/useAutoRefresh'
import { mappingStore, refreshMappings, colorByName } from '../stores/mappings'
import { mappingColorVars } from '../utils/mappingColor'
import { modeText, taskStatus, hasRunning, formatTime, calculateDuration } from '../utils/task'

const mappings = computed(() => mappingStore.list)
const mappingsLoaded = computed(() => mappingStore.loaded)
const enabledCount = computed(() => mappings.value.filter(m => m.enabled).length)
const runningCount = computed(() => mappings.value.filter(m => m.recent_runs?.at(-1)?.status === 'running').length)

const recentTasks = ref([])
const taskTotal = ref(0)
const version = ref('')
const uptime = ref('-')

let uptimeSeconds = 0
let uptimeInterval = null

const formatUptime = (seconds) => {
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  if (days > 0) return `${days}d ${hours}h`
  if (hours > 0) return `${hours}h ${minutes}m`
  return `${minutes}m`
}

const lastRunText = (m) => {
  if (!m.enabled) return '已停用'
  const last = m.recent_runs?.at(-1)
  if (!last) return '尚未运行'
  if (last.status === 'running') return '正在运行'
  return `上次 ${formatTime(last.started_at)}`
}

const loadLive = async () => {
  const [tasksData] = await Promise.all([api.listTasks(1, 8), refreshMappings()])
  recentTasks.value = tasksData.tasks || []
  taskTotal.value = tasksData.total || 0
}

// 有运行中的任务时自动刷新任务与运行柱
const { scheduleIf } = useAutoRefresh(() => refresh({ silent: true }))

const refresh = async ({ silent = false } = {}) => {
  try {
    await loadLive()
  } catch (error) {
    console.error('Failed to load dashboard:', error)
    if (!silent) ElMessage.error(`加载数据失败：${error.message}`)
  } finally {
    scheduleIf(hasRunning(recentTasks.value) || runningCount.value > 0)
  }
}

const loadStatus = async () => {
  try {
    const status = await api.getStatus()
    version.value = status.version
    uptimeSeconds = status.uptime
    uptime.value = formatUptime(uptimeSeconds)
  } catch (error) {
    console.error('Failed to load status:', error)
  }
}

onMounted(() => {
  refresh()
  loadStatus()
  // 运行时间按分钟展示，每分钟本地递增一次即可
  uptimeInterval = setInterval(() => {
    uptimeSeconds += 60
    uptime.value = formatUptime(uptimeSeconds)
  }, 60000)
})

onUnmounted(() => {
  if (uptimeInterval) clearInterval(uptimeInterval)
})
</script>

<style scoped>
/* ---------- 读数条 ---------- */
.readings {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  margin-bottom: 24px;
}

.reading {
  padding: 14px 18px;
  border-right: 1px solid var(--line);
  color: var(--text);
  text-decoration: none;
  min-width: 0;
}

.reading:last-child {
  border-right: none;
}

.reading.link:hover {
  background: var(--panel-subtle);
}

.value {
  font-size: 22px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.value.live {
  color: var(--brand);
}

.of {
  font-size: 14px;
  font-weight: 400;
  color: var(--muted);
}

.label {
  margin-top: 4px;
  font-size: 13px;
  color: var(--muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

@media (max-width: 768px) {
  .readings {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .reading:nth-child(2) {
    border-right: none;
  }

  .reading:nth-child(-n + 2) {
    border-bottom: 1px solid var(--line);
  }
}

/* ---------- 区块 ---------- */
.block {
  margin-bottom: 24px;
}

.block-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-bottom: 10px;
}

.block-head h2 {
  font-size: 15px;
  font-weight: 600;
  margin: 0;
}

.more {
  font-size: 13px;
  color: var(--brand);
  text-decoration: none;
}

.more:hover {
  text-decoration: underline;
}

/* ---------- 媒体库概览 ---------- */
.libraries {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 10px;
}

.library {
  display: grid;
  grid-template-columns: 4px minmax(0, 1fr) auto;
  gap: 14px;
  align-items: center;
  padding: 12px 14px 12px 0;
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  overflow: hidden;
  color: var(--text);
  text-decoration: none;
}

.library:hover {
  border-color: var(--hue);
}

.hue-bar {
  align-self: stretch;
  background: var(--hue);
}

.lib-main {
  min-width: 0;
}

.lib-name {
  font-weight: 600;
  color: var(--hue-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.lib-last {
  margin-top: 3px;
  font-size: 12px;
  color: var(--muted);
}

.library.off .hue-bar {
  background: var(--line);
}

.library.off .lib-name {
  color: var(--muted);
}

.library.off :deep(.run-bars) {
  opacity: 0.4;
}

.libraries .el-empty {
  grid-column: 1 / -1;
}

/* ---------- 最近任务 ---------- */
.panel {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  padding: 4px 16px 8px;
}

.who {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  color: var(--hue-text);
}

.swatch {
  width: 8px;
  height: 8px;
  border-radius: 2px;
  background: var(--hue);
  flex: none;
}

:deep(.el-table__row) {
  cursor: pointer;
}
</style>
