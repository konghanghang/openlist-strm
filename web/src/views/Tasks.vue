<template>
  <div class="tasks">
    <div class="toolbar">
      <span class="summary">共 {{ total }} 条记录</span>
      <el-button @click="loadTasks()">
        <el-icon><Refresh /></el-icon>刷新
      </el-button>
    </div>

    <div class="panel">
      <el-table
        :data="tasks"
        v-loading="loading"
        style="width: 100%"
        @row-click="showTaskDetail"
      >
        <el-table-column prop="task_id" label="任务ID" width="110">
          <template #default="scope">
            <el-tooltip :content="scope.row.task_id" placement="top">
              <span class="task-id">{{ shortTaskId(scope.row.task_id) }}</span>
            </el-tooltip>
          </template>
        </el-table-column>

        <el-table-column prop="config_name" label="映射" min-width="130">
          <template #default="scope">
            <span class="who" :style="colorByName(scope.row.config_name)">
              <span class="swatch"></span>{{ scope.row.config_name }}
            </span>
          </template>
        </el-table-column>

        <el-table-column prop="mode" label="模式" width="90">
          <template #default="scope">
            <el-tag size="small" :type="scope.row.mode === 'full' ? 'warning' : ''">
              {{ modeText(scope.row.mode) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column prop="status" label="状态" width="110">
          <template #default="scope">
            <el-tag :type="taskStatus(scope.row).type" size="small">
              {{ taskStatus(scope.row).text }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column label="文件统计" min-width="260">
          <template #default="scope">
            <TaskFileStats :task="scope.row" />
          </template>
        </el-table-column>

        <el-table-column prop="started_at" label="开始时间" width="170">
          <template #default="scope">
            {{ formatTime(scope.row.started_at) }}
          </template>
        </el-table-column>

        <el-table-column label="耗时" width="90">
          <template #default="scope">
            {{ calculateDuration(scope.row.started_at, scope.row.completed_at) }}
          </template>
        </el-table-column>

        <template #empty>
          <el-empty description="暂无任务记录" />
        </template>
      </el-table>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          :layout="isNarrow ? 'prev, pager, next' : 'total, sizes, prev, pager, next, jumper'"
          @size-change="handleSizeChange"
          @current-change="handlePageChange"
        />
      </div>
    </div>

    <!-- Task Detail Dialog -->
    <el-dialog
      v-model="detailVisible"
      title="任务详情"
      width="min(600px, 92vw)"
    >
      <el-descriptions :column="1" border v-if="currentTask">
        <el-descriptions-item label="任务ID">{{ currentTask.task_id }}</el-descriptions-item>
        <el-descriptions-item label="映射">{{ currentTask.config_name }}</el-descriptions-item>
        <el-descriptions-item label="模式">
          <el-tag :type="currentTask.mode === 'full' ? 'warning' : ''">
            {{ modeText(currentTask.mode) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="taskStatus(currentTask).type">
            {{ taskStatus(currentTask).text }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="生成 STRM">{{ currentTask.files_created }}</el-descriptions-item>
        <el-descriptions-item label="直接下载">{{ currentTask.files_downloaded || 0 }}</el-descriptions-item>
        <el-descriptions-item label="已存在跳过">{{ currentTask.files_skipped }}</el-descriptions-item>
        <el-descriptions-item label="清理失效">{{ currentTask.files_deleted }}</el-descriptions-item>
        <el-descriptions-item label="开始时间">{{ formatTime(currentTask.started_at) }}</el-descriptions-item>
        <el-descriptions-item label="完成时间">{{ formatTime(currentTask.completed_at) }}</el-descriptions-item>
        <el-descriptions-item label="错误信息" v-if="currentTask.errors">
          <el-text type="danger" class="task-errors">{{ currentTask.errors }}</el-text>
        </el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'
import api from '../api'
import TaskFileStats from '../components/TaskFileStats.vue'
import { useAutoRefresh } from '../composables/useAutoRefresh'
import { useNarrow } from '../composables/useBreakpoint'
import { modeText, taskStatus, hasRunning, shortTaskId, formatTime, calculateDuration } from '../utils/task'
import { colorByName, ensureMappings } from '../stores/mappings'

const tasks = ref([])
const loading = ref(false)
const detailVisible = ref(false)
const currentTaskId = ref('')
const currentPage = ref(1)
const pageSize = ref(20)
const total = ref(0)
const isNarrow = useNarrow()

// 有运行中的任务时自动刷新，全部结束后停止
const { scheduleIf } = useAutoRefresh(() => loadTasks({ silent: true }))

// 详情跟随列表刷新，运行中任务的统计会实时更新
const currentTask = computed(() => tasks.value.find(t => t.task_id === currentTaskId.value) || null)

// silent 用于自动刷新，不显示遮罩，失败也不弹提示
const loadTasks = async ({ silent = false } = {}) => {
  if (!silent) loading.value = true
  try {
    const data = await api.listTasks(currentPage.value, pageSize.value)
    tasks.value = data.tasks || []
    total.value = data.total || 0
  } catch (error) {
    console.error('Failed to load tasks:', error)
    if (!silent) ElMessage.error(`加载任务列表失败：${error.message}`)
  } finally {
    loading.value = false
    scheduleIf(hasRunning(tasks.value))
  }
}

const handlePageChange = (page) => {
  currentPage.value = page
  loadTasks()
}

const handleSizeChange = (size) => {
  pageSize.value = size
  currentPage.value = 1
  loadTasks()
}

const showTaskDetail = (task) => {
  currentTaskId.value = task.task_id
  detailVisible.value = true
}

onMounted(() => {
  loadTasks()
  ensureMappings().catch(err => console.error('Failed to load mappings:', err))
})
</script>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

.toolbar .el-icon {
  margin-right: 4px;
}

.summary {
  color: var(--muted);
  font-size: 13px;
}

.panel {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  padding: 4px 16px 16px;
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

.task-id {
  font-family: var(--mono);
  font-size: 12px;
  color: var(--muted);
}

.pagination-container {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
  overflow-x: auto;
}

/* 错误信息可能很长，保留换行并允许断词 */
.task-errors {
  white-space: pre-wrap;
  word-break: break-all;
  font-family: var(--mono);
  font-size: 12px;
}

/* 整行可点击查看详情 */
:deep(.el-table__row) {
  cursor: pointer;
}
</style>
