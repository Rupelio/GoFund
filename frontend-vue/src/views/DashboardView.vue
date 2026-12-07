<template>
  <div class="v2-dash">
    <!-- Main 2-Column Editorial Grid -->
    <div class="v2-dash-grid">
      <!-- LEFT COLUMN: Hero Balance + Daily Grouped Statement + Cash Flow Chart -->
      <div class="v2-dash-col">
        <!-- Hero Card: Saldo Livre Disponível -->
        <section class="v2-card v2-hero-card">
          <div class="v2-hero-top">
            <span class="v2-kpi-label">Saldo Livre Disponível</span>
            <span class="v2-badge" :class="healthStatus.tone">
              <AppIcon :name="healthStatus.icon" :size="13" />
              <span>{{ healthStatus.label }}</span>
            </span>
          </div>

          <div
            class="v2-hero-balance v2-mono"
            :class="dd.balance >= 0 ? '' : 'v2-tone-red'"
          >
            {{ formatCurrency(dd.balance) }}
          </div>

          <div class="v2-hero-metrics">
            <div class="v2-hero-metric">
              <span class="v2-hm-label">
                <AppIcon name="arrowUpRight" :size="13" class="v2-tone-green" />
                Receitas
              </span>
              <strong class="v2-mono v2-tone-green">{{ formatCurrency(dd.income) }}</strong>
            </div>
            <div class="v2-hero-metric">
              <span class="v2-hm-label">
                <AppIcon name="arrowDownRight" :size="13" class="v2-tone-red" />
                Despesas
              </span>
              <strong class="v2-mono v2-tone-red">{{ formatCurrency(dd.expense) }}</strong>
            </div>
            <div class="v2-hero-metric">
              <span class="v2-hm-label">
                <AppIcon name="trend" :size="13" class="v2-tone-primary" />
                Investido
              </span>
              <strong class="v2-mono v2-tone-primary">{{ formatCurrency(totalPortfolioValue) }}</strong>
            </div>
            <div class="v2-hero-metric">
              <span class="v2-hm-label">
                <AppIcon name="card" :size="13" class="v2-tone-amber" />
                Fatura atual
              </span>
              <strong class="v2-mono v2-tone-amber">{{ formatCurrency(dd.creditCard) }}</strong>
            </div>
            <div class="v2-hero-metric">
              <span class="v2-hm-label">
                <AppIcon name="bank" :size="13" />
                Patrimônio
              </span>
              <strong class="v2-mono" :class="data.netWorth >= 0 ? '' : 'v2-tone-red'">{{ formatCurrency(data.netWorth) }}</strong>
            </div>
          </div>
        </section>

        <!-- Extrato por Dia -->
        <section class="v2-card">
          <div class="v2-card-head">
            <div>
              <h2 class="v2-card-title">Extrato por Dia</h2>
              <p class="v2-card-sub">Últimas movimentações de {{ app.monthLabel }}</p>
            </div>
            <button type="button" class="v2-btn sm" @click="router.push({ name: 'transactions' })">
              <span>Ver tudo</span>
              <AppIcon name="chevronRight" :size="14" />
            </button>
          </div>

          <div v-if="groupedRecentTx.length" class="v2-days-stack">
            <div v-for="group in groupedRecentTx" :key="group.date" class="v2-day-group">
              <div class="v2-day-header">
                <span>{{ group.label }}</span>
                <span class="v2-mono">{{ group.items.length }} {{ group.items.length === 1 ? 'item' : 'itens' }}</span>
              </div>
              <div v-for="t in group.items" :key="t.id + (t.isVirtual ? '-v' : '')" class="v2-tx-row">
                <div class="v2-tx-icon" :class="t.type">
                  <AppIcon :name="getCategoryIconName(t.category)" :size="17" />
                </div>
                <div class="v2-tx-main">
                  <p class="v2-tx-title">{{ t.description }}</p>
                  <p class="v2-tx-meta">
                    <span>{{ getMethodLabel(t.method) }}</span>
                    <span>•</span>
                    <span>{{ t.category }}</span>
                    <span v-if="t.installments > 1" class="v2-badge">{{ t.installmentNumber || 1 }}/{{ t.installments }}</span>
                  </p>
                </div>
                <div class="v2-tx-right">
                  <span
                    class="v2-tx-amount"
                    :class="t.type === 'receita' ? 'v2-tone-green' : t.type === 'investimento' ? 'v2-tone-primary' : ''"
                  >
                    {{ t.type === 'receita' ? '+' : '-' }} {{ formatCurrency(t.amount) }}
                  </span>
                </div>
              </div>
            </div>
          </div>

          <div v-else class="v2-empty-box">
            <p class="v2-empty-title">Nenhuma movimentação em {{ app.monthLabel }}</p>
            <p class="v2-empty-sub">Registre um lançamento manual ou importe o extrato CSV do seu banco.</p>
            <div style="display:flex;gap:0.5rem;justify-content:center;flex-wrap:wrap;margin-top:0.75rem">
              <button type="button" class="v2-btn primary sm" @click="openNewTx">
                <AppIcon name="plus" :size="14" />
                <span>Novo Lançamento</span>
              </button>
              <button type="button" class="v2-btn sm" @click="triggerCsvImport">
                <AppIcon name="upload" :size="14" />
                <span>Importar CSV</span>
              </button>
            </div>
          </div>
        </section>

        <!-- Fluxo de Caixa (Chart) -->
        <section class="v2-card">
          <div class="v2-card-head">
            <div>
              <h2 class="v2-card-title">Fluxo de Caixa no Mês</h2>
              <p class="v2-card-sub">Evolução diária acumulada do caixa e patrimônio</p>
            </div>
          </div>
          <div class="v2-chart-box">
            <canvas ref="cashFlowCanvas"></canvas>
          </div>
        </section>
      </div>

      <!-- RIGHT COLUMN: Captured Mobile Inbox + AI Assistant Tip + Budget Capsules + Alerts + Category Donut -->
      <div class="v2-dash-col">
        <!-- Gastos capturados do celular (Caixa de Entrada) -->
        <section class="v2-card v2-inbox-card">
          <div class="v2-card-head" style="margin-bottom:0.75rem">
            <div style="display:flex;align-items:center;gap:0.5rem">
              <AppIcon name="bell" :size="16" class="v2-tone-primary" />
              <h2 class="v2-card-title">Gastos capturados do celular</h2>
            </div>
            <div style="display:flex;align-items:center;gap:0.4rem">
              <button type="button" class="v2-icon-btn" title="Atualizar capturas" aria-label="Atualizar capturas" @click="data.fetchInbox()">
                <AppIcon name="refresh" :size="14" />
              </button>
              <span v-if="data.inboxCount > 0" class="v2-badge primary">{{ data.inboxCount }} pendente(s)</span>
              <button v-else type="button" class="v2-btn sm" @click="data.simulateInboxNotification()">
                <AppIcon name="bell" :size="13" />
                <span>Simular captura</span>
              </button>
            </div>
          </div>

          <template v-if="data.inboxItems.length">
            <div class="v2-inbox-item">
              <div class="v2-inbox-item-top">
                <span class="v2-inbox-src">{{ data.inboxItems[0].sourceApp }} • {{ getMethodLabel(data.inboxItems[0].parsedMethod) }}</span>
                <strong class="v2-mono" :class="data.inboxItems[0].parsedType === 'receita' ? 'v2-tone-green' : 'v2-tone-red'">
                  {{ data.inboxItems[0].parsedType === 'receita' ? '+' : '-' }} {{ formatCurrency(data.inboxItems[0].parsedAmount) }}
                </strong>
              </div>
              <p class="v2-inbox-desc">{{ data.inboxItems[0].parsedDescription }}</p>
              <div class="v2-inbox-actions">
                <button
                  type="button"
                  class="v2-btn primary sm"
                  @click="quickConfirmInbox(data.inboxItems[0])"
                >
                  <AppIcon name="check" :size="13" />
                  <span>Confirmar {{ data.inboxItems[0].suggestedCategory }}</span>
                </button>
                <button
                  type="button"
                  class="v2-btn soft-primary sm"
                  @click="data.activeInboxItem = data.inboxItems[0]"
                >
                  <AppIcon name="mic" :size="13" />
                  <span>Classificar / Voz</span>
                </button>
                <button
                  type="button"
                  class="v2-icon-btn"
                  title="Ignorar"
                  aria-label="Ignorar notificação"
                  @click="data.dismissInboxItem(data.inboxItems[0].id)"
                >
                  <AppIcon name="x" :size="14" />
                </button>
              </div>
            </div>
            <p v-if="data.inboxCount > 1" class="v2-inbox-more">
              + {{ data.inboxCount - 1 }} outra(s) compra(s) aguardando classificação
            </p>
          </template>
          <p v-else class="v2-inbox-empty">
            Nenhuma compra pendente. Ative bancos em
            <button type="button" class="v2-inline-link" @click="router.push({ name: 'settings' })">Configurações</button>
            ou clique em <strong>Simular captura</strong>.
          </p>
        </section>

        <!-- Dica do Assistente GoFund -->
        <section class="v2-card v2-ai-tip-card">
          <div class="v2-ai-tip-head">
            <span class="v2-ai-tip-icon">
              <AppIcon name="sparkles" :size="17" />
            </span>
            <div>
              <h2 class="v2-card-title">Dica do Assistente GoFund</h2>
              <p class="v2-card-sub">Análise em tempo real do seu ritmo mensal</p>
            </div>
          </div>
          <p class="v2-ai-tip-text">{{ assistantInsightText }}</p>
          <div class="v2-ai-tip-actions">
            <button type="button" class="v2-btn primary sm" @click="openAssistant('spend')">
              <AppIcon name="shield" :size="14" />
              <span>Simular compra (Posso gastar?)</span>
            </button>
            <button type="button" class="v2-btn sm" @click="openAssistant('chat')">
              <AppIcon name="sparkles" :size="14" />
              <span>Abrir chat IA</span>
            </button>
          </div>
        </section>

        <!-- Orçamentos em Cápsula -->
        <section class="v2-card">
          <div class="v2-card-head">
            <div>
              <h2 class="v2-card-title">Orçamentos em Cápsula</h2>
              <p class="v2-card-sub">Limites mais próximos do teto</p>
            </div>
            <button type="button" class="v2-btn sm" @click="router.push({ name: 'budgets' })">
              <span>Gerenciar</span>
              <AppIcon name="chevronRight" :size="14" />
            </button>
          </div>

          <div v-if="topBudgetCapsules.length" class="v2-capsule-list">
            <div v-for="b in topBudgetCapsules" :key="b.id || b.category" class="v2-capsule-item">
              <div class="v2-capsule-row">
                <span class="v2-capsule-name">
                  {{ b.category }}
                  <span class="v2-capsule-period">({{ b.period === 'weekly' ? 'Semanal' : 'Mensal' }})</span>
                </span>
                <span class="v2-mono v2-capsule-vals">
                  {{ formatCurrency(b.spent) }} / {{ formatCurrency(b.limit) }}
                </span>
              </div>
              <div class="v2-progress" :class="b.tone">
                <span :style="{ width: Math.min(b.pct, 100) + '%' }"></span>
              </div>
              <div class="v2-capsule-foot">
                <span :class="b.tone === 'red' ? 'v2-tone-red' : b.tone === 'amber' ? 'v2-tone-amber' : ''">
                  {{ b.remaining >= 0 ? `Livre: ${formatCurrency(b.remaining)}` : `Estourado em ${formatCurrency(Math.abs(b.remaining))}` }}
                </span>
                <span class="v2-mono">{{ b.pct.toFixed(0) }}%</span>
              </div>
            </div>
          </div>
          <div v-else class="v2-empty-inline">
            <span>Nenhum orçamento configurado ainda.</span>
            <button type="button" class="v2-btn sm" @click="router.push({ name: 'budgets' })">Criar limite</button>
          </div>
        </section>

        <!-- Alertas Ativos -->
        <section v-if="allAlerts.length" class="v2-card">
          <div class="v2-card-head">
            <h2 class="v2-card-title">Alertas do Mês</h2>
            <span class="v2-badge">{{ allAlerts.length }}</span>
          </div>
          <div class="v2-alerts-stack">
            <div v-for="alert in allAlerts" :key="alert.id" class="v2-alert-row" :class="alert.type">
              <AppIcon :name="alert.iconName" :size="16" />
              <span class="v2-alert-msg">{{ alert.text }}</span>
              <button type="button" class="v2-alert-x" aria-label="Dispensar alerta" @click="dismissAlert(alert.id)">
                <AppIcon name="x" :size="14" />
              </button>
            </div>
          </div>
        </section>

        <!-- Gastos por Categoria -->
        <section class="v2-card">
          <div class="v2-card-head">
            <div>
              <h2 class="v2-card-title">Gastos por Categoria</h2>
              <p class="v2-card-sub">Distribuição das despesas em {{ app.monthLabel }}</p>
            </div>
          </div>
          <div v-show="hasExpensesInMonth" class="v2-donut-box">
            <canvas ref="expenseByCategoryCanvas"></canvas>
          </div>
          <p v-if="!hasExpensesInMonth" class="v2-empty-inline">Sem despesas lançadas neste mês.</p>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, nextTick, inject } from 'vue'
