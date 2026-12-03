import { ref, onMounted, onUnmounted } from 'vue'

// 窄屏（≤768px）判断，用于侧边栏折叠、表单标签上置等布局切换
export function useNarrow(query = '(max-width: 768px)') {
  const mql = typeof window !== 'undefined' && window.matchMedia ? window.matchMedia(query) : null
  const isNarrow = ref(mql ? mql.matches : false)
  const update = (e) => { isNarrow.value = e.matches }

  onMounted(() => mql?.addEventListener('change', update))
  onUnmounted(() => mql?.removeEventListener('change', update))

  return isNarrow
}
