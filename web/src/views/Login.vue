<template>
  <div class="login-page">
    <el-card class="login-card" shadow="never">
      <div class="login-brand">
        <el-icon class="login-logo"><VideoCameraFilled /></el-icon>
        <h1>OpenList-STRM</h1>
      </div>

      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-position="top"
        @submit.prevent="handleSubmit"
      >
        <el-form-item label="用户名" prop="username">
          <el-input
            v-model="form.username"
            autocomplete="username"
            :prefix-icon="User"
            size="large"
            autofocus
          />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input
            v-model="form.password"
            type="password"
            show-password
            autocomplete="current-password"
            :prefix-icon="Lock"
            size="large"
            @keyup.enter="handleSubmit"
          />
        </el-form-item>

        <el-alert v-if="errorMessage" :title="errorMessage" type="error" :closable="false" show-icon class="login-error" />

        <el-button type="primary" size="large" class="login-submit" :loading="submitting" native-type="submit">
          登录
        </el-button>
      </el-form>
    </el-card>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { User, Lock, VideoCameraFilled } from '@element-plus/icons-vue'
import { login, safeRedirect } from '../auth'

const route = useRoute()
const router = useRouter()
const formRef = ref(null)
const submitting = ref(false)
const errorMessage = ref('')

const form = reactive({ username: '', password: '' })

const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }]
}

const handleSubmit = async () => {
  if (submitting.value || !formRef.value) return
  try {
    await formRef.value.validate()
  } catch {
    return
  }

  submitting.value = true
  errorMessage.value = ''
  try {
    await login(form.username, form.password)
    router.replace(safeRedirect(route.query.redirect))
  } catch (error) {
    errorMessage.value = error.response?.status === 401
      ? '用户名或密码错误'
      : `登录失败：${error.response?.data?.error || error.message}`
    form.password = ''
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px 16px;
  background: linear-gradient(135deg, var(--color-bg-start) 0%, var(--color-bg-end) 100%);
}

.login-card {
  width: min(400px, 100%);
}

.login-card :deep(.el-card__body) {
  padding: 40px 32px 32px;
}

.login-brand {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  margin-bottom: 28px;
}

.login-logo {
  font-size: 44px;
  color: var(--color-primary);
}

.login-brand h1 {
  font-size: 22px;
  font-weight: 400;
  color: var(--color-text);
  margin: 0;
}

.login-error {
  margin-bottom: 18px;
}

.login-submit {
  width: 100%;
  margin-top: 4px;
}
</style>