import { useRouter } from 'vue-router'
import { useDataStore } from '../stores/data.js'
import { useAppStore } from '../stores/app.js'
import AppIcon from '../components/AppIcon.vue'
import { getCategoryIconName } from '../utils/categoryIcons.js'
import {
  formatCurrency, round2, getChartTheme, getChartColors,
  getMonthlyTransactions, getMonthShift, getYAxisConfig, getMethodLabel,
  getTodayDate, getInvestmentStats, getClosingCash,
  getInvestmentCategories, isInvestmentRedemption, isCashAffectingTransaction,
} from '../helpers.js'

const router = useRouter()
const data = useDataStore()
const app = useAppStore()
const triggerCsvImport = inject('triggerCsvImport', () => {})

const cashFlowCanvas = ref(null)
const expenseByCategoryCanvas = ref(null)
let cashFlowChart = null
let expenseChart = null

function isCashForKpi(t) {
  return isCashAffectingTransaction(t, {
    excludeInternalTransfers: app.neutralizeInternalTransfersInKpis === true,
  })
}

const dd = computed(() => data.dashboardData)

const totalPortfolioValue = computed(() => {
  if (data.investmentAssets.length) {
    return data.investmentAssets
      .filter(a => (a.currency || 'BRL') === 'BRL')
      .reduce((sum, a) => {
        const price = a.currentPrice ?? a.averagePrice ?? 0
        return sum + (Number(a.quantity || 0) * Number(price || 0))
      }, 0)
  }
  return data.investmentStats?.totalInvested || dd.value.investment || 0
})

