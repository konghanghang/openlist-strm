<template>
  <div class="file-stats">
    <el-tooltip v-for="item in visibleItems" :key="item.key" :content="item.label" placement="top">
      <span class="stat" :class="item.key">{{ item.format(task[item.key] || 0) }}</span>
    </el-tooltip>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  task: { type: Object, required: true }
})

const fmt = (n) => n.toLocaleString('zh-CN')

// 生成数始终展示；其余为 0 时省略，减少噪音
const items = [
  { key: 'files_created', label: '生成 STRM', format: n => `+${fmt(n)}`, always: true },
  { key: 'files_downloaded', label: '直接下载', format: n => `↓ ${fmt(n)}` },
  { key: 'files_skipped', label: '已存在跳过', format: n => `跳过 ${fmt(n)}` },
  { key: 'files_deleted', label: '清理失效', format: n => `清理 ${fmt(n)}` }
]

const visibleItems = computed(() => items.filter(item => item.always || props.task[item.key] > 0))
</script>

<style scoped>
.file-stats {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}

.stat { white-space: nowrap; }
.files_created { color: var(--ok); }
.files_downloaded { color: var(--brand); }
.files_skipped { color: var(--muted); }
.files_deleted { color: var(--bad); }
</style>
