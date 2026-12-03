import axios from 'axios'
import { authState } from '../auth'

const TOKEN_KEY = 'api_token'

// localStorage 不可用（隐私模式等）时按未配置 Token 处理
export const getApiToken = () => {
  try {
    return localStorage.getItem(TOKEN_KEY) || ''
  } catch {
    return ''
  }
}

export const setApiToken = (token) => {
  try {
    if (token) {
      localStorage.setItem(TOKEN_KEY, token)
    } else {
      localStorage.removeItem(TOKEN_KEY)
    }
  } catch {
    // 忽略存储失败
  }
}

const api = axios.create({
  baseURL: '/api',
  timeout: 30000
})

// Request interceptor
api.interceptors.request.use(
  config => {
    // Add API token if configured
    const token = getApiToken()
    if (token) {
      config.headers['X-API-Token'] = token
    }
    return config
  },
  error => {
    return Promise.reject(error)
  }
)

// Response interceptor
// 把后端 {"error": "..."} 标准化到 error.message，调用方直接读 err.message
api.interceptors.response.use(
  response => response.data,
  error => {
    const backendMsg = error.response?.data?.error || error.response?.data?.message
    if (backendMsg) {
      error.message = backendMsg
    }
    if (error.response?.status === 401) {
      // 已启用登录时会话失效，回到登录页；否则提示填写 API Token
      if (authState.enabled && window.location.pathname !== '/login') {
        authState.authenticated = false
        const redirect = encodeURIComponent(window.location.pathname + window.location.search)
        window.location.assign(`/login?redirect=${redirect}`)
      } else if (!authState.enabled) {
        error.message = 'API Token 无效或未设置，请点击右上角钥匙图标填写'
      }
    }
    console.error('API Error:', error)
    return Promise.reject(error)
  }
)

export default {
  // Health check
  health() {
    return axios.get('/health')
  },

  // Generate STRM files
  generate(data) {
    return api.post('/generate', data)
  },

  // Get task by ID
  getTask(taskId) {
    return api.get(`/tasks/${taskId}`)
  },

  // List tasks with pagination
  listTasks(page = 1, pageSize = 20) {
    return api.get('/tasks', {
      params: { page, page_size: pageSize }
    })
  },

  // Get configs
  getConfigs() {
    return api.get('/configs')
  },

  // Create config/mapping
  createConfig(data) {
    return api.post('/configs', data)
  },

  // Update config/mapping
  updateConfig(id, data) {
    return api.put(`/configs/${id}`, data)
  },

  // Delete config/mapping
  deleteConfig(id) {
    return api.delete(`/configs/${id}`)
  },

  // Get system status
  getStatus() {
    return api.get('/status')
  },

  // Manual notification to media server
  notifyMediaServer(id, data = {}) {
    return api.post(`/notify/${id}`, data)
  },

  // Preview next run times of a cron expression
  previewCron(cronExpr, count = 3) {
    return api.post('/cron/preview', { cron_expr: cronExpr, count })
  }
}