const healthStatus = computed(() => {
  if (dd.value.balance < 0) {
    return { label: 'Saldo negativo', tone: 'red', icon: 'alert' }
  }
  if (dd.value.income > 0 && dd.value.expense / dd.value.income > 0.85) {
    return { label: 'Ritmo de atenção', tone: 'amber', icon: 'alert' }
  }
  return { label: 'Ritmo saudável', tone: 'green', icon: 'check' }
})

// ── Daily Grouped Recent Statement ────────────────────
function formatDayHeading(dateStr) {
  const today = getTodayDate()
  const [ty, tm, td] = today.split('-').map(Number)
  const yestDate = new Date(ty, tm - 1, td - 1)
  const yesterday = `${yestDate.getFullYear()}-${String(yestDate.getMonth() + 1).padStart(2, '0')}-${String(yestDate.getDate()).padStart(2, '0')}`

  const [y, m, d] = dateStr.split('-').map(Number)
  const dt = new Date(y, m - 1, d)
  const shortLabel = dt.toLocaleDateString('pt-BR', { day: '2-digit', month: 'short' }).replace('.', '').toUpperCase()
  if (dateStr === today) return `HOJE • ${shortLabel}`
  if (dateStr === yesterday) return `ONTEM • ${shortLabel}`
  return shortLabel
}

