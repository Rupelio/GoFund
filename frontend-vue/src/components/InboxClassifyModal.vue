<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useDataStore } from '../stores/data.js'
import { useAppStore } from '../stores/app.js'
import AppIcon from './AppIcon.vue'
import { formatCurrency, getTodayDate } from '../helpers.js'

const data = useDataStore()
const app = useAppStore()

const item = computed(() => data.activeInboxItem)
const saving = ref(false)
const listening = ref(false)
let recognition = null

const form = ref({
  description: '',
  amount: 0,
  category: 'Alimentação',
  type: 'despesa',
  method: 'credito',
  accountId: '',
  date: getTodayDate(),
})

watch(item, (val) => {
  if (!val) return
  form.value = {
    description: val.parsedDescription || '',
    amount: Number(val.parsedAmount || 0),
    category: val.suggestedCategory || 'Alimentação',
    type: val.parsedType || 'despesa',
    method: val.parsedMethod || 'credito',
    accountId: val.suggestedAccountId || '',
    date: (val.receivedAt && val.receivedAt.length >= 10) ? val.receivedAt.slice(0, 10) : getTodayDate(),
  }
}, { immediate: true })

const quickCategories = computed(() => {
  const base = ['Alimentação', 'Delivery', 'Transporte', 'Compras', 'Saúde', 'Lazer', 'Assinaturas', 'Outros']
  const set = new Set([form.value.category, ...base, ...data.allCategoryNames])
  return [...set].filter(Boolean).slice(0, 8)
})

const budgetImpact = computed(() => {
  if (form.value.type !== 'despesa' || !form.value.category) return null
  const catLower = form.value.category.toLowerCase()
  const b = data.budgets.find(x => x.category.toLowerCase() === catLower)
  if (!b) return null
  const monthly = data.monthlyTransactions(app.currentMonth)
  const spent = monthly
    .filter(t => (t.type === 'despesa' || t.type === 'investimento') && t.category.toLowerCase() === catLower)
    .reduce((s, t) => s + (Number(t.amount) || 0), 0)
  const after = spent + (Number(form.value.amount) || 0)
  const left = Number(b.limit) - after
  return {
    limit: Number(b.limit),
    after,
    left,
    over: left < 0,
  }
})

const speechSupported = computed(() => {
  return typeof window !== 'undefined' && Boolean(window.SpeechRecognition || window.webkitSpeechRecognition)
})

function toggleVoice() {
  if (!speechSupported.value) {
    app.showMessage('Ditado por voz não suportado neste navegador.', 'info')
    return
  }
  if (listening.value && recognition) {
    recognition.stop()
    listening.value = false
    return
  }
  const SR = window.SpeechRecognition || window.webkitSpeechRecognition
  recognition = new SR()
  recognition.lang = 'pt-BR'
  recognition.interimResults = false
  recognition.maxAlternatives = 1
  listening.value = true

  recognition.onresult = (event) => {
    const spoken = String(event.results?.[0]?.[0]?.transcript || '').trim()
    if (!spoken) return
    form.value.description = spoken
    const low = spoken.toLowerCase()
    const match = quickCategories.value.find(c => low.includes(c.toLowerCase()))
    if (match) form.value.category = match
    app.showMessage(`Voz capturada: "${spoken}"`, 'success')
  }
  recognition.onerror = () => {
    listening.value = false
    app.showMessage('Não foi possível captar o microfone.', 'error')
  }
  recognition.onend = () => {
    listening.value = false
  }
  recognition.start()
}

function close() {
  if (listening.value && recognition) recognition.stop()
  data.activeInboxItem = null
}

function handleEscKey(e) {
  if (e.key === 'Escape' && item.value) {
    close()
  }
}

onMounted(() => window.addEventListener('keydown', handleEscKey))
onUnmounted(() => window.removeEventListener('keydown', handleEscKey))

