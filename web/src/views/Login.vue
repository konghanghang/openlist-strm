<template>
  <div class="login-page">
    <div class="login-card">
      <div class="ribbon" aria-hidden="true"><i></i><i></i><i></i></div>
      <div class="login-brand">
        <span class="mark" aria-hidden="true"><i></i><i></i><i></i></span>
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

        <p v-if="authState.generatedPassword" class="login-hint">初始密码见服务启动日志</p>

        <el-alert v-if="errorMessage" :title="errorMessage" type="error" :closable="false" show-icon class="login-error" />

        <el-button type="primary" size="large" class="login-submit" :loading="submitting" native-type="submit">
          登录
        </el-button>
      </el-form>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { User, Lock } from '@element-plus/icons-vue'
import { authState, login, safeRedirect } from '../auth'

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
  background: var(--bg);
}

.login-card {
  position: relative;
  width: min(380px, 100%);
  padding: 36px 28px 28px;
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: var(--radius-lg);
  overflow: hidden;
}

/* 顶部三色条：映射颜色色板的前三色 */
.ribbon {
  position: absolute;
  inset: 0 0 auto 0;
  height: 4px;
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
}

.ribbon i:nth-child(1) { background: #0F9D8A; }
.ribbon i:nth-child(2) { background: #7A5AF8; }
.ribbon i:nth-child(3) { background: #D9850F; }

.login-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 24px;
}

.login-brand h1 {
  font-size: 18px;
  font-weight: 600;
  margin: 0;
}

.mark {
  display: inline-flex;
  align-items: flex-end;
  gap: 3px;
  height: 18px;
}

.mark i {
  display: block;
  width: 5px;
  border-radius: 2px;
}

.mark i:nth-child(1) { height: 10px; background: #0F9D8A; }
.mark i:nth-child(2) { height: 18px; background: #7A5AF8; }
.mark i:nth-child(3) { height: 13px; background: #D9850F; }

.login-hint {
  margin: -6px 0 14px;
  font-size: 12px;
  color: var(--muted);
}

.login-error {
  margin-bottom: 18px;
}

.login-submit {
  width: 100%;
  margin-top: 4px;
}
</style>