const groupedRecentTx = computed(() => {
  const sorted = [...(dd.value.monthly || [])]
    .sort((a, b) => String(b.date).localeCompare(String(a.date)) || String(b.createdAt || '').localeCompare(String(a.createdAt || '')))
    .slice(0, 8)
  const groups = new Map()
  for (const t of sorted) {
    const key = t.date || 'sem-data'
    if (!groups.has(key)) {
      groups.set(key, { date: key, label: formatDayHeading(key), items: [] })
    }
    groups.get(key).items.push(t)
  }
  return [...groups.values()]
})

// ── Budget Capsules (unified computation for both capsules & alerts) ──
const allBudgetStates = computed(() => {
  const monthly = data.monthlyTransactions(app.currentMonth)
  const todayStr = getTodayDate()
  const [ty, tm, td] = todayStr.split('-').map(Number)
  const today = new Date(ty, tm - 1, td)
  const offset = (today.getDay() + 6) % 7
  const mon = new Date(ty, tm - 1, td - offset)
  const sun = new Date(mon.getFullYear(), mon.getMonth(), mon.getDate() + 6)
  const fmt = dt => `${dt.getFullYear()}-${String(dt.getMonth() + 1).padStart(2, '0')}-${String(dt.getDate()).padStart(2, '0')}`
  const weekStart = fmt(mon)
  const weekEnd = fmt(sun)

  return data.budgets
    .map(b => {
      const period = b.period === 'weekly' ? 'weekly' : 'monthly'
      const catKey = b.category.toLowerCase()
      const list = period === 'weekly'
        ? data.transactions.filter(t => (t.type === 'despesa' || t.type === 'investimento') && t.date >= weekStart && t.date <= weekEnd && t.category.toLowerCase() === catKey)
        : monthly.filter(t => (t.type === 'despesa' || t.type === 'investimento') && t.category.toLowerCase() === catKey)
      const spent = list.reduce((s, t) => s + (Number(t.amount) || 0), 0)
      const limit = Number(b.limit) || 0
      const pct = limit > 0 ? (spent / limit) * 100 : 0
      const remaining = limit - spent
      const tone = pct > 100 || pct >= 90 ? 'red' : pct >= 70 ? 'amber' : 'green'
      return { ...b, period, spent, limit, pct, remaining, tone }
    })
    .sort((a, b) => b.pct - a.pct)
})

