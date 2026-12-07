<script setup>
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth.js'
import { useDataStore } from '../stores/data.js'
import { useAppStore } from '../stores/app.js'
import { assistantApi } from '../api/guardian.js'
import { formatCurrency } from '../helpers.js'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const dataStore = useDataStore()
const app = useAppStore()

// Widget UI state
const isOpen = ref(false)
const activeTab = ref('chat') // 'chat' | 'spend' | 'settings'
const isExpanded = ref(false)

// Data & loading flags
const loaded = ref(false)
const loadingOverview = ref(false)
const sendingChat = ref(false)
const evaluating = ref(false)
const confirming = ref(false)
const savingSettings = ref(false)
const testingSettings = ref(false)

const aiStatus = ref({
  configured: false,
  provider: 'groq',
  model: 'openai/gpt-oss-20b',
  source: 'local',
  has_user_key: false,
  key_preview: '',
  saved_providers: [],
})
const financialSummary = ref({
  total_saved_month: 0,
  saved_count_month: 0,
})
const budgets = ref([])
const goals = ref([])
const messages = ref([])

// Chat
const chatInput = ref('')
const chatScrollRef = ref(null)
const chatInputRef = ref(null)

// Spend Evaluator ("Antes de Gastar")
const spendForm = ref({
  description: '',
  amount: null,
  category: 'Alimentação',
})
const activeEvaluation = ref(null)
const selectedGoalId = ref('')
const decisionToast = ref(null)

// AI Settings
const settingsForm = ref({
  provider: 'groq',
  model: '',
  api_key: '',
})
const availableModels = ref([])
const loadingModels = ref(false)
const modelsError = ref('')
const testResult = ref(null)

const providerOptions = [
  {
    id: 'groq',
    name: 'Groq (Gratuito / Ultra-rápido)',
    defaultModel: 'openai/gpt-oss-20b',
    keyHint: 'Gere grátis em console.groq.com/keys',
    url: 'https://console.groq.com/keys',
  },
  {
    id: 'openrouter',
    name: 'OpenRouter (Gratuito — openrouter/free)',
    defaultModel: 'openrouter/free',
    keyHint: 'Gere grátis em openrouter.ai/keys (use openrouter/free)',
    url: 'https://openrouter.ai/keys',
  },
  {
    id: 'gemini',
    name: 'Google Gemini (API Key com créditos/free tier)',
    defaultModel: 'gemini-2.5-flash',
    keyHint: 'Chave em aistudio.google.com/apikey (pode exigir billing)',
    url: 'https://aistudio.google.com/apikey',
  },
  {
    id: 'openai',
    name: 'OpenAI (GPT)',
    defaultModel: 'gpt-4o-mini',
    keyHint: 'Gere em platform.openai.com/api-keys',
    url: 'https://platform.openai.com/api-keys',
  },
]

const selectedProviderInfo = computed(() => {
  return providerOptions.find(p => p.id === settingsForm.value.provider) || providerOptions[0]
})

const savedProvidersList = computed(() => {
  const fromApi = aiStatus.value?.saved_providers || []
  const byId = Object.fromEntries(fromApi.map(p => [p.provider, p]))
  return providerOptions.map(opt => {
    const saved = byId[opt.id]
    const fallbackActive = !fromApi.length && aiStatus.value.provider === opt.id && aiStatus.value.has_user_key
    return {
      ...opt,
      shortName: opt.id === 'groq' ? 'Groq' : opt.id === 'openrouter' ? 'OpenRouter' : opt.id === 'gemini' ? 'Gemini' : 'OpenAI',
      hasKey: saved ? !!saved.has_key : fallbackActive,
      keyPreview: saved ? (saved.key_preview || '') : (fallbackActive ? aiStatus.value.key_preview : ''),
      savedModel: saved?.model || opt.defaultModel,
      isActive: saved ? !!saved.is_active : fallbackActive,
    }
  })
})

const selectedSavedProvider = computed(() => {
  return savedProvidersList.value.find(p => p.id === settingsForm.value.provider) || savedProvidersList.value[0]
})

// Contextual quick prompts based on the current page the user is viewing
const contextualPrompts = computed(() => {
  switch (route.name) {
    case 'budgets':
      return [
        'Qual orçamento meu está mais crítico agora?',
        'Onde estou gastando sem orçamento definido?',
        'Como posso economizar nos meus limites deste mês?',
      ]
    case 'goals':
      return [
        'Quanto falta para concluir cada meta minha?',
        'Quanto preciso guardar por mês para atingir minhas metas?',
        'Qual meta devo priorizar agora?',
      ]
    case 'investments':
      return [
        'Resumo da minha carteira de investimentos',
        'Quanto já investi neste mês?',
        'Como equilibrar aportes e minhas metas?',
      ]
    case 'transactions':
      return [
        'Quais foram meus maiores gastos deste mês?',
        'Resumo das minhas receitas e despesas atuais',
        'Posso fazer uma compra de R$ 150 hoje?',
      ]
    default:
      return [
        'Resumo das minhas finanças neste mês',
        'Como estão meus orçamentos agora?',
        'Quanto falta para minhas metas?',
        'Posso fazer uma compra de R$ 150 hoje?',
      ]
  }
})

