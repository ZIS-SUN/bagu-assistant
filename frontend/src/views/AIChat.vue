<script setup lang="ts">
import { ref, onMounted, nextTick, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { aiChat, aiChatStream, getChatSessions, getChatMessages, deleteChatSession, getQuestion } from '@/api'
import { marked } from 'marked'
import DOMPurify from 'dompurify'

function renderMarkdown(content: string): string {
  return DOMPurify.sanitize(marked(content) as string)
}

const route = useRoute()

interface Message {
  role: 'user' | 'assistant' | 'system'
  content: string
}

interface Session {
  id: number
  title: string
  created_at: string
}

const sessions = ref<Session[]>([])
const currentSessionId = ref(0)
const messages = ref<Message[]>([])
const inputMessage = ref('')
const sending = ref(false)
const messagesContainer = ref<HTMLElement | null>(null)
const sessionsLoading = ref(false)
const sessionsError = ref('')
const messagesError = ref('')

async function loadSessions() {
  sessionsLoading.value = true
  sessionsError.value = ''
  try {
    const { data } = await getChatSessions()
    sessions.value = data.data ?? []
  } catch (e: any) {
    sessions.value = []
    sessionsError.value = e.response?.data?.error ?? '会话列表加载失败'
    ElMessage.error(sessionsError.value)
  } finally {
    sessionsLoading.value = false
  }
}

async function selectSession(id: number) {
  if (sending.value) {
    ElMessage.warning('请等待当前回复完成后再切换会话')
    return
  }
  messagesError.value = ''
  try {
    currentSessionId.value = id
    const { data } = await getChatMessages(id)
    messages.value = data.data ?? []
    scrollToBottom()
  } catch (e: any) {
    messages.value = []
    messagesError.value = e.response?.data?.error ?? '会话消息加载失败'
    ElMessage.error(messagesError.value)
  }
}

function newChat() {
  if (sending.value) {
    ElMessage.warning('请等待当前回复完成后再新建会话')
    return
  }
  currentSessionId.value = 0
  messages.value = []
  inputMessage.value = ''
  messagesError.value = ''
}

async function sendMessage() {
  const msg = inputMessage.value.trim()
  if (!msg || sending.value) return

  messagesError.value = ''
  messages.value.push({ role: 'user', content: msg })
  inputMessage.value = ''
  sending.value = true
  scrollToBottom()

  // Add placeholder for streaming response
  const assistantMessage: Message = { role: 'assistant', content: '' }
  messages.value.push(assistantMessage)

  try {
    await aiChatStream(
      {
        session_id: currentSessionId.value || undefined,
        message: msg,
        mode: 'chat',
      },
      (content: string) => {
        assistantMessage.content += content
        scrollToBottom()
      },
      (sessionId: number) => {
        if (!currentSessionId.value) {
          currentSessionId.value = sessionId
          loadSessions()
        }
      },
      () => {
        sending.value = false
        scrollToBottom()
      },
      (err: string) => {
        assistantMessage.content = `[错误] ${err}`
        ElMessage.error(err)
        sending.value = false
        scrollToBottom()
      },
    )
  } catch (e: any) {
    const errMsg = e.message ?? 'AI 调用失败'
    assistantMessage.content = `[错误] ${errMsg}`
    ElMessage.error(errMsg)
    sending.value = false
    scrollToBottom()
  }
}

async function handleDeleteSession(id: number) {
  try {
    await deleteChatSession(id)
  } catch { return }
  sessions.value = sessions.value.filter(s => s.id !== id)
  if (currentSessionId.value === id) {
    newChat()
  }
}

function scrollToBottom() {
  nextTick(() => {
    if (messagesContainer.value) {
      messagesContainer.value.scrollTop = messagesContainer.value.scrollHeight
    }
  })
}

async function askAboutQuestion(questionId: number) {
  if (!Number.isInteger(questionId) || questionId <= 0) {
    ElMessage.error('无效的题目 ID')
    return
  }
  try {
    const { data } = await getQuestion(questionId)
    const q = data.data
    inputMessage.value = `请详细讲解以下面试题：\n\n${q.title}`
    sendMessage()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error ?? '读取题目信息失败')
  }
}

onMounted(async () => {
  await loadSessions()
  const qid = route.query.question_id
  if (qid) {
    await askAboutQuestion(Number(qid))
  }
})

watch(() => route.query.question_id, (newQid) => {
  if (newQid) {
    newChat()
    void askAboutQuestion(Number(newQid))
  }
})
</script>

