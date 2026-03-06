<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useAppStore } from '@/stores/app'
import { setFeedbackOptions } from '@/utils/feedback'
import { getLLMConfigs, createLLMConfig, updateLLMConfig, deleteLLMConfig, testLLMConfig, clearAllData } from '@/api'

const appStore = useAppStore()
const saving = ref(false)
const exporting = ref(false)
const clientApiKey = String(import.meta.env.VITE_API_KEY ?? '').trim()

const form = ref({
  daily_goal: '20',
  default_mode: 'flashcard',
  sound_enabled: 'true',
  vibration_enabled: 'true',
  theme: 'system',
})

// LLM Config state
const llmConfigs = ref<any[]>([])
const llmLoading = ref(false)
const showConfigDialog = ref(false)
const editingConfigId = ref<number | null>(null)
const testing = ref(false)
const testResult = ref<{ success: boolean; message: string } | null>(null)

const configForm = ref({
  provider: 'minimax',
  api_key: '',
  model_name: '',
  base_url: '',
  scene: 'chat',
  is_default: true,
  display_name: '',
})

const providerOptions = [
  { value: 'minimax', label: 'MiniMax' },
  { value: 'openai', label: 'OpenAI' },
  { value: 'deepseek', label: 'DeepSeek' },
  { value: 'qwen', label: '通义千问 (Qwen)' },
  { value: 'custom', label: '自定义 (OpenAI 兼容)' },
]

const modelSuggestions: Record<string, string[]> = {
  minimax: ['MiniMax-Text-01', 'abab6.5s-chat', 'speech-02-hd', 'speech-01'],
  openai: ['gpt-4o', 'gpt-4o-mini', 'gpt-3.5-turbo', 'tts-1', 'tts-1-hd', 'whisper-1'],
  deepseek: ['deepseek-chat', 'deepseek-reasoner'],
  qwen: ['qwen-max', 'qwen-plus', 'qwen-turbo'],
  custom: [],
}

const defaultBaseURLs: Record<string, string> = {
  minimax: '',
  openai: 'https://api.openai.com/v1',
  deepseek: 'https://api.deepseek.com/v1',
  qwen: 'https://dashscope.aliyuncs.com/compatible-mode/v1',
  custom: '',
}

const sceneOptions = [
  { value: 'chat', label: 'AI 对话' },
  { value: 'grade', label: 'AI 评分' },
  { value: 'interview', label: '模拟面试' },
  { value: 'explain', label: '知识讲解' },
  { value: 'feynman', label: '费曼学习' },
  { value: 'generate', label: 'AI 出题' },
  { value: 'voice_tts', label: '语音合成 (TTS)' },
  { value: 'voice_stt', label: '语音识别 (STT)' },
]

const sceneLabels: Record<string, string> = {
  chat: 'AI 对话',
  grade: 'AI 评分',
  interview: '模拟面试',
  explain: '知识讲解',
  feynman: '费曼学习',
  generate: 'AI 出题',
  voice_tts: '语音合成',
  voice_stt: '语音识别',
}

function getSceneLabel(scene: string) {
  return sceneLabels[scene] ?? scene
}

async function load() {
  await appStore.loadSettings()
  form.value = {
    daily_goal: appStore.settings.daily_goal ?? '20',
    default_mode: appStore.settings.default_mode ?? 'flashcard',
    sound_enabled: appStore.settings.sound_enabled ?? 'true',
    vibration_enabled: appStore.settings.vibration_enabled ?? 'true',
    theme: appStore.settings.theme ?? 'system',
  }
  loadLLMConfigs()
}