async function handleConfirm() {
  if (!item.value || saving.value) return
  saving.value = true
  try {
    if (item.value.isLocalDemo) {
      const ok = await data.saveTransaction({
        description: form.value.description || item.value.parsedDescription,
        amount: form.value.amount,
        category: form.value.category,
        type: form.value.type,
        method: form.value.method,
        accountId: form.value.accountId || undefined,
        date: form.value.date,
        recurrence: 'none',
        installments: 0,
      })
      if (ok) {
        data.inboxItems = data.inboxItems.filter(i => i.id !== item.value.id)
        data.activeInboxItem = null
      }
    } else {
      await data.confirmInboxItem(item.value.id, { ...form.value })
    }
  } finally {
    saving.value = false
  }
}

async function handleDismiss() {
  if (!item.value) return
  if (item.value.isLocalDemo) {
    data.inboxItems = data.inboxItems.filter(i => i.id !== item.value.id)
    data.activeInboxItem = null
    return
  }
  await data.dismissInboxItem(item.value.id)
}
</script>

<template>
  <Teleport to="body">
    <div v-if="item" class="v2-inbox-backdrop" @click.self="close">
      <section class="v2-inbox-modal" role="dialog" aria-modal="true" aria-label="Classificar gasto capturado">
        <div class="v2-inbox-handle"></div>

        <header class="v2-inbox-top">
          <span class="v2-badge primary">
            <AppIcon name="card" :size="12" />
            <span>{{ item.sourceApp }} • {{ form.method === 'credito' ? 'Cartão de Crédito' : form.method === 'pix' ? 'PIX' : 'Débito' }}</span>
          </span>
          <button class="v2-icon-btn" type="button" aria-label="Fechar" @click="close">
            <AppIcon name="x" :size="16" />
          </button>
        </header>

        <div class="v2-inbox-amount v2-mono">{{ formatCurrency(form.amount) }}</div>
        <p v-if="item.rawBody" class="v2-inbox-raw">{{ item.rawBody }}</p>

        <form class="v2-inbox-form" @submit.prevent="handleConfirm">
          <label class="v2-inbox-lbl">
            <span>O que foi esse gasto?</span>
            <div class="v2-inbox-voice-row">
              <input v-model="form.description" type="text" maxlength="80" required placeholder="Ex: Almoço iFood, Mercado..." />
              <button
                type="button"
                class="v2-mic-btn"
                :class="{ listening }"
                :title="listening ? 'Ouvindo...' : 'Ditar por voz'"
                aria-label="Ditar descrição e categoria por voz"
                @click="toggleVoice"
              >
                <AppIcon name="mic" :size="18" />
              </button>
            </div>
            <small>Toque no microfone para ditar a descrição e categoria por voz.</small>
          </label>

          <div class="v2-inbox-lbl">
            <span>Categoria sugerida</span>
            <div class="v2-inbox-chips">
              <button
                v-for="cat in quickCategories"
                :key="cat"
                type="button"
                class="v2-pchip"
                :class="{ active: form.category === cat }"
                @click="form.category = cat"
              >
                <AppIcon v-if="form.category === cat" name="check" :size="12" />
                <span>{{ cat }}</span>
              </button>
            </div>
          </div>

          <div class="v2-inbox-row2">
            <label class="v2-inbox-lbl">
              <span>Valor (R$)</span>
              <input v-model.number="form.amount" type="number" min="0.01" step="0.01" required />
            </label>
            <label class="v2-inbox-lbl">
              <span>Conta / Cartão</span>
              <select v-model="form.accountId">
                <option value="">Sem conta</option>
                <option v-for="acc in data.accounts" :key="acc.id" :value="acc.id">{{ acc.name }}</option>
              </select>
            </label>
          </div>

          <div v-if="budgetImpact" class="v2-inbox-budget" :class="{ over: budgetImpact.over }">
            <AppIcon :name="budgetImpact.over ? 'alert' : 'check'" :size="15" />
            <span v-if="!budgetImpact.over">
              Dentro do limite de {{ form.category }} (restam {{ formatCurrency(budgetImpact.left) }})
            </span>
            <span v-else>
              Atenção: ultrapassa o limite de {{ form.category }} em {{ formatCurrency(Math.abs(budgetImpact.left)) }}
            </span>
          </div>

          <footer class="v2-inbox-actions">
            <button type="button" class="v2-btn" @click="handleDismiss">Ignorar</button>
            <button type="submit" class="v2-btn primary" style="flex:1" :disabled="saving">
              <AppIcon name="check" :size="15" />
              <span>{{ saving ? 'Registrando...' : 'Registrar Gasto' }}</span>
            </button>
          </footer>
        </form>
      </section>
    </div>
  </Teleport>
