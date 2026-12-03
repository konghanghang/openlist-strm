<template>
  <div class="run-bars" :aria-label="`最近 ${runs.length} 次运行`">
    <span
      v-for="(run, i) in runs"
      :key="i"
      class="bar"
      :class="barClass(run)"
      :style="{ height: barHeight(run) }"
      :title="barTitle(run)"
    ></span>
    <span v-if="!runs.length" class="empty">暂无运行</span>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { formatTime } from '../utils/task'

const props = defineProps({
  runs: { type: Array, default: () => [] }
})

// 柱高按本组最大变化量归一，最低保留 15% 便于辨认
const maxChanged = computed(() => Math.max(1, ...props.runs.map(r => r.changed || 0)))
const barHeight = (run) => `${Math.max(15, Math.round(((run.changed || 0) / maxChanged.value) * 100))}%`

const barClass = (run) => {
  if (run.status === 'failed' || run.has_errors) return 'fail'
  if (run.status === 'running') return 'running'
  return ''
}

const STATUS_TEXT = { running: '运行中', failed: '失败', completed: '已完成' }
const barTitle = (run) => {
  const status = run.status === 'completed' && run.has_errors ? '部分失败' : (STATUS_TEXT[run.status] || run.status)
  return `${formatTime(run.started_at)}　${status}　变化 ${run.changed || 0}`
}
</script>

<style scoped>
.run-bars {
  display: flex;
  align-items: flex-end;
  gap: 3px;
  height: 28px;
}

.bar {
  width: 9px;
  border-radius: 2px 2px 0 0;
  background: var(--hue, var(--brand));
  opacity: 0.85;
}

.bar.fail {
  background: var(--bad);
}

.bar.running {
  opacity: 0.45;
}

.empty {
  font-size: 12px;
  color: var(--muted);
  align-self: center;
}
</style>
