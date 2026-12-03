import { reactive } from 'vue'
import api from '../api'
import { mappingColorVars } from '../utils/mappingColor'

// 映射列表的共享缓存：侧边栏、配置页、任务页共用，保证同一映射颜色一致
export const mappingStore = reactive({
  list: [],
  loaded: false
})

let pending = null

export const refreshMappings = async () => {
  if (!pending) {
    pending = api.getConfigs()
      .then(data => {
        mappingStore.list = data.configs || []
        mappingStore.loaded = true
        return mappingStore.list
      })
      .finally(() => { pending = null })
  }
  return pending
}

// 首次使用时加载，之后复用缓存
export const ensureMappings = () => (mappingStore.loaded ? Promise.resolve(mappingStore.list) : refreshMappings())

// 按映射名取颜色变量，任务记录只有映射名
export const colorByName = (name) => {
  const m = mappingStore.list.find(item => item.name === name)
  return mappingColorVars(m?.id)
}