async function loadLLMConfigs() {
  llmLoading.value = true
  try {
    const { data } = await getLLMConfigs()
    llmConfigs.value = data.data
  } catch {
    llmConfigs.value = []
  } finally {
    llmLoading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    await appStore.saveSettings(form.value)
    appStore.setTheme(form.value.theme as any)
    setFeedbackOptions(form.value.sound_enabled === 'true', form.value.vibration_enabled === 'true')
    ElMessage.success('设置已保存')
  } catch {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

function openAddConfig() {
  editingConfigId.value = null
  configForm.value = {
    provider: 'minimax',
    api_key: '',
    model_name: 'MiniMax-Text-01',
    base_url: '',
    scene: 'chat',
    is_default: true,
    display_name: '',
  }
  testResult.value = null
  showConfigDialog.value = true
}

function openEditConfig(cfg: any) {
  editingConfigId.value = cfg.id
  configForm.value = {
    provider: cfg.provider,
    api_key: '',
    model_name: cfg.model_name,
    base_url: cfg.base_url ?? '',
    scene: cfg.scene,
    is_default: cfg.is_default,
    display_name: cfg.display_name ?? '',
  }
  testResult.value = null
  showConfigDialog.value = true
}

function onProviderChange() {
  const p = configForm.value.provider
  const suggestions = modelSuggestions[p]
  if (suggestions && suggestions.length > 0) {
    configForm.value.model_name = suggestions[0]!
  }
  configForm.value.base_url = defaultBaseURLs[p] ?? ''
}

async function handleTestConfig() {
  if (!configForm.value.api_key) {
    ElMessage.warning('请先输入 API Key')
    return
  }
  testing.value = true
  testResult.value = null
  try {
    const { data } = await testLLMConfig({
      provider: configForm.value.provider,
      api_key: configForm.value.api_key,
      model: configForm.value.model_name,
      base_url: configForm.value.base_url,
    })
    if (data.success) {
      testResult.value = { success: true, message: '连接成功' }
    } else {
      testResult.value = { success: false, message: data.error ?? '连接失败' }
    }
  } catch (e: any) {
    testResult.value = { success: false, message: e.response?.data?.error ?? '请求失败' }
  } finally {
    testing.value = false
  }
}

async function handleSaveConfig() {
  if (!configForm.value.model_name) {
    ElMessage.warning('请填写模型名称')
    return
  }

  try {
    const payload = {
      provider: configForm.value.provider,
      api_key: configForm.value.api_key || undefined,
      model_name: configForm.value.model_name,
      scene: configForm.value.scene,
      is_default: configForm.value.is_default,
      base_url: configForm.value.base_url,
      display_name: configForm.value.display_name || `${configForm.value.provider} - ${configForm.value.model_name}`,
    }

    if (editingConfigId.value !== null) {
      await updateLLMConfig(editingConfigId.value, payload)
      ElMessage.success('配置已更新')
    } else {
      if (!configForm.value.api_key) {
        ElMessage.warning('请输入 API Key')
        return
      }
      await createLLMConfig(payload)
      ElMessage.success('配置已添加')
    }
    showConfigDialog.value = false
    loadLLMConfigs()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '保存失败')
  }
}

async function handleDeleteConfig(id: number) {
  try {
    await ElMessageBox.confirm('确定删除此模型配置？', '确认', { type: 'warning' })
  } catch { return }
  try {
    await deleteLLMConfig(id)
    ElMessage.success('已删除')
    loadLLMConfigs()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '删除失败')
  }
}

async function exportData() {
  exporting.value = true
  try {
    const response = await fetch('/api/settings/export', {
      headers: clientApiKey ? { 'X-API-Key': clientApiKey } : {},
    })
    if (!response.ok) {
      throw new Error('导出失败')
    }
    const data = await response.json()
    const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `bagu-export-${new Date().toISOString().slice(0, 10)}.json`
    a.click()
    URL.revokeObjectURL(url)
    ElMessage.success('数据导出成功')
  } catch {
    ElMessage.error('导出失败')
  } finally {
    exporting.value = false
  }
}

async function clearData() {
  try {
    await ElMessageBox.confirm('确定清除所有学习数据？此操作不可恢复！', '危险操作', {
      type: 'error',
      confirmButtonText: '确认清除',
      cancelButtonText: '取消',
    })
  } catch { return }
  try {
    await clearAllData()
    ElMessage.success('所有学习数据已清除')
    await load()
  } catch {
    ElMessage.error('清除失败')
  }
}

onMounted(load)
</script>

