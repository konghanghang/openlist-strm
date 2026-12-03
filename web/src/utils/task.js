// 任务展示相关的公共格式化逻辑，Dashboard 与 Tasks 共用

const MODE_TEXT = {
  incremental: '增量',
  full: '全量'
}

export const modeText = (mode) => MODE_TEXT[mode] || mode

// completed 但带错误信息时视为部分失败，避免错误被绿色「已完成」掩盖
export const taskStatus = (task) => {
  switch (task.status) {
    case 'running':
      return { type: 'primary', text: '运行中' }
    case 'failed':
      return { type: 'danger', text: '失败' }
    case 'completed':
      return task.errors
        ? { type: 'warning', text: '部分失败' }
        : { type: 'success', text: '已完成' }
    default:
      return { type: 'info', text: task.status }
  }
}

export const hasRunning = (tasks) => tasks.some(t => t.status === 'running')

// 前 8 位与后端日志中的 TraceID 一致
export const shortTaskId = (id) => (id || '').slice(0, 8)

export const formatTime = (time) => {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

export const calculateDuration = (start, end) => {
  if (!start) return '-'
  if (!end) return '进行中'

  const seconds = Math.floor((new Date(end).getTime() - new Date(start).getTime()) / 1000)
  if (seconds < 60) return `${seconds}s`
  if (seconds < 3600) return `${Math.floor(seconds / 60)}m ${seconds % 60}s`

  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  return `${hours}h ${minutes}m`
}