<template>
  <div class="chat-layout">
    <!-- Session sidebar -->
    <div class="session-sidebar">
      <div class="sidebar-header">
        <el-button type="primary" class="new-chat-btn" @click="newChat">
          <el-icon><Plus /></el-icon> 新对话
        </el-button>
      </div>
      <div class="session-list">
        <div v-if="sessionsLoading" class="session-empty">
          加载会话中...
        </div>
        <div v-else-if="sessionsError" class="session-empty">
          <div>{{ sessionsError }}</div>
          <el-button type="primary" link @click="loadSessions">重试</el-button>
        </div>
        <template v-else>
          <div
            v-for="s in sessions"
            :key="s.id"
            :class="['session-item', { 'session-active': s.id === currentSessionId }]"
            @click="selectSession(s.id)"
          >
            <div class="session-title">
              {{ s.title }}
            </div>
            <el-button type="danger" link size="small" @click.stop="handleDeleteSession(s.id)">
              <el-icon><Delete /></el-icon>
            </el-button>
          </div>
          <div v-if="sessions.length === 0" class="session-empty">
            暂无对话记录
          </div>
        </template>
      </div>
    </div>

    <!-- Chat area -->
    <div class="chat-area">
      <div v-if="messagesError" style="padding: 12px 16px; border-bottom: 1px solid var(--color-border);">
        <el-alert :title="messagesError" type="error" show-icon :closable="false">
          <template #default>
            <el-button size="small" type="danger" link @click="currentSessionId ? selectSession(currentSessionId) : newChat()">重试</el-button>
          </template>
        </el-alert>
      </div>
      <div ref="messagesContainer" class="chat-messages">
        <div v-if="messages.length === 0" class="chat-empty">
          <el-icon class="chat-empty-icon"><ChatDotRound /></el-icon>
          <div>开始和 AI 助手对话吧！</div>
          <div class="chat-empty-hint">你可以问任何技术面试问题</div>
        </div>
        <div v-for="(msg, i) in messages" :key="i" :class="['chat-bubble', msg.role]">
          <template v-if="msg.role === 'assistant'">
            <div v-if="msg.content === '' && sending && i === messages.length - 1" class="bubble-content">
              <div class="typing-indicator"><span></span><span></span><span></span></div>
            </div>
            <div v-else class="bubble-content markdown-body streaming-content"
              :class="{ 'is-streaming': sending && i === messages.length - 1 }"
              v-html="renderMarkdown(msg.content)" />
          </template>
          <div v-else class="bubble-content">{{ msg.content }}</div>
        </div>
      </div>

      <div class="chat-input-area">
        <el-input
          v-model="inputMessage"
          placeholder="输入消息..."
          :disabled="sending"
          @keyup.enter.exact="sendMessage"
          size="large"
        />
        <el-button type="primary" size="large" :loading="sending" @click="sendMessage" :disabled="!inputMessage.trim()">
          发送
        </el-button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.chat-layout {
  display: flex;
  height: calc(100vh - 60px);
}

.session-sidebar {
  width: 260px;
  border-right: 1px solid var(--color-border);
  background: var(--color-bg-tertiary);
  display: flex;
  flex-direction: column;
}

.sidebar-header {
  padding: var(--space-3);
}

.new-chat-btn {
  width: 100%;
}

.session-list {
  flex: 1;
  overflow-y: auto;
}

.session-item {
  padding: var(--space-3);
  cursor: pointer;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid var(--color-divider);
  border-radius: var(--radius-md);
  margin: var(--space-1) var(--space-2);
  transition: background var(--duration-fast) var(--ease-out);
}

.session-item:hover {
  background: var(--color-accent-light);
}

.session-active {
  background: var(--color-accent-light);
  border-left: 3px solid var(--color-accent);
}

.session-title {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--text-sm);
  color: var(--color-text-primary);
}

.session-empty {
  text-align: center;
  color: var(--color-text-tertiary);
  padding: var(--space-10) var(--space-4);
}

.chat-area {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.chat-empty {
  text-align: center;
  color: var(--color-text-tertiary);
  padding: var(--space-16) 0;
}

.chat-empty-icon {
  font-size: 48px;
  margin-bottom: var(--space-3);
  color: var(--color-text-quaternary);
}

.chat-empty-hint {
  font-size: var(--text-sm);
  margin-top: var(--space-2);
  color: var(--color-text-quaternary);
}

.bubble-content {
  white-space: pre-wrap;
}

/* Blinking cursor during streaming */
@keyframes blink-cursor {
  0%, 100% { opacity: 1; }
  50%       { opacity: 0; }
}

.streaming-content.is-streaming::after {
  content: '▋';
  display: inline-block;
  margin-left: 2px;
  animation: blink-cursor 0.8s step-start infinite;
  color: var(--color-accent);
  font-size: 14px;
  vertical-align: middle;
}

@media (max-width: 768px) {
  .chat-layout {
    flex-direction: column;
    height: calc(100vh - 120px);
  }
  .session-sidebar {
    width: 100%;
    height: auto;
    max-height: 140px;
    border-right: none;
    border-bottom: 1px solid var(--color-border);
  }
  .session-list {
    display: flex;
    overflow-x: auto;
    gap: var(--space-2);
    padding: var(--space-2);
  }
  .session-item {
    flex-shrink: 0;
    min-width: 140px;
    margin: 0;
  }
}
</style>