<template>
  <div class="page-container">
    <div class="page-header">
      <h2>设置</h2>
    </div>

    <div class="settings-card">
      <el-form :model="form" label-width="120px">
        <div class="section-title">AI 多模型配置</div>
        <div class="form-hint" style="margin-bottom: 12px;">
          前往 <a href="https://platform.minimaxi.com" target="_blank" rel="noopener noreferrer" class="form-link">MiniMax 开放平台</a> 获取 API Key。
        </div>
        <div class="llm-config-section">
          <div class="llm-config-header">
            <span class="llm-config-hint">为不同场景配置不同的 AI 模型，获得最佳效果</span>
            <el-button type="primary" size="small" @click="openAddConfig">添加模型</el-button>
          </div>

          <el-table :data="llmConfigs" v-loading="llmLoading" empty-text="暂无配置，点击上方添加" stripe size="small">
            <el-table-column label="名称" min-width="120">
              <template #default="{ row }">
                <span class="config-name">{{ row.display_name || row.model_name }}</span>
              </template>
            </el-table-column>
            <el-table-column label="Provider" width="100">
              <template #default="{ row }">
                <el-tag size="small">{{ row.provider }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="模型" prop="model_name" width="140" />
            <el-table-column label="场景" width="90">
              <template #default="{ row }">
                {{ getSceneLabel(row.scene) }}
              </template>
            </el-table-column>
            <el-table-column label="默认" width="60" align="center">
              <template #default="{ row }">
                <el-tag v-if="row.is_default" type="success" size="small">是</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="API Key" width="120">
              <template #default="{ row }">
                <span class="api-key-masked">{{ row.api_key_masked || '未设置' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="120" fixed="right">
              <template #default="{ row }">
                <el-button link type="primary" size="small" @click="openEditConfig(row)">编辑</el-button>
                <el-button link type="danger" size="small" @click="handleDeleteConfig(row.id)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>

        <div class="section-title">学习偏好</div>
        <el-form-item label="每日目标">
          <el-input-number v-model.number="(form as any).daily_goal" :min="1" :max="200" />
          <span class="form-suffix">道题</span>
        </el-form-item>
        <el-form-item label="默认学习模式">
          <el-radio-group v-model="form.default_mode">
            <el-radio value="flashcard">闪卡模式</el-radio>
            <el-radio value="writing">默写模式</el-radio>
            <el-radio value="oral">口述模式</el-radio>
          </el-radio-group>
        </el-form-item>

        <div class="section-title">外观</div>
        <el-form-item label="主题模式">
          <el-radio-group v-model="form.theme">
            <el-radio value="light">亮色</el-radio>
            <el-radio value="dark">深色</el-radio>
            <el-radio value="system">跟随系统</el-radio>
          </el-radio-group>
        </el-form-item>

        <div class="section-title">反馈设置</div>
        <el-form-item label="音效">
          <el-switch v-model="form.sound_enabled" active-value="true" inactive-value="false" />
        </el-form-item>
        <el-form-item label="震动">
          <el-switch v-model="form.vibration_enabled" active-value="true" inactive-value="false" />
        </el-form-item>

        <el-form-item>
          <el-button type="primary" :loading="saving" @click="save" size="large">保存设置</el-button>
        </el-form-item>

        <div class="section-title">数据管理</div>
        <el-form-item label="数据导出">
          <el-button :loading="exporting" @click="exportData">
            <el-icon><Download /></el-icon> 导出 JSON
          </el-button>
        </el-form-item>
        <el-form-item label="清除数据">
          <el-button type="danger" @click="clearData">清除所有数据</el-button>
        </el-form-item>
      </el-form>
    </div>

    <!-- Add/Edit LLM Config Dialog -->
    <el-dialog
      v-model="showConfigDialog"
      :title="editingConfigId ? '编辑模型配置' : '添加模型配置'"
      width="500px"
      :close-on-click-modal="false"
    >
      <el-form :model="configForm" label-width="100px">
        <el-form-item label="Provider">
          <el-select v-model="configForm.provider" style="width: 100%;" @change="onProviderChange">
            <el-option v-for="p in providerOptions" :key="p.value" :label="p.label" :value="p.value" />
          </el-select>
        </el-form-item>

        <el-form-item label="API Key">
          <el-input v-model="configForm.api_key" type="password" show-password :placeholder="editingConfigId ? '留空则保持原 Key 不变' : '输入 API Key'" />
        </el-form-item>

        <el-form-item label="模型名称">
          <el-select v-model="configForm.model_name" filterable allow-create style="width: 100%;" placeholder="选择或输入模型名称">
            <el-option v-for="m in (modelSuggestions[configForm.provider] ?? [])" :key="m" :label="m" :value="m" />
          </el-select>
        </el-form-item>

        <el-form-item v-if="configForm.provider !== 'minimax'" label="Base URL">
          <el-input v-model="configForm.base_url" placeholder="API 端点地址" />
        </el-form-item>

        <el-form-item label="使用场景">
          <el-select v-model="configForm.scene" style="width: 100%;">
            <el-option v-for="s in sceneOptions" :key="s.value" :label="s.label" :value="s.value" />
          </el-select>
        </el-form-item>

        <el-form-item label="显示名称">
          <el-input v-model="configForm.display_name" placeholder="可选，用于区分多个配置" />
        </el-form-item>

        <el-form-item label="设为默认">
          <el-switch v-model="configForm.is_default" />
          <span class="default-hint">该场景下优先使用此模型</span>
        </el-form-item>

        <el-form-item>
          <el-button :loading="testing" @click="handleTestConfig">测试连接</el-button>
          <el-tag v-if="testResult" :type="testResult.success ? 'success' : 'danger'" class="test-result-tag">
            {{ testResult.message }}
          </el-tag>
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="showConfigDialog = false">取消</el-button>
        <el-button type="primary" @click="handleSaveConfig">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.settings-card {
  max-width: 700px;
  background: var(--color-bg-card);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-xl);
  padding: var(--space-8);
  box-shadow: var(--shadow-sm);
}

.section-title {
  font-size: var(--text-sm);
  font-weight: var(--font-semibold);
  color: var(--color-text-secondary);
  letter-spacing: var(--tracking-tight);
  margin-top: var(--space-6);
  margin-bottom: var(--space-4);
  padding-bottom: var(--space-2);
  border-bottom: 1px solid var(--color-divider);
}

.section-title:first-child {
  margin-top: 0;
}

.form-hint {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  margin-top: var(--space-1);
}

.form-link {
  color: var(--color-accent);
  text-decoration: none;
}

.form-link:hover {
  text-decoration: underline;
}

.form-suffix {
  margin-left: var(--space-2);
  color: var(--color-text-tertiary);
}

.llm-config-section {
  margin-bottom: var(--space-4);
}

.llm-config-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: var(--space-3);
}

.llm-config-hint {
  font-size: var(--text-sm);
  color: var(--color-text-tertiary);
}

.config-name {
  font-weight: var(--font-medium);
  color: var(--color-text-primary);
}

.api-key-masked {
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
  font-family: var(--font-mono);
}

.default-hint {
  margin-left: var(--space-2);
  font-size: var(--text-xs);
  color: var(--color-text-tertiary);
}

.test-result-tag {
  margin-left: var(--space-2);
}
</style>
