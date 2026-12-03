import { onUnmounted } from 'vue'

// 条件成立时在 interval 后再次执行 refresh；组件卸载时自动停止
export function useAutoRefresh(refresh, interval = 3000) {
  let timer = null

  const stop = () => {
    if (timer) {
      clearTimeout(timer)
      timer = null
    }
  }

  const scheduleIf = (active) => {
    stop()
    if (active) {
      timer = setTimeout(refresh, interval)
    }
  }

  onUnmounted(stop)

  return { scheduleIf, stop }
}