const topBudgetCapsules = computed(() => allBudgetStates.value.slice(0, 4))

// ── Contextual AI Assistant Tip ───────────────────────
const assistantInsightText = computed(() => {
  const overBudget = topBudgetCapsules.value.find(b => b.pct > 100)
  if (overBudget) {
    return `O limite de ${overBudget.category} passou em ${formatCurrency(Math.abs(overBudget.remaining))}. Antes da próxima compra, use o simulador "Posso gastar?" para proteger seu saldo livre.`
  }
  const [y, m] = app.currentMonth.split('-').map(Number)
  const totalDays = new Date(y, m, 0).getDate()
  const todayStr = getTodayDate()
  const day = app.currentMonth === todayStr.slice(0, 7) ? Number(todayStr.slice(8, 10)) : 1
  const remainingDays = Math.max(1, totalDays - day + 1)
  if (dd.value.balance > 0) {
    const safePerDay = dd.value.balance / remainingDays
    return `Mantendo um ritmo de até ${formatCurrency(safePerDay)}/dia nos próximos ${remainingDays} dias, você fecha ${app.monthLabel} no azul com folga para suas metas.`
  }
  return `Peça ao Assistente IA um diagnóstico rápido dos seus maiores gastos de ${app.monthLabel} ou simule uma compra antes de passar no cartão.`
})

function openAssistant(tab = 'chat') {
  window.dispatchEvent(new CustomEvent('gofund-open-assistant', { detail: { tab } }))
}

function openNewTx() {
  app.requestNewTransaction()
  router.push({ name: 'transactions' })
}

async function quickConfirmInbox(notif) {
  if (!notif) return
  if (notif.isLocalDemo) {
    data.activeInboxItem = notif
    return
  }
  await data.confirmInboxItem(notif.id, {
    description: notif.parsedDescription,
    amount: notif.parsedAmount,
    category: notif.suggestedCategory || 'Outros',
    type: notif.parsedType || 'despesa',
    method: notif.parsedMethod || 'credito',
    accountId: notif.suggestedAccountId || '',
  })
}

// ── Dismissible Alerts (ZERO emojis) ──────────────────
function loadDismissed() {
  try {
    const raw = localStorage.getItem('gofund_dismissed_alerts')
    if (raw) {
      const obj = JSON.parse(raw)
      if (obj.month === app.currentMonth) return new Set(obj.ids)
    }
  } catch {}
  return new Set()
}
function saveDismissed(s) {
  localStorage.setItem('gofund_dismissed_alerts', JSON.stringify({ month: app.currentMonth, ids: [...s] }))
}
const dismissedAlerts = ref(loadDismissed())
watch(() => app.currentMonth, () => { dismissedAlerts.value = loadDismissed() })

