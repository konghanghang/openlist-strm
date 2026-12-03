<template>
  <div class="file-stats">
    <el-tooltip v-for="item in items" :key="item.key" :content="item.label" placement="top">
      <span class="stat-item" :style="{ '--stat-color': item.color }">
        <el-icon><component :is="item.icon" /></el-icon>
        {{ task[item.key] || 0 }}
      </span>
    </el-tooltip>
  </div>
</template>

<script setup>
import { CirclePlus, CircleClose, Remove, Download } from '@element-plus/icons-vue'

defineProps({
  task: { type: Object, required: true }
})

const items = [
  { key: 'files_created', label: '生成 STRM', icon: CirclePlus, color: 'var(--el-color-success)' },
  { key: 'files_downloaded', label: '直接下载', icon: Download, color: 'var(--color-primary)' },
  { key: 'files_skipped', label: '已存在跳过', icon: Remove, color: 'var(--color-text-muted)' },
  { key: 'files_deleted', label: '清理失效', icon: CircleClose, color: 'var(--el-color-danger)' }
]
</script>

<style scoped>
.file-stats {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.stat-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-family: 'Nunito Sans', sans-serif;
  font-size: 14px;
  font-weight: 600;
  padding: 4px 12px;
  background: rgba(var(--color-primary-rgb), 0.08);
  border-radius: 12px;
}

.stat-item .el-icon {
  color: var(--stat-color);
}
</style>
