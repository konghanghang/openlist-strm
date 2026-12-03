<template>
  <el-button circle class="token-button" title="API Token" @click="openDialog">
    <el-icon><Key /></el-icon>
  </el-button>

  <el-dialog v-model="visible" title="API Token" width="min(420px, 92vw)" append-to-body>
    <el-input
      v-model="tokenInput"
      type="password"
      show-password
      clearable
      placeholder="与 config.yaml 中 api.token 一致"
      @keyup.enter="save"
    />
    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button type="primary" @click="save">保存</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Key } from '@element-plus/icons-vue'
import { getApiToken, setApiToken } from '../api'

const visible = ref(false)
const tokenInput = ref('')

const openDialog = () => {
  tokenInput.value = getApiToken()
  visible.value = true
}

// 保存后刷新页面，让各页面用新 Token 重新拉取数据
const save = () => {
  setApiToken(tokenInput.value.trim())
  visible.value = false
  ElMessage.success('API Token 已保存')
  window.location.reload()
}
</script>

<style scoped>
.token-button {
  background: rgba(255, 255, 255, 0.9);
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
  border: 1px solid rgba(255, 255, 255, 0.3);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  transition: all 0.2s ease;
}

.token-button:hover {
  transform: scale(1.05);
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.15);
}
</style>