function dismissAlert(id) {
  dismissedAlerts.value.add(id)
  dismissedAlerts.value = new Set(dismissedAlerts.value)
  saveDismissed(dismissedAlerts.value)
}

const allAlerts = computed(() => {
  const alerts = []

  allBudgetStates.value.forEach(b => {
    if (b.spent > b.limit) {
      alerts.push({ id: `budget-over-${b.id || b.category}`, type: 'danger', iconName: 'alert', text: `Orçamento de "${b.category}" excedido: ${formatCurrency(b.spent)} / ${formatCurrency(b.limit)} (${b.pct.toFixed(0)}%)` })
    } else if (b.spent > b.limit * 0.85) {
      alerts.push({ id: `budget-warn-${b.id || b.category}`, type: 'warning', iconName: 'alert', text: `"${b.category}" atingiu ${b.pct.toFixed(0)}% do orçamento (${formatCurrency(b.spent)} / ${formatCurrency(b.limit)})` })
    }
  })

  const today = new Date(`${getTodayDate()}T00:00:00`)
  data.goals.forEach(g => {
    if (g.current >= g.target || !g.dueDate) return
    const due = new Date(`${g.dueDate}T00:00:00`)
    const diff = Math.ceil((due - today) / 86400000)
    if (diff < 0) {
      alerts.push({ id: `goal-over-${g.id || g.name}`, type: 'danger', iconName: 'target', text: `Meta "${g.name}" venceu há ${Math.abs(diff)} dias — faltam ${formatCurrency(g.target - g.current)}` })
    } else if (diff <= 15) {
      alerts.push({ id: `goal-warn-${g.id || g.name}`, type: 'warning', iconName: 'target', text: `Meta "${g.name}" vence em ${diff} dias — faltam ${formatCurrency(g.target - g.current)}` })
    }
  })

  return alerts.filter(a => !dismissedAlerts.value.has(a.id))
})

const hasExpensesInMonth = computed(() => {
  return data.monthlyTransactions(app.currentMonth).some(t => t.type === 'despesa' && isCashForKpi(t))
})

// ── Charts ────────────────────────────────────────────
function renderCashFlowChart() {
  if (!cashFlowCanvas.value || typeof Chart === 'undefined') return
  if (cashFlowChart) cashFlowChart.destroy()
  const theme = getChartTheme()
  const transactions = getMonthlyTransactions(data.transactions, app.currentMonth)
  const [y, m] = app.currentMonth.split('-').map(Number)
  const days = new Date(y, m, 0).getDate()
  const daily = new Array(days).fill(0)
  const dailyPatri = new Array(days).fill(0)
  const invCats = getInvestmentCategories(data.transactions)
  transactions.forEach(t => {
    const d = Number(t.date.slice(8, 10)) - 1
    if (d >= 0 && d < days) {
      if (!isCashForKpi(t)) return
      const isRedempt = isInvestmentRedemption(t, invCats)
      daily[d] += (t.type === 'receita' ? 1 : -1) * t.amount
      if (t.type === 'receita' && !isRedempt) dailyPatri[d] += t.amount
      else if (t.type === 'despesa') dailyPatri[d] -= t.amount
    }
  })
  const labels = []; const cumulative = []; const patriCumulative = []
  const prevMonth = getMonthShift(app.currentMonth, -1)
  const prevClosing = getClosingCash(data.transactions, prevMonth, {
    excludeInternalTransfers: app.neutralizeInternalTransfersInKpis === true,
  })
  let running = prevClosing; let patriRunning = prevClosing
  const investStats = getInvestmentStats(data.transactions)
  const dailyYield = days > 0 ? investStats.estimatedMonthlyYield / days : 0
  for (let i = 0; i < days; i++) {
    running += daily[i]
    patriRunning += dailyPatri[i] + dailyYield
    cumulative.push(round2(running))
    patriCumulative.push(round2(patriRunning))
    labels.push(String(i + 1).padStart(2, '0'))
  }
  const pos = cumulative[cumulative.length - 1] >= 0
  const datasets = [
    { label: 'Fluxo de caixa', data: cumulative, borderColor: pos ? theme.positiveColor : theme.negativeColor, backgroundColor: pos ? theme.positiveFill : theme.negativeFill, fill: true, tension: 0.35, pointRadius: 1, pointHoverRadius: 5, borderWidth: 2 },
  ]
  if (investStats.totalInvested > 0) {
    datasets.push({ label: 'Patrimônio (c/ rendimentos)', data: patriCumulative, borderColor: theme.patrimonioColor, backgroundColor: 'transparent', borderDash: [4, 3], tension: 0.35, pointRadius: 1, pointHoverRadius: 5, borderWidth: 2, fill: false })
  }
  const allData = [cumulative]
  if (investStats.totalInvested > 0) allData.push(patriCumulative)
  cashFlowChart = new Chart(cashFlowCanvas.value, {
    type: 'line',
    data: { labels, datasets },
    options: {
      responsive: true, maintainAspectRatio: false,
      layout: { padding: { left: 4, right: 8, top: 6, bottom: 2 } },
      interaction: { mode: 'index', intersect: false },
      plugins: {
        legend: { display: datasets.length > 1, labels: { color: theme.labelColor, usePointStyle: true, boxWidth: 8, padding: 10, font: { size: 11 } } },
        tooltip: { callbacks: { label: c => `${c.dataset.label}: ${formatCurrency(c.parsed.y || 0)}` } },
      },
      scales: {
        x: { grid: { color: theme.gridColor }, ticks: { color: theme.labelColor, maxTicksLimit: 10, font: { size: 11 } } },
        y: getYAxisConfig(theme, allData),
      },
    },
  })
}

