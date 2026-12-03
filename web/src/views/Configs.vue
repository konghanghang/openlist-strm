<template>
  <div class="configs">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>配置列表</span>
          <div class="header-actions">
            <el-button type="success" @click="showAddDialog">
              <el-icon><Plus /></el-icon>
              新增配置
            </el-button>
            <el-button type="primary" @click="handleGenerateAll" :loading="generating">
              <el-icon><VideoPlay /></el-icon>
              全部生成
            </el-button>
            <el-button @click="loadConfigs">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
          </div>
        </div>
      </template>

      <el-table
        :data="configs"
        v-loading="loading"
        style="width: 100%"
      >
        <el-table-column prop="name" label="配置名称" min-width="160">
          <template #default="scope">
            <div class="name-cell">
              <span class="name-text" :title="scope.row.name">{{ scope.row.name }}</span>
              <el-tag :type="scope.row.strm_mode === 'http_url' ? 'danger' : 'primary'" size="small">
                {{ scope.row.strm_mode === 'http_url' ? '直链' : '路径' }}
              </el-tag>
            </div>
          </template>
        </el-table-column>

        <el-table-column prop="source" label="源路径（Alist）" min-width="200" show-overflow-tooltip>
          <template #default="scope">
            <el-text type="primary">{{ scope.row.source }}</el-text>
          </template>
        </el-table-column>

        <el-table-column prop="target" label="目标路径（STRM）" min-width="200" show-overflow-tooltip>
          <template #default="scope">
            <el-text type="success">{{ scope.row.target }}</el-text>
          </template>
        </el-table-column>

        <el-table-column prop="extensions" label="扩展名" min-width="150">
          <template #default="scope">
            <div class="ext-cell">
              <el-text size="small" truncated>{{ scope.row.extensions?.join(', ') }}</el-text>
              <div v-if="scope.row.download_extensions?.length" class="ext-download">
                <el-icon><Download /></el-icon>
                <el-text size="small" truncated>{{ scope.row.download_extensions.join(', ') }}</el-text>
              </div>
            </div>
          </template>
        </el-table-column>

        <el-table-column prop="mode" label="更新模式" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.mode === 'full' ? 'warning' : ''" size="small">
              {{ scope.row.mode === 'incremental' ? '增量' : '全量' }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column prop="cron_expr" label="定时任务" min-width="140" show-overflow-tooltip>
          <template #default="scope">
            <el-text v-if="scope.row.cron_expr" type="success" size="small">
              {{ scope.row.cron_expr }}
            </el-text>
            <el-text v-else type="info" size="small">未设置</el-text>
          </template>
        </el-table-column>

        <el-table-column prop="enabled" label="状态" width="80">
          <template #default="scope">
            <el-tag :type="scope.row.enabled ? 'success' : 'info'" size="small">
              {{ scope.row.enabled ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="180" fixed="right">
          <template #default="scope">
            <div class="action-cell">
              <el-button
                type="primary"
                size="small"
                :disabled="!scope.row.enabled"
                @click="handleGenerate(scope.row)"
                :loading="generatingMap[scope.row.name]"
              >
                生成
              </el-button>
              <el-dropdown trigger="click" @command="(cmd) => handleAction(cmd, scope.row)">
                <el-button size="small" class="action-more">
                  更多<el-icon class="el-icon--right"><ArrowDown /></el-icon>
                </el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item command="notify" :disabled="!scope.row.enabled">
                      <el-icon><Bell /></el-icon>通知媒体服务器
                    </el-dropdown-item>
                    <el-dropdown-item command="edit">
                      <el-icon><Edit /></el-icon>编辑
                    </el-dropdown-item>
                    <el-dropdown-item command="delete" divided class="action-delete">
                      <el-icon><Delete /></el-icon>删除
                    </el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
          </template>
        </el-table-column>

        <template #empty>
          <el-empty description="暂无配置" />
        </template>
      </el-table>
    </el-card>

    <!-- 新增/编辑对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogMode === 'add' ? '新增配置' : '编辑配置'"
      width="min(600px, 92vw)"
    >
      <el-form
        :model="formData"
        :rules="formRules"
        ref="formRef"
        :label-position="isNarrow ? 'top' : 'right'"
        label-width="120px"
      >
        <el-form-item label="配置名称" prop="name">
          <el-input v-model="formData.name" placeholder="例如: 电影" />
        </el-form-item>

        <el-form-item label="源路径" prop="source">
          <el-input v-model="formData.source" placeholder="例如: /media/movies">
            <template #prepend>Alist</template>
          </el-input>
        </el-form-item>

        <el-form-item label="目标路径" prop="target">
          <el-input v-model="formData.target" placeholder="例如: /mnt/strm/movies">
            <template #prepend>STRM</template>
          </el-input>
        </el-form-item>

        <el-form-item label="媒体扩展名" prop="extensions">
          <el-select
            v-model="formData.extensions"
            multiple
            filterable
            allow-create
            default-first-option
            placeholder="选择或输入扩展名（如 mp4 / mp3）"
            style="width: 100%"
          >
            <el-option-group label="视频">
              <el-option label="mp4" value="mp4" />
              <el-option label="mkv" value="mkv" />
              <el-option label="avi" value="avi" />
              <el-option label="mov" value="mov" />
              <el-option label="flv" value="flv" />
              <el-option label="wmv" value="wmv" />
              <el-option label="ts" value="ts" />
              <el-option label="m4v" value="m4v" />
            </el-option-group>
            <el-option-group label="音频">
              <el-option label="mp3" value="mp3" />
              <el-option label="flac" value="flac" />
              <el-option label="wav" value="wav" />
              <el-option label="m4a" value="m4a" />
              <el-option label="aac" value="aac" />
              <el-option label="ogg" value="ogg" />
            </el-option-group>
          </el-select>
          <div class="cron-hint">
            列表里没有的媒体格式可直接输入回车添加。
          </div>
        </el-form-item>

        <el-form-item label="直接下载" prop="download_extensions">
          <el-select
            v-model="formData.download_extensions"
            multiple
            filterable
            allow-create
            default-first-option
            placeholder="下载到本地的扩展名（如 nfo / jpg / srt）"
            style="width: 100%"
          >
            <el-option label="nfo" value="nfo" />
            <el-option label="jpg" value="jpg" />
            <el-option label="png" value="png" />
            <el-option label="srt" value="srt" />
            <el-option label="ass" value="ass" />
          </el-select>
        </el-form-item>

        <el-form-item label="并发数" prop="concurrent">
          <el-input-number v-model="formData.concurrent" :min="1" :max="20" style="width: 100%" />
          <div class="cron-hint">
            同时处理的文件数量，建议 1-5，过大可能触发网盘风控
          </div>
        </el-form-item>

        <el-form-item label="更新模式" prop="mode">
          <el-radio-group v-model="formData.mode">
            <el-radio value="incremental">增量模式（只处理新增文件）</el-radio>
            <el-radio value="full">全量模式（重新生成并清理失效文件）</el-radio>
          </el-radio-group>
        </el-form-item>

        <el-form-item v-if="formData.mode === 'incremental'" label="清理失效文件" prop="clean_stale">
          <el-switch v-model="formData.clean_stale" />
        </el-form-item>

        <el-form-item label="STRM内容" prop="strm_mode">
          <el-radio-group v-model="formData.strm_mode">
            <el-radio value="alist_path">Alist路径（配合MediaWarp使用）</el-radio>
            <el-radio value="http_url">直链URL（直接播放）</el-radio>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="强制刷新">
          <el-switch v-model="formData.force_refresh" />
          <div class="cron-hint">
            启用后每次扫描都会强制刷新 Alist 缓存，获取最新文件列表（可能影响性能）
          </div>
        </el-form-item>

        <el-form-item label="定时任务" prop="cron_expr">
          <div style="width: 100%;">
            <!-- 配置控件 -->
            <div style="display: flex; gap: 10px; align-items: center; flex-wrap: wrap;">
              <el-select
                v-model="cronMode"
                placeholder="选择频率"
                style="width: 140px"
                @change="handleCronModeChange"
              >
                <el-option label="不启用" value="disabled" />
                <el-option label="每隔N分钟" value="interval_minutes" />
                <el-option label="每小时" value="hourly" />
                <el-option label="每天" value="daily" />
                <el-option label="每周" value="weekly" />
                <el-option label="每月" value="monthly" />
                <el-option label="自定义表达式" value="custom" />
              </el-select>

              <!-- 每隔N分钟 -->
              <template v-if="cronMode === 'interval_minutes'">
                <span>每</span>
                <el-select v-model="cronIntervalMinutes" style="width: 100px" @change="updateCronExpr">
                  <el-option label="5分钟" :value="5" />
                  <el-option label="10分钟" :value="10" />
                  <el-option label="15分钟" :value="15" />
                  <el-option label="20分钟" :value="20" />
                  <el-option label="30分钟" :value="30" />
                </el-select>
                <span>执行一次</span>
              </template>

              <!-- 每小时 -->
              <template v-if="cronMode === 'hourly'">
                <span>每小时的第</span>
                <el-input-number v-model="cronMinute" :min="0" :max="59" style="width: 100px" @change="updateCronExpr" />
                <span>分钟</span>
              </template>

              <!-- 每天 -->
              <template v-if="cronMode === 'daily'">
                <span>每天</span>
                <el-time-select
                  v-model="cronDailyTime"
                  start="00:00"
                  step="00:30"
                  end="23:30"
                  placeholder="选择时间"
                  style="width: 120px"
                  @change="updateCronExpr"
                />
              </template>

              <!-- 每周 -->
              <template v-if="cronMode === 'weekly'">
                <span>每周</span>
                <el-select v-model="cronWeekday" style="width: 100px" @change="updateCronExpr">
                  <el-option label="周一" :value="1" />
                  <el-option label="周二" :value="2" />
                  <el-option label="周三" :value="3" />
                  <el-option label="周四" :value="4" />
                  <el-option label="周五" :value="5" />
                  <el-option label="周六" :value="6" />
                  <el-option label="周日" :value="0" />
                </el-select>
                <el-time-select
                  v-model="cronWeeklyTime"
                  start="00:00"
                  step="00:30"
                  end="23:30"
                  placeholder="选择时间"
                  style="width: 120px"
                  @change="updateCronExpr"
                />
              </template>

              <!-- 每月 -->
              <template v-if="cronMode === 'monthly'">
                <span>每月</span>
                <el-input-number v-model="cronMonthDay" :min="1" :max="31" style="width: 100px" @change="updateCronExpr" />
                <span>号</span>
                <el-time-select
                  v-model="cronMonthlyTime"
                  start="00:00"
                  step="00:30"
                  end="23:30"
                  placeholder="选择时间"
                  style="width: 120px"
                  @change="updateCronExpr"
                />
              </template>

              <!-- 自定义 -->
              <el-input
                v-if="cronMode === 'custom'"
                v-model="formData.cron_expr"
                placeholder="如: 0 2 * * *"
                style="max-width: 300px"
              />
            </div>

            <!-- 表达式和执行时间预览 -->
            <div class="cron-preview">
              <div v-if="formData.cron_expr">
                <div class="cron-preview-label">
                  Cron 表达式：<el-text type="success">{{ formData.cron_expr }}</el-text>
                </div>
                <div v-if="previewError" class="cron-preview-error">
                  <el-text type="danger">无法预览：{{ previewError }}</el-text>
                </div>
                <div v-else-if="nextRunTimes.length > 0">
                  <div class="cron-preview-label">最近三次执行时间：</div>
                  <div v-for="(time, index) in nextRunTimes" :key="index" class="cron-preview-item">
                    <el-text type="warning">{{ index + 1 }}. {{ time }}</el-text>
                  </div>
                </div>
              </div>
              <div v-else>
                留空表示不启用定时任务
              </div>
            </div>
          </div>
        </el-form-item>

        <el-form-item label="启用状态" prop="enabled">
          <el-switch v-model="formData.enabled" />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">
          {{ dialogMode === 'add' ? '创建' : '保存' }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, watch, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, VideoPlay, Refresh, ArrowDown, Bell, Edit, Delete, Download } from '@element-plus/icons-vue'
import api from '../api'
import { useNarrow } from '../composables/useBreakpoint'

const isNarrow = useNarrow()

const configs = ref([])
const loading = ref(false)
const generating = ref(false)
const generatingMap = reactive({})
const notifyingMap = reactive({})
const dialogVisible = ref(false)
const dialogMode = ref('add') // 'add' or 'edit'
const submitting = ref(false)
const formRef = ref(null)

const formData = reactive({
  id: null,
  name: '',
  source: '',
  target: '',
  extensions: ['mp4', 'mkv', 'avi', 'mov'],
  download_extensions: [],
  concurrent: 3,
  mode: 'incremental',
  strm_mode: 'alist_path',
  force_refresh: false,
  clean_stale: false,
  cron_expr: '',
  enabled: true
})

// Cron 配置相关
const cronMode = ref('disabled')
const cronIntervalMinutes = ref(30)
const cronMinute = ref(0)
const cronDailyTime = ref('02:00')
const cronWeekday = ref(0)
const cronWeeklyTime = ref('02:00')
const cronMonthDay = ref(1)
const cronMonthlyTime = ref('02:00')
const nextRunTimes = ref([])
const previewError = ref('')

// 同一扩展名不能既生成 STRM 又直接下载（大小写、前导点不敏感）
const normalizeExt = (e) => String(e).trim().replace(/^\.+/, '').toLowerCase()
const validateDownloadExtensions = (rule, value, callback) => {
  const media = new Set((formData.extensions || []).map(normalizeExt))
  const dup = (value || []).map(normalizeExt).find(e => media.has(e))
  callback(dup ? new Error(`${dup} 已在媒体扩展名中`) : undefined)
}

const formRules = {
  name: [
    { required: true, message: '请输入配置名称', trigger: 'blur' }
  ],
  source: [
    { required: true, message: '请输入源路径', trigger: 'blur' }
  ],
  target: [
    { required: true, message: '请输入目标路径', trigger: 'blur' }
  ],
  extensions: [
    { required: true, type: 'array', min: 1, message: '请至少选择一个扩展名', trigger: 'change' }
  ],
  download_extensions: [
    { validator: validateDownloadExtensions, trigger: 'change' }
  ],
  concurrent: [
    { required: true, type: 'number', min: 1, max: 20, message: '并发数必须在 1-20 之间', trigger: 'change' }
  ],
  mode: [
    { required: true, message: '请选择更新模式', trigger: 'change' }
  ],
  strm_mode: [
    { required: true, message: '请选择STRM内容模式', trigger: 'change' }
  ]
}

const loadConfigs = async () => {
  loading.value = true
  try {
    const data = await api.getConfigs()
    configs.value = data.configs || []
  } catch (error) {
    console.error('Failed to load configs:', error)
    ElMessage.error(`加载配置失败：${error.message}`)
  } finally {
    loading.value = false
  }
}

const showAddDialog = () => {
  dialogMode.value = 'add'
  resetForm()
  dialogVisible.value = true
}

const showEditDialog = (config) => {
  dialogMode.value = 'edit'
  formData.id = config.id
  formData.name = config.name
  formData.source = config.source
  formData.target = config.target
  formData.extensions = config.extensions || ['mp4', 'mkv', 'avi', 'mov']
  formData.download_extensions = config.download_extensions || []
  formData.concurrent = config.concurrent || 10
  formData.mode = config.mode
  formData.strm_mode = config.strm_mode || 'alist_path'
  formData.force_refresh = config.force_refresh || false
  formData.clean_stale = config.clean_stale || false
  formData.cron_expr = config.cron_expr || ''
  formData.enabled = config.enabled
  parseCronExpr(config.cron_expr || '')
  dialogVisible.value = true
}

// 解析 Cron 表达式到 UI 控件
const parseCronExpr = (expr) => {
  if (!expr) {
    cronMode.value = 'disabled'
    return
  }

  const parts = expr.trim().split(/\s+/)
  // 支持 5 字段（分钟级）和 6 字段（秒级）格式
  if (parts.length !== 5 && parts.length !== 6) {
    cronMode.value = 'custom'
    return
  }

  // 6 字段格式: 秒 分 时 日 月 周
  // 5 字段格式: 分 时 日 月 周（兼容旧数据）
  let second, minute, hour, day, month, weekday
  if (parts.length === 6) {
    [second, minute, hour, day, month, weekday] = parts
  } else {
    [minute, hour, day, month, weekday] = parts
    second = '0'
  }

  // 预设只识别纯数字字段，范围、列表、步长等表达式交给自定义模式，避免编辑时被改写
  const isNum = (v) => /^\d+$/.test(v)

  // 每隔N分钟: 0 */5 * * * *
  if (second === '0' && /^\*\/\d+$/.test(minute) && hour === '*' && day === '*' && month === '*' && weekday === '*') {
    cronMode.value = 'interval_minutes'
    cronIntervalMinutes.value = parseInt(minute.substring(2))
    return
  }

  // 每小时: 0 0 * * * *
  if (second === '0' && isNum(minute) && hour === '*' && day === '*' && month === '*' && weekday === '*') {
    cronMode.value = 'hourly'
    cronMinute.value = parseInt(minute)
    return
  }

  // 每天: 0 0 2 * * *
  if (second === '0' && isNum(minute) && isNum(hour) && day === '*' && month === '*' && weekday === '*') {
    cronMode.value = 'daily'
    cronDailyTime.value = `${hour.padStart(2, '0')}:${minute.padStart(2, '0')}`
    return
  }

  // 每周: 0 0 2 * * 0
  if (second === '0' && isNum(minute) && isNum(hour) && day === '*' && month === '*' && isNum(weekday)) {
    cronMode.value = 'weekly'
    cronWeekday.value = parseInt(weekday)
    cronWeeklyTime.value = `${hour.padStart(2, '0')}:${minute.padStart(2, '0')}`
    return
  }

  // 每月: 0 0 2 1 * *
  if (second === '0' && isNum(minute) && isNum(hour) && month === '*' && weekday === '*' && isNum(day)) {
    cronMode.value = 'monthly'
    cronMonthDay.value = parseInt(day)
    cronMonthlyTime.value = `${hour.padStart(2, '0')}:${minute.padStart(2, '0')}`
    return
  }

  // 其他情况当作自定义
  cronMode.value = 'custom'
}

// 模式切换时的处理
const handleCronModeChange = () => {
  if (cronMode.value === 'disabled') {
    formData.cron_expr = ''
    nextRunTimes.value = []
    previewError.value = ''
  } else {
    updateCronExpr()
  }
}

// 更新 Cron 表达式（6 字段格式：秒 分 时 日 月 周）
const updateCronExpr = () => {
  switch (cronMode.value) {
    case 'disabled':
      formData.cron_expr = ''
      break
    case 'interval_minutes':
      formData.cron_expr = `0 */${cronIntervalMinutes.value} * * * *`
      break
    case 'hourly':
      formData.cron_expr = `0 ${cronMinute.value} * * * *`
      break
    case 'daily': {
      const [h, m] = cronDailyTime.value.split(':')
      formData.cron_expr = `0 ${parseInt(m)} ${parseInt(h)} * * *`
      break
    }
    case 'weekly': {
      const [h, m] = cronWeeklyTime.value.split(':')
      formData.cron_expr = `0 ${parseInt(m)} ${parseInt(h)} * * ${cronWeekday.value}`
      break
    }
    case 'monthly': {
      const [h, m] = cronMonthlyTime.value.split(':')
      formData.cron_expr = `0 ${parseInt(m)} ${parseInt(h)} ${cronMonthDay.value} * *`
      break
    }
  }
}

// formData.cron_expr 是预览的唯一触发源——无论是控件改值、自定义输入还是
// 编辑既有配置赋初值，都会经此路径
watch(() => formData.cron_expr, () => {
  triggerCronPreview()
})

// 防抖触发后端预览，避免连续切换控件狂请求
let previewTimer = null

const triggerCronPreview = () => {
  if (previewTimer) {
    clearTimeout(previewTimer)
  }
  previewTimer = setTimeout(fetchCronPreview, 300)
}

const fetchCronPreview = async () => {
  if (!formData.cron_expr) {
    nextRunTimes.value = []
    previewError.value = ''
    return
  }
  try {
    const result = await api.previewCron(formData.cron_expr, 3)
    nextRunTimes.value = (result.next_run_times || []).map(t =>
      new Date(t).toLocaleString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit'
      })
    )
    previewError.value = ''
  } catch (err) {
    nextRunTimes.value = []
    previewError.value = err.message || '无法预览 Cron 表达式'
  }
}

const resetForm = () => {
  formData.id = null
  formData.name = ''
  formData.source = ''
  formData.target = ''
  formData.extensions = ['mp4', 'mkv', 'avi', 'mov']
  formData.download_extensions = []
  formData.concurrent = 3
  formData.mode = 'incremental'
  formData.strm_mode = 'alist_path'
  formData.force_refresh = false
  formData.clean_stale = false
  formData.cron_expr = ''
  formData.enabled = true

  // Reset cron fields
  cronMode.value = 'disabled'
  cronIntervalMinutes.value = 30
  cronMinute.value = 0
  cronDailyTime.value = '02:00'
  cronWeekday.value = 0
  cronWeeklyTime.value = '02:00'
  cronMonthDay.value = 1
  cronMonthlyTime.value = '02:00'
  nextRunTimes.value = []
  previewError.value = ''

  if (formRef.value) {
    formRef.value.clearValidate()
  }
}

const handleSubmit = async () => {
  if (!formRef.value) return

  try {
    await formRef.value.validate()
  } catch {
    return
  }

  submitting.value = true

  try {
    const data = {
      name: formData.name,
      source: formData.source,
      target: formData.target,
      extensions: formData.extensions,
      download_extensions: formData.download_extensions,
      concurrent: formData.concurrent,
      mode: formData.mode,
      strm_mode: formData.strm_mode,
      force_refresh: formData.force_refresh,
      clean_stale: formData.clean_stale,
      cron_expr: formData.cron_expr,
      enabled: formData.enabled
    }

    if (dialogMode.value === 'add') {
      await api.createConfig(data)
      ElMessage.success('配置创建成功')
    } else {
      await api.updateConfig(formData.id, data)
      ElMessage.success('配置更新成功')
    }

    dialogVisible.value = false
    loadConfigs()
  } catch (error) {
    console.error('Failed to save config:', error)
    const fallback = dialogMode.value === 'add' ? '创建配置失败' : '更新配置失败'
    ElMessage.error(`${fallback}：${error.message}`)
  } finally {
    submitting.value = false
  }
}

const handleDelete = async (config) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除配置 "${config.name}" 吗？此操作不可恢复。`,
      '删除确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await api.deleteConfig(config.id)
    ElMessage.success('配置删除成功')
    loadConfigs()
  } catch (error) {
    // 确认框取消或关闭时 reject 'cancel' / 'close'，不算失败
    if (error !== 'cancel' && error !== 'close') {
      console.error('Failed to delete config:', error)
      ElMessage.error(`删除配置失败：${error.message}`)
    }
  }
}

const handleGenerate = async (config) => {
  generatingMap[config.name] = true

  try {
    const result = await api.generate({
      path: config.name,
      mode: config.mode
    })
    ElMessage.success(`任务已启动：${result.task_id}`)
  } catch (error) {
    console.error('Failed to start task:', error)
    ElMessage.error(`启动任务失败：${error.message}`)
  } finally {
    generatingMap[config.name] = false
  }
}

const handleGenerateAll = async () => {
  generating.value = true

  try {
    const result = await api.generate({})
    ElMessage.success(`任务已启动：${result.task_id}`)
  } catch (error) {
    console.error('Failed to start tasks:', error)
    ElMessage.error(`启动任务失败：${error.message}`)
  } finally {
    generating.value = false
  }
}

const handleNotify = async (config) => {
  notifyingMap[config.id] = true

  try {
    const result = await api.notifyMediaServer(config.id)
    ElMessage.success(`通知已发送：${result.message}`)
  } catch (error) {
    console.error('Failed to notify media server:', error)
    ElMessage.error(`发送通知失败：${error.message}`)
  } finally {
    notifyingMap[config.id] = false
  }
}

const handleAction = (command, config) => {
  switch (command) {
    case 'notify':
      handleNotify(config)
      break
    case 'edit':
      showEditDialog(config)
      break
    case 'delete':
      handleDelete(config)
      break
  }
}

onMounted(() => {
  loadConfigs()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  font-weight: 400;
  color: var(--color-text);
  font-family: 'Varela Round', sans-serif;
}

.cron-hint {
  color: var(--color-text-muted);
  font-size: 12px;
  margin-top: 5px;
}

.cron-preview {
  margin-top: 10px;
  color: var(--color-text-muted);
  font-size: 12px;
}

.cron-preview-label {
  margin-bottom: 5px;
}

.cron-preview-item {
  margin-left: 10px;
  line-height: 1.8;
}

.cron-preview-error {
  margin-top: 4px;
}

/* 头部按钮窄屏换行 */
.header-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 8px;
}

.header-actions .el-button + .el-button {
  margin-left: 0;
}

/* 名称列：名称 + STRM 模式标签 */
.name-cell {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.name-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 扩展名列：媒体扩展名 + 直接下载扩展名 */
.ext-cell {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.ext-download {
  display: flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  color: var(--color-primary);
}

/* 操作列布局 */
.action-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}

/* 「更多」按钮——降级为线框，避免和主操作抢视觉权重 */
:deep(.action-more) {
  background: rgba(var(--color-primary-rgb), 0.06);
  color: var(--color-primary);
  box-shadow: none;
}

:deep(.action-more:hover) {
  background: rgba(var(--color-primary-rgb), 0.12);
  color: var(--color-primary);
}

/* 删除项独立配色，强化危险操作识别 */
:deep(.action-delete) {
  color: #DC2626;
}

:deep(.action-delete:hover) {
  background: rgba(220, 38, 38, 0.08);
  color: #B91C1C;
}

/* Configs 特有：路径文本等宽显示 */
:deep(.el-text) {
  font-family: 'SF Mono', 'Monaco', 'Cascadia Code', monospace;
  font-size: 12px;
}

/* Configs 特有：表单输入用等宽字体（路径录入） */
:deep(.el-input__inner) {
  font-family: 'SF Mono', 'Monaco', 'Cascadia Code', monospace;
  font-size: 13px;
}
</style>
