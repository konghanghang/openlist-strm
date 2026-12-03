import axios from 'axios'
import { reactive } from 'vue'

// 登录状态；loaded 表示是否已向后端查询过
export const authState = reactive({
  loaded: false,
  enabled: false,
  authenticated: false,
  username: '',
  generatedPassword: false
})

const applyStatus = (data) => {
  authState.loaded = true
  authState.enabled = !!data.auth_enabled
  authState.authenticated = !!data.authenticated
  authState.username = data.username || ''
  authState.generatedPassword = !!data.generated_password
}

export const refreshAuthStatus = async () => {
  const { data } = await axios.get('/api/auth/status')
  applyStatus(data)
  return authState
}

export const login = async (username, password) => {
  const { data } = await axios.post('/api/auth/login', { username, password })
  applyStatus(data)
}

export const logout = async () => {
  await axios.post('/api/auth/logout')
  authState.authenticated = false
  authState.username = ''
}

// 只允许站内相对路径，防止 redirect 参数被用作跳转到外部站点
export const safeRedirect = (value) =>
  typeof value === 'string' && value.startsWith('/') && !value.startsWith('//') ? value : '/'