function renderExpenseByCategoryChart() {
  if (!expenseByCategoryCanvas.value || typeof Chart === 'undefined') return
  if (expenseChart) expenseChart.destroy()
  const theme = getChartTheme()
  const monthly = data.monthlyTransactions(app.currentMonth)
  const expenses = monthly.filter(t => t.type === 'despesa' && isCashForKpi(t))
  const groups = {}
  expenses.forEach(t => { groups[t.category] = (groups[t.category] || 0) + t.amount })
  const sorted = Object.entries(groups).sort((a, b) => b[1] - a[1])
  if (!sorted.length) return
  const labels = sorted.map(([cat]) => cat)
  const values = sorted.map(([, val]) => round2(val))
  const colors = getChartColors(labels.length)
  expenseChart = new Chart(expenseByCategoryCanvas.value, {
    type: 'doughnut',
    data: { labels, datasets: [{ data: values, backgroundColor: colors, borderWidth: 0 }] },
    options: {
      responsive: true, maintainAspectRatio: false, cutout: '64%',
      plugins: {
        legend: { position: 'right', labels: { color: theme.labelColor, padding: 10, boxWidth: 10, usePointStyle: true, font: { size: 11 } } },
        tooltip: { callbacks: { label: ctx => `${ctx.label}: ${formatCurrency(ctx.parsed)}` } },
      },
    },
  })
}

function renderAllCharts() {
  nextTick(() => { renderCashFlowChart(); renderExpenseByCategoryChart() })
}

watch(() => [app.currentMonth, app.theme, data.transactions.length], renderAllCharts, { deep: true })
onMounted(renderAllCharts)
</script>

<style scoped>
.v2-dash-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.55fr) minmax(0, 1fr);
  gap: 1.15rem;
  align-items: start;
}
.v2-dash-col {
  display: flex;
  flex-direction: column;
  gap: 1.15rem;
  min-width: 0;
}
@media (max-width: 1120px) {
  .v2-dash-grid { grid-template-columns: 1fr; }
}

.v2-hero-card {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}
.v2-hero-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
}
.v2-hero-balance {
  font-size: clamp(1.75rem, 3vw, 2.35rem);
  font-weight: 800;
  letter-spacing: -0.03em;
  color: var(--v2-text);
  line-height: 1.1;
}
.v2-hero-metrics {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(115px, 1fr));
  gap: 0.75rem;
  padding-top: 0.85rem;
  border-top: 1px solid var(--v2-border);
}
.v2-hero-metric {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
}
.v2-hm-label {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  font-size: 0.74rem;
  font-weight: 600;
  color: var(--v2-text-3);
}
.v2-hero-metric strong {
  font-size: 0.92rem;
  font-weight: 700;
}