const availableCategories = computed(() => {
  const seen = new Set()
  const list = []
  for (const b of budgets.value) {
    const key = b.category.toLowerCase()
    if (!seen.has(key)) {
      seen.add(key)
      list.push({
        name: b.category,
        label: `${b.category} (${b.period === 'weekly' ? 'Semanal' : 'Mensal'} • livre ${formatCurrency(Math.max(0, b.remaining_amount))})`,
      })
    }
  }
  for (const cat of dataStore.allCategoryNames || []) {
    const key = cat.toLowerCase()
    if (!seen.has(key)) {
      seen.add(key)
      list.push({ name: cat, label: cat })
    }
  }
  return list
})

watch(availableCategories, (list) => {
  if (!spendForm.value.category && list.length) {
    spendForm.value.category = list[0].name
  }
}, { immediate: true })

const aiStatusBadge = computed(() => {
  if (!aiStatus.value.configured) return 'Modo Local'
  const names = { gemini: 'Gemini', groq: 'Groq', openai: 'OpenAI', openrouter: 'OpenRouter' }
  return names[aiStatus.value.provider] || aiStatus.value.provider
})

function escapeHtml(str) {
  return String(str || '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

function renderMessageHtml(text) {
  return escapeHtml(text)
    .replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
    .replace(/_(.+?)_/g, '<em>$1</em>')
    .replace(/\n/g, '<br>')
}

function scrollChatToBottom() {
  nextTick(() => {
    if (chatScrollRef.value) {
      chatScrollRef.value.scrollTop = chatScrollRef.value.scrollHeight
    }
  })
}

function applyOverview(res) {
  if (res.ai_status) aiStatus.value = res.ai_status
  if (res.financial_summary) financialSummary.value = res.financial_summary
  budgets.value = res.budgets || []
  goals.value = res.goals || []
  messages.value = res.messages || []

  if (!spendForm.value.category && availableCategories.value.length) {
    spendForm.value.category = availableCategories.value[0].name
  }
  if (!selectedGoalId.value && goals.value.length) {
    const incomplete = goals.value.find(g => g.current < g.target) || goals.value[0]
    selectedGoalId.value = incomplete.id
  }
  loaded.value = true
  scrollChatToBottom()
}

async function fetchOverview() {
  if (!auth.token || loadingOverview.value) return
  loadingOverview.value = true
  try {
    const res = await assistantApi.getOverview(auth.token)
    applyOverview(res)
  } catch {
    // Fallback gracefully to Pinia store goals so the widget remains usable
    goals.value = (dataStore.goals || []).map(g => ({
      id: g.id,
      name: g.name,
      target: Number(g.target) || 0,
      current: Number(g.current) || 0,
      remaining: Math.max(0, (Number(g.target) || 0) - (Number(g.current) || 0)),
      progress_percentage: g.target > 0 ? Math.min(100, (g.current / g.target) * 100) : 0,
    }))
    loaded.value = true
  } finally {
    loadingOverview.value = false
  }
}

function openWidget(tab = 'chat') {
  isOpen.value = true
  activeTab.value = tab
  fetchOverview()
  if (tab === 'chat') {
    nextTick(() => {
      scrollChatToBottom()
      chatInputRef.value?.focus()
    })
  }
}

function toggleWidget() {
  if (isOpen.value) {
    isOpen.value = false
  } else {
    openWidget('chat')
  }
}

function openSettingsTab() {
  testResult.value = null
  modelsError.value = ''
  settingsForm.value = {
    provider: aiStatus.value.provider || 'groq',
    model: aiStatus.value.model || '',
    api_key: '',
  }
  activeTab.value = 'settings'
  loadProviderModels()
}

async function loadProviderModels() {
  if (!auth.token || loadingModels.value) return
  loadingModels.value = true
  modelsError.value = ''
  try {
    const res = await assistantApi.listModels(auth.token, {
      provider: settingsForm.value.provider,
      api_key: settingsForm.value.api_key,
    })
    availableModels.value = res.models || []
    modelsError.value = res.error || ''
    // If current selected model isn't in the live list, auto-select the first available model
    if (availableModels.value.length > 0) {
      const exists = availableModels.value.some(m => m.id === settingsForm.value.model)
      if (!exists) {
        settingsForm.value.model = availableModels.value[0].id
      }
    }
  } catch (err) {
    modelsError.value = err.message || 'Não foi possível buscar modelos.'
  } finally {
    loadingModels.value = false
  }
}

// ── Chat Actions ─────────────────────────────────────────────

async function handleSendMessage(presetText = null) {
  const text = String(presetText ?? chatInput.value).trim()
  if (!text || sendingChat.value) return

  if (!presetText) chatInput.value = ''
  sendingChat.value = true

  const tempId = Date.now()
  messages.value.push({
    id: tempId,
    role: 'user',
    content: text,
    created_at: new Date().toISOString(),
  })
  scrollChatToBottom()

  try {
    const res = await assistantApi.sendMessage(auth.token, text)
    messages.value = messages.value.filter(m => m.id !== tempId)
    if (res.user_message) messages.value.push(res.user_message)
    if (res.assistant_message) messages.value.push(res.assistant_message)
    if (res.ai_status) aiStatus.value = res.ai_status
    scrollChatToBottom()
  } catch (err) {
    messages.value = messages.value.filter(m => m.id !== tempId)
    chatInput.value = text
    app.showMessage(err.message || 'Erro ao enviar mensagem.', 'error')
  } finally {
    sendingChat.value = false
    nextTick(() => chatInputRef.value?.focus())
  }
}

async function handleClearChat() {
  if (!messages.value.length) return
  try {
    await assistantApi.clearChat(auth.token)
    messages.value = []
    app.showMessage('Conversa limpa.', 'info')
  } catch (err) {
    app.showMessage(err.message || 'Não foi possível limpar a conversa.', 'error')
  }
}

// ── Spend Evaluator ("Antes de Gastar" / Desistir → Meta Real) ─

async function handleEvaluateSpend() {
  const description = String(spendForm.value.description || '').trim()
  const amount = Number(spendForm.value.amount)
  const category = String(spendForm.value.category || '').trim() || 'Geral'

  if (!description || !amount || amount <= 0) {
    app.showMessage('Informe o item e um valor válido.', 'error')
    return
  }

  evaluating.value = true
  activeEvaluation.value = null
  try {
    const res = await assistantApi.evaluateSpend(auth.token, {
      description,
      amount,
      category,
    })
    activeEvaluation.value = res
    if (res.goals) {
      goals.value = res.goals
      if (!selectedGoalId.value && goals.value.length) {
        const incomplete = goals.value.find(g => g.current < g.target) || goals.value[0]
        selectedGoalId.value = incomplete.id
      }
    }
    if (res.ai_status) aiStatus.value = res.ai_status
  } catch (err) {
    app.showMessage(err.message || 'Erro ao avaliar gasto.', 'error')
  } finally {
    evaluating.value = false
  }
}

async function handleConfirmDecision(decision) {
  if (!activeEvaluation.value || confirming.value) return
  confirming.value = true

  const snap = { ...activeEvaluation.value }
  const goalIdToSend = decision === 'SAVED' && selectedGoalId.value ? selectedGoalId.value : ''

  try {
    const res = await assistantApi.confirmDecision(auth.token, {
      log_id: snap.log_id,
      decision,
      goal_id: goalIdToSend,
    })

    if (res.goals) goals.value = res.goals
    if (res.budgets) budgets.value = res.budgets
    if (res.financial_summary) financialSummary.value = res.financial_summary

    // Sync real goal progress immediately into global store
    if (res.updated_goal) {
      const idx = dataStore.goals.findIndex(g => g.id === res.updated_goal.id)
      if (idx !== -1) {
        dataStore.goals[idx] = { ...dataStore.goals[idx], current: res.updated_goal.current }
      }
    }

    if (decision === 'SAVED') {
      decisionToast.value = {
        tone: 'saved',
        text: res.updated_goal
          ? `+${formatCurrency(snap.amount)} adicionados à meta "${res.updated_goal.name}" (${res.updated_goal.progress_percentage.toFixed(0)}%)!`
          : `Economia de ${formatCurrency(snap.amount)} registrada!`,
      }
      app.showMessage(decisionToast.value.text, 'success')
    } else {
      decisionToast.value = {
        tone: 'spent',
        text: `Decisão registrada (${formatCurrency(snap.amount)}).`,
      }
    }
    setTimeout(() => { decisionToast.value = null }, 4500)

    activeEvaluation.value = null
    spendForm.value.description = ''
    spendForm.value.amount = null
  } catch (err) {
    app.showMessage(err.message || 'Erro ao confirmar decisão.', 'error')
  } finally {
    confirming.value = false
  }
}

function verdictLabel(verdict) {
  if (verdict === 'APPROVED') return 'Aprovado'
  if (verdict === 'DENIED') return 'Desaconselhado'
  return 'Atenção'
}

// ── AI Settings Actions ──────────────────────────────────────

function selectProviderCard(providerId) {
  settingsForm.value.provider = providerId
  const saved = savedProvidersList.value.find(p => p.id === providerId)
  settingsForm.value.model = saved?.savedModel || selectedProviderInfo.value.defaultModel
  settingsForm.value.api_key = ''
  testResult.value = null
  loadProviderModels()
}

function onProviderChange() {
  selectProviderCard(settingsForm.value.provider)
}

async function handleTestAI() {
  if (testingSettings.value) return
  if (!settingsForm.value.api_key.trim() && !selectedSavedProvider.value.hasKey) {
    modelsError.value = ''
    testResult.value = { ok: false, error: 'Informe uma chave de API antes de testar.' }
    return
  }
  testingSettings.value = true
  modelsError.value = ''
  testResult.value = null
  try {
    const res = await assistantApi.testSettings(auth.token, {
      provider: settingsForm.value.provider,
      model: settingsForm.value.model,
      api_key: settingsForm.value.api_key,
    })
    testResult.value = res
  } catch (err) {
    testResult.value = { ok: false, error: err.message || 'Falha ao testar conexão.' }
  } finally {
    testingSettings.value = false
  }
}

async function handleSaveSettings(clearKey = false) {
  if (savingSettings.value) return
  savingSettings.value = true
  try {
    const updated = await assistantApi.updateSettings(auth.token, {
      provider: settingsForm.value.provider,
      model: settingsForm.value.model || selectedProviderInfo.value.defaultModel,
      api_key: clearKey ? '' : settingsForm.value.api_key,
      clear_api_key: clearKey,
    })
    aiStatus.value = updated
    settingsForm.value.api_key = ''
    app.showMessage(
      clearKey ? 'Chave de IA removida.' : 'IA configurada com sucesso!',
      'success'
    )
    if (!clearKey) activeTab.value = 'chat'
  } catch (err) {
    app.showMessage(err.message || 'Erro ao salvar configuração de IA.', 'error')
  } finally {
    savingSettings.value = false
  }
}

function goToGoals() {
  isOpen.value = false
  router.push({ name: 'goals' })
}

// Listen for external open trigger (e.g. keyboard shortcut or old route redirect)
function onExternalToggle() {
  toggleWidget()
}
function onExternalOpen(e) {
  const targetTab = e?.detail?.tab
  if (!isOpen.value) {
    isOpen.value = true
    if (!loaded.value) fetchOverview()
  }
  if (targetTab === 'spend' || targetTab === 'chat' || targetTab === 'settings') {
    activeTab.value = targetTab
  }
}
function onKeydown(e) {
  if (e.key === 'Escape' && isOpen.value) {
    isOpen.value = false
  }
}

watch(activeTab, (tab) => {
  if (tab === 'chat') scrollChatToBottom()
})

onMounted(() => {
  window.addEventListener('gofund-toggle-assistant', onExternalToggle)
  window.addEventListener('gofund-open-assistant', onExternalOpen)
  window.addEventListener('keydown', onKeydown)
})

onUnmounted(() => {
  window.removeEventListener('gofund-toggle-assistant', onExternalToggle)
  window.removeEventListener('gofund-open-assistant', onExternalOpen)
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <div class="ai-widget-root">
    <!-- Floating Trigger Button (estilo IA flutuante) -->
    <button
      type="button"
      class="ai-fab"
      :class="{ 'is-open': isOpen }"
      aria-label="Abrir Assistente IA"
      :title="isOpen ? 'Fechar Assistente IA (Esc)' : 'Assistente IA GoFund (G)'"
      @click="toggleWidget"
    >
      <i v-if="isOpen" class="fa-solid fa-xmark"></i>
      <template v-else>
        <i class="fa-solid fa-wand-magic-sparkles"></i>
        <span class="ai-fab-label">IA</span>
      </template>
    </button>

    <!-- Floating Chat Window / Mobile Sheet -->
    <transition name="ai-pop">
      <section
        v-if="isOpen"
        class="ai-drawer"
        :class="{ 'is-expanded': isExpanded }"
        role="dialog"
        aria-label="Assistente Financeiro IA"
      >
        <!-- Header -->
        <header class="ai-drawer-head">
          <div class="ai-head-brand">
            <div class="ai-head-icon">
              <i class="fa-solid fa-wand-magic-sparkles"></i>
            </div>
            <div>
              <h3>Assistente GoFund</h3>
              <span class="ai-head-status" :class="{ live: aiStatus.configured }">
                <span class="dot"></span>
                {{ aiStatusBadge }}
                <template v-if="financialSummary.total_saved_month > 0">
                  • {{ formatCurrency(financialSummary.total_saved_month) }} salvos
                </template>
              </span>
            </div>
          </div>

          <div class="ai-head-actions">
            <button
              type="button"
              class="icon-btn"
              title="Configurar chave de IA"
              :class="{ active: activeTab === 'settings' }"
              @click="activeTab === 'settings' ? (activeTab = 'chat') : openSettingsTab()"
            >
              <i class="fa-solid fa-sliders"></i>
            </button>
            <button
              type="button"
              class="icon-btn hide-mobile"
              :title="isExpanded ? 'Tamanho padrão' : 'Expandir janela'"
              @click="isExpanded = !isExpanded"
            >
              <i class="fa-solid" :class="isExpanded ? 'fa-compress' : 'fa-expand'"></i>
            </button>
            <button
              type="button"
              class="icon-btn"
              title="Fechar"
              @click="isOpen = false"
            >
              <i class="fa-solid fa-xmark"></i>
            </button>
          </div>
        </header>

        <!-- Mode Switcher Tabs -->
        <div class="ai-tabs">
          <button
            type="button"
            class="ai-tab"
            :class="{ active: activeTab === 'chat' }"
            @click="activeTab = 'chat'"
          >
            <i class="fa-regular fa-comments"></i> Conversar
          </button>
          <button
            type="button"
            class="ai-tab"
            :class="{ active: activeTab === 'spend' }"
            @click="activeTab = 'spend'"
          >
            <i class="fa-solid fa-scale-balanced"></i> Posso gastar?
          </button>
        </div>

        <!-- TAB 1: CONVERSATIONAL CHAT -->
        <div v-if="activeTab === 'chat'" class="ai-tab-body chat-body">
          <!-- Subtle notice when no external LLM key is configured -->
          <div v-if="loaded && !aiStatus.configured" class="ai-key-strip">
            <span>Modo local ativo. Conecte Groq ou OpenRouter grátis para IA completa.</span>
            <button type="button" class="link-btn" @click="openSettingsTab">Configurar</button>
          </div>

          <div ref="chatScrollRef" class="ai-messages">
            <div v-if="!messages.length" class="ai-welcome">
              <div class="welcome-orb">
                <i class="fa-solid fa-wand-magic-sparkles"></i>
              </div>
              <h4>Pergunte sobre suas finanças</h4>
              <p>Eu consulto suas contas, transações, orçamentos e metas reais em tempo real.</p>
              <div class="prompt-list">
                <button
                  v-for="p in contextualPrompts"
                  :key="p"
                  type="button"
                  class="prompt-pill"
                  :disabled="sendingChat"
                  @click="handleSendMessage(p)"
                >
                  {{ p }}
                </button>
              </div>
            </div>

            <div
              v-for="m in messages"
              :key="m.id"
              class="msg-row"
              :class="m.role"
            >
              <div class="msg-bubble" :class="m.role">
                <!-- eslint-disable-next-line vue/no-v-html -->
                <div v-html="renderMessageHtml(m.content)"></div>
              </div>
            </div>

            <div v-if="sendingChat" class="msg-row assistant">
              <div class="msg-bubble assistant typing">
                <i class="fa-solid fa-spinner fa-spin"></i> Pensando...
              </div>
            </div>
          </div>

          <div v-if="messages.length" class="chat-toolbar">
            <div class="mini-chips">
              <button
                v-for="p in contextualPrompts.slice(0, 2)"
                :key="p"
                type="button"
                class="mini-chip"
                :disabled="sendingChat"
                @click="handleSendMessage(p)"
              >
                {{ p }}
              </button>
            </div>
            <button type="button" class="clear-link" title="Limpar conversa" @click="handleClearChat">
              <i class="fa-regular fa-trash-can"></i>
            </button>
          </div>

          <form class="ai-composer" @submit.prevent="handleSendMessage()">
            <input
              ref="chatInputRef"
              v-model="chatInput"
              type="text"
              placeholder="Pergunte qualquer coisa..."
              maxlength="2000"
              :disabled="sendingChat"
              required
            />
            <button type="submit" class="send-btn" :disabled="sendingChat || !chatInput.trim()" aria-label="Enviar">
              <i class="fa-solid fa-paper-plane"></i>
            </button>
          </form>
        </div>

        <!-- TAB 2: SPEND EVALUATOR ("POSSO GASTAR?" → DESISTIR PARA METAS REAIS) -->
        <div v-else-if="activeTab === 'spend'" class="ai-tab-body scroll-body">
          <p class="tab-intro">
            Simule uma compra antes de gastar. Se decidir desistir, o valor vai direto para uma das <strong>suas Metas</strong>.
          </p>

          <div v-if="decisionToast" class="inline-toast" :class="decisionToast.tone">
            {{ decisionToast.text }}
          </div>

          <form class="spend-form" @submit.prevent="handleEvaluateSpend">
            <label>
              <span>O que você quer comprar?</span>
              <input
                v-model="spendForm.description"
                type="text"
                placeholder="Ex: Jantar, Tênis, Jogo..."
                required
              />
            </label>

            <div class="spend-row">
              <label>
                <span>Valor (R$)</span>
                <input
                  v-model.number="spendForm.amount"
                  type="number"
                  min="0.01"
                  step="0.01"
                  placeholder="0,00"
                  required
                />
              </label>

              <label>
                <span>Categoria</span>
                <select v-model="spendForm.category">
                  <option v-for="c in availableCategories" :key="c.name" :value="c.name">
                    {{ c.label }}
                  </option>
                  <option v-if="!availableCategories.length" value="Geral">Geral</option>
                </select>
              </label>
            </div>

            <button type="submit" class="btn primary" :disabled="evaluating">
              <i v-if="evaluating" class="fa-solid fa-spinner fa-spin"></i>
              <i v-else class="fa-solid fa-magnifying-glass-dollar"></i>
              {{ evaluating ? 'Analisando...' : 'Analisar Gasto' }}
            </button>
          </form>

          <div v-if="activeEvaluation" class="verdict-card" :class="`v-${activeEvaluation.verdict.toLowerCase()}`">
            <div class="verdict-head">
              <span class="verdict-pill">{{ verdictLabel(activeEvaluation.verdict) }}</span>
              <strong>{{ formatCurrency(activeEvaluation.amount) }}</strong>
            </div>
            <h4>{{ activeEvaluation.headline }}</h4>
            <p>{{ activeEvaluation.argument }}</p>

            <div class="goal-box">
              <label v-if="goals.length">
                <span>Se desistir, somar em qual Meta sua?</span>
                <select v-model="selectedGoalId">
                  <option v-for="g in goals" :key="g.id" :value="g.id">
                    {{ g.name }} ({{ formatCurrency(g.current) }} / {{ formatCurrency(g.target) }})
                  </option>
                  <option value="">Apenas registrar economia</option>
                </select>
              </label>
              <div v-else class="no-goals">
                <span>Nenhuma meta cadastrada ainda.</span>
                <button type="button" class="link-btn" @click="goToGoals">Criar meta</button>
              </div>
            </div>

            <div class="verdict-btns">
              <button
                type="button"
                class="btn-save"
                :disabled="confirming"
                @click="handleConfirmDecision('SAVED')"
              >
                <i class="fa-solid fa-shield-heart"></i> Desisti de gastar!
              </button>
              <button
                type="button"
                class="btn ghost tiny"
                :disabled="confirming"
                @click="handleConfirmDecision('SPENT')"
              >
                Vou comprar
              </button>
            </div>
          </div>
        </div>

        <!-- TAB 3: AI PROVIDER SETTINGS -->
        <div v-else class="ai-tab-body scroll-body">
          <div class="settings-top">
            <h4>Configurar Chave de IA</h4>
            <button type="button" class="link-btn" @click="activeTab = 'chat'">← Voltar ao chat</button>
          </div>
          <p class="tab-intro">
            Você pode salvar <strong>uma chave para cada provedor</strong> sem sobrescrever as outras. Clique em um provedor abaixo para editar ou ativar.
          </p>

          <!-- Saved Providers Vault Cards -->
          <div class="provider-vault-grid">
            <button
              v-for="p in savedProvidersList"
              :key="p.id"
              type="button"
              class="provider-card"
              :class="{
                selected: settingsForm.provider === p.id,
                'has-key': p.hasKey,
                active: p.isActive,
              }"
              @click="selectProviderCard(p.id)"
            >
              <div class="provider-card-top">
                <strong>{{ p.shortName }}</strong>
                <span v-if="p.isActive" class="pv-badge active">Ativo</span>
                <span v-else-if="p.hasKey" class="pv-badge saved">Salva</span>
                <span v-else class="pv-badge empty">Sem chave</span>
              </div>
              <span class="provider-card-key">
                {{ p.hasKey ? p.keyPreview : 'Clique para adicionar' }}
              </span>
            </button>
          </div>

          <div class="settings-fields">
            <label>
              <span>Chave de API — {{ selectedSavedProvider.shortName }}</span>
              <input
                v-model="settingsForm.api_key"
                type="password"
                autocomplete="off"
                :placeholder="selectedSavedProvider.hasKey ? `Salva: ${selectedSavedProvider.keyPreview} (vazio mantém)` : 'Cole sua API Key aqui'"
                @blur="settingsForm.api_key.trim() && loadProviderModels()"
              />
              <small>
                {{ selectedProviderInfo.keyHint }} —
                <a :href="selectedProviderInfo.url" target="_blank" rel="noopener noreferrer">Gerar chave</a>
              </small>
            </label>

            <label>
              <span class="model-label-row">
                <span>Modelo ativo na sua conta</span>
                <button type="button" class="link-btn" :disabled="loadingModels" @click="loadProviderModels">
                  {{ loadingModels ? 'Buscando...' : '↻ Atualizar lista' }}
                </button>
              </span>
              <select v-if="availableModels.length" v-model="settingsForm.model">
                <option v-for="m in availableModels" :key="m.id" :value="m.id">{{ m.label }}</option>
              </select>
              <input
                v-else
                v-model="settingsForm.model"
                type="text"
                :placeholder="selectedProviderInfo.defaultModel"
              />
              <small v-if="modelsError && !(testResult && !testResult.ok)" style="color:#f59e0b">{{ modelsError }}</small>
            </label>
          </div>

          <div v-if="testResult" class="test-box" :class="testResult.ok ? 'ok' : 'err'">
            <strong>{{ testResult.ok ? 'Conexão OK!' : 'Falha no teste' }}</strong>
            <p>{{ testResult.ok ? testResult.reply : testResult.error }}</p>
          </div>

          <div class="settings-actions">
            <button type="button" class="btn ghost tiny" :disabled="testingSettings" @click="handleTestAI">
              {{ testingSettings ? 'Testando...' : 'Testar' }}
            </button>
            <button type="button" class="btn primary tiny" :disabled="savingSettings" @click="handleSaveSettings(false)">
              {{ savingSettings ? 'Salvando...' : (selectedSavedProvider.hasKey && !settingsForm.api_key.trim() ? `Usar ${selectedSavedProvider.shortName}` : 'Salvar e Ativar') }}
            </button>
            <button
              v-if="selectedSavedProvider.hasKey"
              type="button"
              class="btn ghost tiny danger-text"
              :disabled="savingSettings"
              @click="handleSaveSettings(true)"
            >
              Remover {{ selectedSavedProvider.shortName }}
            </button>
          </div>
        </div>
      </section>
    </transition>
  </div>
</template>

<style scoped>
.ai-widget-root {
  position: fixed;
  right: 20px;
  bottom: 20px;
  z-index: 900;
}

.ai-fab {
  height: 54px;
  min-width: 54px;
  padding: 0 18px;
  border-radius: 999px;
  border: 1px solid rgba(255, 255, 255, 0.18);
  background: linear-gradient(135deg, #5e7fff, #8b5cf6);
  color: #fff;
  font-weight: 800;
  font-size: 0.95rem;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.45rem;
  cursor: pointer;
  box-shadow: 0 10px 28px rgba(94, 127, 255, 0.42);
  transition: transform 0.18s ease, box-shadow 0.18s ease;
}

.ai-fab:hover {
  transform: translateY(-2px);
  box-shadow: 0 14px 34px rgba(94, 127, 255, 0.52);
}

.ai-fab.is-open {
  width: 52px;
  padding: 0;
  background: var(--surface, #182032);
  color: var(--text, #f8fafc);
  border: 1.5px solid var(--border, rgba(148, 163, 184, 0.35));
  box-shadow: 0 8px 22px rgba(15, 23, 42, 0.22);
}

.ai-fab {
  display: none !important;
}

.ai-fab.is-open i {
  color: var(--text, #f8fafc);
  font-size: 1.1rem;
}

.ai-drawer {
  position: fixed;
  right: 20px;
  bottom: 86px;
  width: 416px;
  max-width: calc(100vw - 24px);
  height: min(650px, calc(100vh - 104px));
  max-height: calc(100vh - 104px);
  display: flex;
  flex-direction: column;
  border-radius: 18px;
  border: 1px solid var(--border, rgba(255, 255, 255, 0.12));
  background: var(--surface, #0f172a);
  color: var(--text, #f8fafc);
  box-shadow: 0 22px 54px rgba(0, 0, 0, 0.45);
  overflow: hidden;
}

.ai-drawer.is-expanded {
  width: 560px;
  height: 700px;
  max-height: calc(100vh - 104px);
}

@media (max-width: 640px) {
  .ai-widget-root {
    right: 14px;
    bottom: 16px;
  }

  .ai-drawer {
    right: 0;
    left: 0;
    bottom: 0;
    width: 100vw;
    max-width: 100vw;
    height: 86vh;
    max-height: 86vh;
    border-radius: 20px 20px 0 0;
    z-index: 950;
  }

  .hide-mobile {
    display: none !important;
  }
}

.ai-drawer-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  padding: 0.85rem 1rem;
  background: linear-gradient(135deg, rgba(94, 127, 255, 0.18), rgba(139, 92, 246, 0.14));
  border-bottom: 1px solid var(--border);
}

.ai-head-brand {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  min-width: 0;
}

.ai-head-icon {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  background: linear-gradient(135deg, #5e7fff, #8b5cf6);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 0.95rem;
  flex-shrink: 0;
}

.ai-drawer-head h3 {
  margin: 0;
  font-size: 0.95rem;
  font-weight: 800;
}

.ai-head-status {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  font-size: 0.72rem;
  color: var(--text-secondary);
}

.ai-head-status .dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #f59e0b;
}

.ai-head-status.live .dot {
  background: #10b981;
}

.ai-head-actions {
  display: flex;
  align-items: center;
  gap: 0.25rem;
}

.icon-btn {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  border: 0;
  background: transparent;
  color: var(--text-secondary);
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.icon-btn:hover,
.icon-btn.active {
  background: rgba(94, 127, 255, 0.18);
  color: var(--text);
}

.ai-tabs {
  display: grid;
  grid-template-columns: 1fr 1fr;
  border-bottom: 1px solid var(--border);
  background: var(--surface-alt);
}

.ai-tab {
  border: 0;
  background: transparent;
  color: var(--text-secondary);
  font-size: 0.8rem;
  font-weight: 700;
  padding: 0.6rem 0.5rem;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 0.4rem;
  border-bottom: 2px solid transparent;
}

.ai-tab.active {
  color: var(--text);
  border-bottom-color: #5e7fff;
  background: var(--surface);
}

.ai-tab-body {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.scroll-body {
  overflow-y: auto;
  padding: 0.9rem 1rem;
  gap: 0.75rem;
}

.ai-key-strip {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  padding: 0.5rem 0.85rem;
  font-size: 0.75rem;
  background: rgba(94, 127, 255, 0.1);
  border-bottom: 1px solid var(--border);
  color: var(--text-secondary);
}

.link-btn {
  border: 0;
  background: transparent;
  color: #6b8cff;
  font-weight: 700;
  font-size: 0.76rem;
  cursor: pointer;
  white-space: nowrap;
}

.link-btn:hover { text-decoration: underline; }

.ai-messages {
  flex: 1;
  overflow-y: auto;
  padding: 0.85rem 0.9rem;
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
}

.ai-welcome {
  margin: auto;
  text-align: center;
  padding: 0.6rem 0.4rem;
}

.welcome-orb {
  width: 44px;
  height: 44px;
  margin: 0 auto 0.65rem;
  border-radius: 14px;
  background: rgba(94, 127, 255, 0.15);
  color: #6b8cff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.2rem;
}

.ai-welcome h4 {
  margin: 0 0 0.3rem;
  font-size: 0.95rem;
}

.ai-welcome p {
  margin: 0 0 0.9rem;
  font-size: 0.8rem;
  color: var(--text-secondary);
}

.prompt-list {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
}

.prompt-pill {
  text-align: left;
  border: 1px solid var(--border);
  background: var(--surface-alt);
  color: var(--text);
  font-size: 0.78rem;
  padding: 0.5rem 0.75rem;
  border-radius: 10px;
  cursor: pointer;
  transition: border-color 0.15s ease, background 0.15s ease;
}

.prompt-pill:hover:not(:disabled) {
  border-color: #5e7fff;
  background: rgba(94, 127, 255, 0.12);
}

.msg-row {
  display: flex;
}

.msg-row.user { justify-content: flex-end; }
.msg-row.assistant { justify-content: flex-start; }

.msg-bubble {
  max-width: 86%;
  padding: 0.6rem 0.82rem;
  border-radius: 14px;
  font-size: 0.84rem;
  line-height: 1.45;
  word-break: break-word;
}

.msg-bubble.user {
  background: linear-gradient(135deg, #5e7fff, #6d5dfc);
  color: #fff;
  border-bottom-right-radius: 4px;
}

.msg-bubble.assistant {
  background: var(--surface-alt);
  border: 1px solid var(--border);
  color: var(--text);
  border-bottom-left-radius: 4px;
}

.chat-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.4rem;
  padding: 0.4rem 0.75rem;
  border-top: 1px solid var(--border);
}

.mini-chips {
  display: flex;
  gap: 0.35rem;
  overflow-x: auto;
  scrollbar-width: none;
}

.mini-chip {
  border: 1px solid var(--border);
  background: var(--surface-alt);
  color: var(--text-secondary);
  font-size: 0.7rem;
  padding: 0.24rem 0.55rem;
  border-radius: 999px;
  white-space: nowrap;
  cursor: pointer;
}

.mini-chip:hover { color: var(--text); border-color: #5e7fff; }

.clear-link {
  border: 0;
  background: transparent;
  color: var(--text-secondary);
  cursor: pointer;
  padding: 0.2rem 0.35rem;
}

.clear-link:hover { color: #ef4444; }

.ai-composer {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.65rem 0.75rem;
  border-top: 1px solid var(--border);
  background: var(--surface);
}

.ai-composer input {
  flex: 1;
  border-radius: 999px;
  padding: 0.55rem 0.9rem;
  font-size: 0.84rem;
}

.send-btn {
  width: 38px;
  height: 38px;
  border-radius: 50%;
  border: 0;
  background: linear-gradient(135deg, #5e7fff, #8b5cf6);
  color: #fff;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.send-btn:disabled { opacity: 0.45; cursor: not-allowed; }

/* Spend Tab */
.tab-intro {
  margin: 0;
  font-size: 0.8rem;
  color: var(--text-secondary);
  line-height: 1.4;
}

.inline-toast {
  padding: 0.55rem 0.75rem;
  border-radius: 10px;
  font-size: 0.8rem;
  font-weight: 600;
}

.inline-toast.saved {
  background: rgba(16, 185, 129, 0.14);
  border: 1px solid rgba(16, 185, 129, 0.4);
  color: #10b981;
}

.inline-toast.spent {
  background: rgba(245, 158, 11, 0.14);
  border: 1px solid rgba(245, 158, 11, 0.4);
  color: #f59e0b;
}

.spend-form {
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
}

.spend-form label,
.settings-fields label {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  font-size: 0.78rem;
  font-weight: 600;
}

.spend-row {
  display: grid;
  grid-template-columns: 0.9fr 1.1fr;
  gap: 0.55rem;
}

.verdict-card {
  border-radius: 12px;
  padding: 0.8rem;
  border: 1px solid var(--border);
  background: var(--surface-alt);
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.verdict-card.v-approved { border-color: rgba(16, 185, 129, 0.5); background: rgba(16, 185, 129, 0.08); }
.verdict-card.v-warning { border-color: rgba(245, 158, 11, 0.5); background: rgba(245, 158, 11, 0.08); }
.verdict-card.v-denied { border-color: rgba(239, 68, 68, 0.5); background: rgba(239, 68, 68, 0.08); }

.verdict-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 0.8rem;
}

.verdict-pill {
  font-size: 0.7rem;
  font-weight: 800;
  text-transform: uppercase;
  padding: 0.14rem 0.5rem;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.12);
}

.verdict-card h4 { margin: 0; font-size: 0.88rem; }
.verdict-card p { margin: 0; font-size: 0.8rem; color: var(--text-secondary); line-height: 1.4; }

.goal-box {
  padding-top: 0.45rem;
  border-top: 1px solid var(--border);
}

.goal-box label {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  font-size: 0.76rem;
  font-weight: 600;
}

.no-goals {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 0.76rem;
  color: var(--text-secondary);
}

.verdict-btns {
  display: flex;
  gap: 0.45rem;
  margin-top: 0.2rem;
}

.btn-save {
  flex: 1;
  border: 0;
  border-radius: 9px;
  padding: 0.5rem 0.75rem;
  background: #10b981;
  color: #042f2e;
  font-weight: 800;
  font-size: 0.8rem;
  cursor: pointer;
}

.btn-save:hover:not(:disabled) { background: #34d399; }

/* Settings Tab */
.settings-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.settings-top h4 { margin: 0; font-size: 0.92rem; }

.provider-vault-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.45rem;
}

.provider-card {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  text-align: left;
  padding: 0.55rem 0.65rem;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface-alt);
  color: var(--text);
  cursor: pointer;
  transition: border-color 0.15s ease, background 0.15s ease;
}

.provider-card:hover {
  border-color: rgba(94, 127, 255, 0.55);
}

.provider-card.selected {
  border-color: #5e7fff;
  background: rgba(94, 127, 255, 0.12);
}

.provider-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.35rem;
  font-size: 0.8rem;
}

.provider-card-key {
  font-size: 0.7rem;
  font-family: 'JetBrains Mono', monospace;
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pv-badge {
  font-size: 0.65rem;
  font-weight: 700;
  padding: 0.08rem 0.4rem;
  border-radius: 999px;
}

.pv-badge.active {
  background: rgba(16, 185, 129, 0.2);
  color: #10b981;
}

.pv-badge.saved {
  background: rgba(94, 127, 255, 0.2);
  color: #8ea8ff;
}

.pv-badge.empty {
  background: var(--border);
  color: var(--text-secondary);
}

.settings-fields {
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
}

.model-label-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
}

.settings-fields small {
  font-weight: 400;
  font-size: 0.73rem;
  color: var(--text-secondary);
}

.settings-fields small a {
  color: #6b8cff;
  text-decoration: underline;
}

.test-box {
  padding: 0.6rem 0.75rem;
  border-radius: 10px;
  font-size: 0.78rem;
}

.test-box.ok {
  background: rgba(16, 185, 129, 0.12);
  border: 1px solid rgba(16, 185, 129, 0.4);
  color: #10b981;
}

.test-box.err {
  background: rgba(239, 68, 68, 0.12);
  border: 1px solid rgba(239, 68, 68, 0.4);
  color: #f87171;
}

.test-box p { margin: 0.2rem 0 0; color: var(--text); }

.settings-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
  padding-top: 0.5rem;
  padding-bottom: 0.25rem;
  position: sticky;
  bottom: -0.9rem;
  background: var(--surface, #0f172a);
  border-top: 1px solid var(--border);
  margin-top: auto;
}

/* Transition */
.ai-pop-enter-active,
.ai-pop-leave-active {
  transition: opacity 0.2s ease, transform 0.22s cubic-bezier(0.16, 1, 0.3, 1);
}
.ai-pop-enter-from,
.ai-pop-leave-to {
  opacity: 0;
  transform: translateY(14px) scale(0.96);
}

@media (max-width: 900px) {
  .ai-fab {
    display: none !important;
  }
  .ai-drawer {
    bottom: 68px !important;
    right: 0 !important;
    left: 0 !important;
    width: 100vw !important;
    max-width: 100vw !important;
    height: calc(100vh - 120px) !important;
    max-height: calc(100vh - 120px) !important;
    border-radius: 20px 20px 0 0 !important;
    border-bottom: 0 !important;
  }
}
</style>