</template>

<style scoped>
.v2-inbox-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(15, 23, 42, 0.55);
  backdrop-filter: blur(4px);
  z-index: 2050;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 1rem;
}
.v2-inbox-modal {
  width: min(440px, 100%);
  background: var(--v2-surface);
  border: 1px solid var(--v2-border);
  border-radius: 22px;
  padding: 1.25rem 1.35rem 1.4rem;
  box-shadow: var(--v2-shadow-lg);
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  max-height: 92vh;
  overflow-y: auto;
}
.v2-inbox-handle {
  display: none;
  width: 42px;
  height: 4px;
  border-radius: 999px;
  background: var(--v2-border-strong);
  margin: 0 auto 0.25rem;
}
.v2-inbox-top { display: flex; align-items: center; justify-content: space-between; gap: 0.5rem; }
.v2-inbox-amount { font-size: 2rem; font-weight: 800; color: var(--v2-text); letter-spacing: -0.03em; }
.v2-inbox-raw { margin: 0; font-size: 0.76rem; color: var(--v2-text-3); background: var(--v2-surface-2); padding: 0.5rem 0.7rem; border-radius: 9px; }
.v2-inbox-form { display: flex; flex-direction: column; gap: 0.85rem; }
.v2-inbox-lbl { display: flex; flex-direction: column; gap: 0.35rem; }
.v2-inbox-lbl > span { font-size: 0.8rem; font-weight: 700; color: var(--v2-text); }
.v2-inbox-lbl > small { font-size: 0.72rem; color: var(--v2-text-3); }
.v2-inbox-lbl input,
.v2-inbox-lbl select {
  background-color: var(--v2-surface-2);
  border: 1px solid var(--v2-border);
  color: var(--v2-text);
  border-radius: 10px;
  padding: 0.55rem 0.75rem;
  font-family: inherit;
  font-size: 0.86rem;
}
.v2-inbox-voice-row { display: flex; gap: 0.5rem; align-items: center; }
.v2-inbox-voice-row input { flex: 1; }
.v2-mic-btn {
  width: 42px; height: 42px; border-radius: 11px; border: 0;
  background: var(--v2-primary); color: #fff; display: grid; place-items: center; cursor: pointer; flex-shrink: 0;
}
.v2-mic-btn.listening { background: var(--v2-red); }
.v2-inbox-chips { display: flex; flex-wrap: wrap; gap: 0.4rem; }
.v2-pchip {
  display: inline-flex; align-items: center; gap: 0.3rem; padding: 0.35rem 0.7rem; border-radius: 999px;
  border: 1px solid var(--v2-border); background: var(--v2-surface-2); color: var(--v2-text-2);
  font-family: inherit; font-size: 0.76rem; font-weight: 700; cursor: pointer;
}
.v2-pchip.active { background: var(--v2-green); border-color: var(--v2-green); color: #fff; }
.v2-inbox-row2 { display: grid; grid-template-columns: 1fr 1fr; gap: 0.65rem; }
.v2-inbox-budget {
  display: flex; align-items: center; gap: 0.45rem; padding: 0.6rem 0.75rem; border-radius: 10px;
  background: var(--v2-green-soft); color: var(--v2-green); font-size: 0.78rem; font-weight: 700;
}
.v2-inbox-budget.over { background: var(--v2-red-soft); color: var(--v2-red); }
.v2-inbox-actions { display: flex; gap: 0.6rem; margin-top: 0.25rem; }

@media (max-width: 640px) {
  .v2-inbox-backdrop { align-items: flex-end; padding: 0; }
  .v2-inbox-modal { border-bottom-left-radius: 0; border-bottom-right-radius: 0; width: 100%; }
  .v2-inbox-handle { display: block; }
}
</style>