.v2-days-stack {
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
}

.v2-ai-tip-card {
  background: linear-gradient(135deg, var(--v2-primary-soft) 0%, var(--v2-surface) 100%);
  border-color: var(--v2-primary-border);
}
.v2-inbox-card { border-color: var(--v2-primary-border); }
.v2-inbox-item {
  background: var(--v2-surface-2);
  border: 1px solid var(--v2-border);
  border-radius: 12px;
  padding: 0.8rem 0.9rem;
  display: flex;
  flex-direction: column;
  gap: 0.45rem;
}
.v2-inbox-item-top { display: flex; justify-content: space-between; align-items: center; gap: 0.5rem; }
.v2-inbox-src { font-size: 0.74rem; font-weight: 700; color: var(--v2-text-3); }
.v2-inbox-desc { margin: 0; font-size: 0.9rem; font-weight: 800; color: var(--v2-text); }
.v2-inbox-actions { display: flex; align-items: center; gap: 0.45rem; flex-wrap: wrap; margin-top: 0.2rem; }
.v2-inbox-more { margin: 0.55rem 0 0; font-size: 0.76rem; color: var(--v2-text-3); }
.v2-inbox-empty { margin: 0; font-size: 0.82rem; color: var(--v2-text-3); line-height: 1.5; }
.v2-inline-link { border: 0; background: transparent; padding: 0; color: var(--v2-primary); font-weight: 700; cursor: pointer; font-family: inherit; font-size: inherit; }
.v2-ai-tip-head {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  margin-bottom: 0.65rem;
}
.v2-ai-tip-icon {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  background: var(--v2-primary);
  color: #fff;
  display: grid;
  place-items: center;
  flex-shrink: 0;
}
.v2-ai-tip-text {
  margin: 0 0 0.9rem;
  font-size: 0.86rem;
  line-height: 1.5;
  color: var(--v2-text-2);
}
.v2-ai-tip-actions {
  display: flex;
  gap: 0.5rem;
  flex-wrap: wrap;
}

.v2-capsule-list {
  display: flex;
  flex-direction: column;
  gap: 0.9rem;
}
.v2-capsule-item {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}
.v2-capsule-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.5rem;
  font-size: 0.84rem;
  flex-wrap: wrap;
}
.v2-capsule-name {
  font-weight: 700;
  color: var(--v2-text);
  min-width: 0;
}
.v2-capsule-period {
  font-weight: 500;
  font-size: 0.75rem;
  color: var(--v2-text-3);
}
.v2-capsule-vals {
  font-size: 0.76rem;
  color: var(--v2-text-2);
  font-weight: 600;
  white-space: nowrap;
  flex-shrink: 0;
}
.v2-capsule-foot {
  display: flex;
  justify-content: space-between;
  font-size: 0.74rem;
  color: var(--v2-text-3);
}

.v2-alerts-stack {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
.v2-alert-row {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  padding: 0.6rem 0.75rem;
  border-radius: 10px;
  font-size: 0.8rem;
  font-weight: 600;
  background: var(--v2-surface-2);
  color: var(--v2-text-2);
}
.v2-alert-row.danger { background: var(--v2-red-soft); color: var(--v2-red); }
.v2-alert-row.warning { background: var(--v2-amber-soft); color: var(--v2-amber); }
.v2-alert-msg { flex: 1; line-height: 1.35; }
.v2-alert-x {
  border: 0;
  background: transparent;
  color: inherit;
  cursor: pointer;
  padding: 2px;
  display: grid;
  place-items: center;
  opacity: 0.75;
}
.v2-alert-x:hover { opacity: 1; }

.v2-chart-box {
  height: 240px;
  position: relative;
}
.v2-donut-box {
  height: 210px;
  position: relative;
}
.v2-empty-box {
  text-align: center;
  padding: 1.75rem 1rem;
  background: var(--v2-surface-2);
  border-radius: 12px;
}
.v2-empty-title { margin: 0; font-weight: 700; color: var(--v2-text); font-size: 0.92rem; }
.v2-empty-sub { margin: 0.25rem 0 0; font-size: 0.82rem; color: var(--v2-text-3); }
.v2-empty-inline {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  font-size: 0.83rem;
  color: var(--v2-text-3);
  margin: 0;
}
</style>
