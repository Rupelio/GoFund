<template>
  <div class="budgets-page">
    <!-- KPI Summary Strip -->
    <section class="budget-kpi-grid">
      <article class="panel budget-kpi-card">
        <span class="kpi-label">{{ summary.primaryLimitLabel }}</span>
        <strong class="kpi-value">{{ formatCurrency(summary.primaryLimit) }}</strong>
        <span class="kpi-sub">
          <template v-if="summary.hasBothPeriods">
            {{ summary.monthlyCount }} mensal(is) • + {{ formatCurrency(summary.weeklyLimit) }}/sem ({{ summary.weeklyCount }} semanal)
          </template>
          <template v-else-if="summary.isWeeklyView">
            {{ summary.weeklyCount }} semanal(is) • ~{{ formatCurrency(summary.weeklyMonthlyEquivalent) }}/mês
          </template>
          <template v-else>
            {{ summary.monthlyCount }} mensal(is)
          </template>
        </span>
      </article>

      <article class="panel budget-kpi-card">
        <span class="kpi-label">{{ summary.primarySpentLabel }}</span>
        <strong class="kpi-value" :class="statusTextClass(summary.overallStatus)">
          {{ formatCurrency(summary.primarySpent) }}
        </strong>
        <span class="kpi-sub">
          {{ summary.overallPct.toFixed(1) }}% do limite {{ summary.isWeeklyView ? 'semanal' : 'mensal' }}
          <template v-if="summary.hasBothPeriods">
            • Semanal: {{ formatCurrency(summary.weeklySpent) }} / {{ formatCurrency(summary.weeklyLimit) }}
          </template>
        </span>
      </article>

      <article class="panel budget-kpi-card">
        <span class="kpi-label">{{ summary.totalExceeded > 0 ? 'Excedido nos Orçamentos' : 'Saldo Livre nos Orçamentos' }}</span>
        <strong class="kpi-value" :class="summary.totalExceeded > 0 ? 'tone-red' : 'tone-green'">
          {{ formatCurrency(summary.totalExceeded > 0 ? summary.totalExceeded : summary.totalFree) }}
        </strong>
        <span class="kpi-sub">
          <template v-if="summary.overCount > 0">
            {{ summary.overCount }} categoria(s) estourada(s)<template v-if="summary.totalFree > 0"> • Livre nas demais: {{ formatCurrency(summary.totalFree) }}</template>
          </template>
          <template v-else-if="summary.warningCount > 0">
            {{ summary.warningCount }} categoria(s) em atenção
          </template>
          <template v-else>
            Todos os limites sob controle
          </template>
        </span>
      </article>

      <article class="panel budget-kpi-card">
        <span class="kpi-label">Comprometimento da Renda</span>
        <strong class="kpi-value">
          <template v-if="summary.monthIncome > 0">{{ summary.incomeCommitmentPct.toFixed(1) }}%</template>
          <template v-else>—</template>
        </strong>
        <span class="kpi-sub">
          <template v-if="summary.monthIncome > 0">
            Receita: {{ formatCurrency(summary.monthIncome) }}<template v-if="summary.weeklyCount > 0 && periodFilter !== 'monthly'"> (equiv. mensal)</template>
          </template>
          <template v-else>
            Sem receitas lançadas em {{ monthLabel }}
          </template>
        </span>
      </article>
    </section>

    <!-- Main Budgets Panel -->
    <section class="panel-grid">
      <article ref="formPanelRef" class="panel panel-large">
        <header class="panel-head budget-panel-head">
          <div>
            <h2>Orçamentos — {{ monthLabel }}</h2>
            <p class="panel-sub">Acompanhe limites mensais e semanais, ritmo diário e lançamentos de cada categoria.</p>
          </div>
          <div class="budget-controls">
            <div class="pill-group" role="group" aria-label="Filtrar ciclo">
              <button type="button" class="pill-btn" :class="{ active: periodFilter === 'all' }" @click="periodFilter = 'all'">Todos</button>
              <button type="button" class="pill-btn" :class="{ active: periodFilter === 'monthly' }" @click="periodFilter = 'monthly'">Mensais</button>
              <button type="button" class="pill-btn" :class="{ active: periodFilter === 'weekly' }" @click="periodFilter = 'weekly'">Semanais</button>
            </div>
            <select v-model="sortBy" class="sort-select" aria-label="Ordenar orçamentos">
              <option value="risk">Mais críticos primeiro</option>
              <option value="alpha">Ordem alfabética</option>
              <option value="limit">Maior limite</option>
            </select>
          </div>
        </header>

        <!-- Create / Edit Form -->
        <form class="budget-form-enhanced" @submit.prevent="handleSubmit">
          <label>
            <span>Categoria</span>
            <select v-model="form.category" required>
              <option value="" disabled>Selecione...</option>
              <option v-for="cat in data.allCategoryNames" :key="cat" :value="cat">{{ cat }}</option>
            </select>
          </label>

          <label>
            <span>Limite (R$)</span>
            <input v-model.number="form.limit" type="number" min="0.01" step="0.01" placeholder="0,00" required />
          </label>

          <label>
            <span>Ciclo</span>
            <select v-model="form.period">
              <option value="monthly">Mensal</option>
              <option value="weekly">Semanal (Seg–Dom)</option>
            </select>
          </label>

          <div class="budget-form-actions">
            <button class="btn primary tiny" type="submit">
              {{ editingId ? 'Atualizar' : 'Salvar Orçamento' }}
            </button>
            <button v-if="editingId" class="btn ghost tiny" type="button" @click="cancelEdit">
              Cancelar
            </button>
          </div>
        </form>

        <!-- Empty State -->
        <div class="stack-list" style="margin-top:1.25rem">
          <template v-if="!filteredBudgetRows.length">
            <div class="info-banner">
              <p><strong><i class="fa-solid fa-sack-dollar"></i> Orçamentos Inteligentes</strong></p>
              <p>Defina limites mensais (ex: Mercado, Moradia) ou semanais (ex: Lazer, Delivery). O sistema calcula automaticamente o ritmo diário seguro e alerta antes de estourar.</p>
            </div>
            <p class="empty-state">
              {{ data.budgets.length ? 'Nenhum orçamento neste filtro de ciclo.' : 'Nenhum orçamento definido. Use o formulário acima para criar seu primeiro orçamento.' }}
            </p>
          </template>

          <!-- Budget Cards -->
          <article
            v-for="b in filteredBudgetRows"
            :key="b.id"
            class="item-card budget-card"
            :class="[`status-${b.status}`, { 'is-expanded': expandedBudgetId === b.id }]"
          >
            <div class="budget-card-top" @click="toggleExpand(b.id)">
              <div class="budget-title-group">
                <div class="budget-title-row">
                  <h4>{{ b.category }}</h4>
                  <span class="cycle-badge" :class="b.period">
                    {{ b.period === 'weekly' ? 'Semanal' : 'Mensal' }}
                  </span>
                  <span class="risk-badge" :class="`risk-${b.status}`">
                    {{ b.statusLabel }}
                  </span>
                </div>
                <p class="budget-amounts">
                  <strong>{{ formatCurrency(b.spent) }}</strong>
                  <span>de {{ formatCurrency(b.limit) }}</span>
                  <span class="pct-pill" :class="`risk-${b.status}`">{{ b.pct.toFixed(1) }}%</span>
                </p>
              </div>

              <div class="budget-right-meta">
                <span class="remaining-line" :class="b.remaining >= 0 ? 'tone-green' : 'tone-red'">
                  {{ b.remaining >= 0 ? `Livre: ${formatCurrency(b.remaining)}` : `Estourado: ${formatCurrency(Math.abs(b.remaining))}` }}
                </span>
                <span class="txn-count-link">
                  {{ b.transactions.length }} lançamento(s)
                  <i class="fa-solid" :class="expandedBudgetId === b.id ? 'fa-chevron-up' : 'fa-chevron-down'"></i>
                </span>
              </div>
            </div>

            <!-- Progress Bar -->
            <div class="progress budget-progress" :class="`bar-${b.status}`" @click="toggleExpand(b.id)">
              <span :style="{ width: Math.min(b.pct, 100) + '%' }"></span>
            </div>

            <!-- Daily Pace & Projection -->
            <div class="budget-pace-row">
              <span v-if="b.paceInfo" class="pace-chip">
                <i class="fa-solid fa-gauge-high"></i>
                {{ b.paceInfo }}
              </span>
              <span
                v-if="b.projectionInfo"
                class="pace-chip"
                :class="{ 'pace-alert': b.projectedOver }"
              >
                <i class="fa-solid" :class="b.projectedOver ? 'fa-triangle-exclamation' : 'fa-chart-line'"></i>
                {{ b.projectionInfo }}
              </span>
              <span v-if="b.period === 'weekly'" class="pace-chip subtle">
                <i class="fa-regular fa-calendar"></i>
                {{ b.periodWindowLabel }}
              </span>
            </div>

            <!-- Card Actions -->
            <div class="mini-actions budget-card-actions">
              <button class="mini-btn" type="button" @click="toggleExpand(b.id)">
                {{ expandedBudgetId === b.id ? 'Ocultar lançamentos' : `Ver lançamentos (${b.transactions.length})` }}
              </button>
              <button class="mini-btn" type="button" @click="editBudget(b)">Editar</button>
              <button class="mini-btn" type="button" @click="confirmDeleteBudget(b)">Excluir</button>
            </div>

            <!-- Drill-down Transactions Drawer -->
            <div v-if="expandedBudgetId === b.id" class="drilldown-box">
              <div v-if="!b.transactions.length" class="drilldown-empty">
                Nenhum lançamento registrado em <strong>{{ b.category }}</strong> neste período.
              </div>
              <ul v-else class="drilldown-list">
                <li v-for="t in b.transactions" :key="t.id" class="drilldown-row">
                  <div class="drilldown-main">
                    <span class="drilldown-date">{{ formatShortDate(t.date) }}</span>
                    <span class="drilldown-desc">{{ t.description }}</span>
                    <span class="drilldown-method">{{ t.method }}</span>
                  </div>
                  <strong class="drilldown-amount">{{ formatCurrency(t.amount) }}</strong>
                </li>
              </ul>
            </div>
          </article>
        </div>
      </article>
    </section>

    <!-- Unbudgeted Categories Alert Section -->
    <section v-if="unbudgetedCategories.length" class="panel-grid" style="margin-top:1.25rem">
      <article class="panel panel-large unbudgeted-panel">
        <header class="panel-head">
          <div>
            <h2><i class="fa-solid fa-bell" style="margin-right:0.45rem;color:#f59e0b"></i>Gastos sem Orçamento em {{ monthLabel }}</h2>
            <p class="panel-sub">Categorias com despesas neste mês que ainda não possuem limite configurado.</p>
          </div>
          <span class="unbudgeted-total">Total: {{ formatCurrency(unbudgetedTotal) }}</span>
        </header>

        <div class="unbudgeted-grid">
          <div v-for="item in unbudgetedCategories" :key="item.category" class="unbudgeted-card">
            <div>
              <strong>{{ item.category }}</strong>
              <p>{{ formatCurrency(item.spent) }} em {{ item.count }} lançamento(s)</p>
            </div>
            <button
              type="button"
              class="btn ghost tiny"
              @click="quickCreateBudget(item)"
            >
              + Criar orçamento
            </button>
          </div>
        </div>
      </article>
    </section>
  </div>
</template>

<script setup>
import { ref, computed, inject } from 'vue'
import { useDataStore } from '../stores/data.js'
import { useAppStore } from '../stores/app.js'
import { formatCurrency, formatMonthLabel, getTodayDate } from '../helpers.js'

const data = useDataStore()
const app = useAppStore()
const confirm = inject('confirm')

const formPanelRef = ref(null)
const form = ref({ category: '', limit: null, period: 'monthly' })
const periodFilter = ref('all')
const sortBy = ref('risk')
const expandedBudgetId = ref(null)

const editingId = computed(() => data.editingBudgetId)
const monthLabel = computed(() => formatMonthLabel(app.currentMonth))

// Compute current ISO week window (Monday to Sunday) for weekly budgets
function getCurrentWeekWindow() {
  const todayStr = getTodayDate()
  const [y, m, d] = todayStr.split('-').map(Number)
  const today = new Date(y, m - 1, d)
  const weekdayOffset = (today.getDay() + 6) % 7 // Mon=0..Sun=6
  const monday = new Date(y, m - 1, d - weekdayOffset)
  const sunday = new Date(monday.getFullYear(), monday.getMonth(), monday.getDate() + 6)

  const fmt = dt => `${dt.getFullYear()}-${String(dt.getMonth() + 1).padStart(2, '0')}-${String(dt.getDate()).padStart(2, '0')}`
  const fmtBR = dt => `${String(dt.getDate()).padStart(2, '0')}/${String(dt.getMonth() + 1).padStart(2, '0')}`

  const daysRemaining = Math.max(1, 7 - weekdayOffset) // including today
  const daysElapsed = weekdayOffset + 1

  return {
    startStr: fmt(monday),
    endStr: fmt(sunday),
    label: `Semana ${fmtBR(monday)} a ${fmtBR(sunday)}`,
    daysElapsed,
    daysRemaining,
  }
}

function getMonthTimeInfo(ym) {
  const [year, month] = ym.split('-').map(Number)
  const totalDays = new Date(year, month, 0).getDate()
  const todayStr = getTodayDate()
  const currentYm = todayStr.slice(0, 7)

  if (ym === currentYm) {
    const dayOfMonth = Math.max(1, Number(todayStr.slice(8, 10)))
    const daysRemaining = Math.max(1, totalDays - dayOfMonth + 1)
    return { isCurrentMonth: true, isPastMonth: false, totalDays, dayOfMonth, daysRemaining }
  }
  return {
    isCurrentMonth: false,
    isPastMonth: ym < currentYm,
    totalDays,
    dayOfMonth: ym < currentYm ? totalDays : 0,
    daysRemaining: ym < currentYm ? 0 : totalDays,
  }
}

const monthlyExpensesList = computed(() => {
  return data.monthlyTransactions(app.currentMonth).filter(
    t => t.type === 'despesa' || t.type === 'investimento'
  )
})

const budgetRows = computed(() => {
  const monthInfo = getMonthTimeInfo(app.currentMonth)
  const weekInfo = getCurrentWeekWindow()

  // Group monthly transactions by lowercase category
  const monthlyByCat = {}
  for (const t of monthlyExpensesList.value) {
    const key = t.category.toLowerCase()
    if (!monthlyByCat[key]) monthlyByCat[key] = []
    monthlyByCat[key].push(t)
  }

  // Group current week transactions by lowercase category (for weekly budgets)
  const weeklyByCat = {}
  for (const t of data.transactions) {
    if (t.type !== 'despesa' && t.type !== 'investimento') continue
    if (!t.date || t.date < weekInfo.startStr || t.date > weekInfo.endStr) continue
    const key = t.category.toLowerCase()
    if (!weeklyByCat[key]) weeklyByCat[key] = []
    weeklyByCat[key].push(t)
  }

  return data.budgets.map(b => {
    const period = b.period === 'weekly' ? 'weekly' : 'monthly'
    const key = b.category.toLowerCase()
    const txns = (period === 'weekly' ? (weeklyByCat[key] || []) : (monthlyByCat[key] || []))
      .slice()
      .sort((a, c) => String(c.date).localeCompare(String(a.date)))

    const spent = txns.reduce((sum, t) => sum + (Number(t.amount) || 0), 0)
    const limit = Number(b.limit) || 0
    const remaining = limit - spent
    const pct = limit > 0 ? (spent / limit) * 100 : 0

    let status = 'green'
    let statusLabel = 'Seguro'
    if (pct > 100) {
      status = 'over'
      statusLabel = 'Estourado'
    } else if (pct >= 90) {
      status = 'red'
      statusLabel = 'Crítico'
    } else if (pct >= 70) {
      status = 'yellow'
      statusLabel = 'Atenção'
    }

    let paceInfo = ''
    let projectionInfo = ''
    let projectedOver = false

    if (period === 'weekly') {
      if (remaining > 0) {
        const perDay = remaining / weekInfo.daysRemaining
        paceInfo = `Pode gastar ${formatCurrency(perDay)}/dia nos próximos ${weekInfo.daysRemaining} dia(s)`
      } else {
        paceInfo = `Limite semanal atingido (${weekInfo.daysRemaining} dia(s) restante(s))`
      }
      if (spent > 0 && weekInfo.daysElapsed > 0) {
        const projected = (spent / weekInfo.daysElapsed) * 7
        projectedOver = projected > limit
        projectionInfo = `Projeção semanal: ${formatCurrency(projected)}`
      }
    } else if (monthInfo.isCurrentMonth) {
      if (remaining > 0) {
        const perDay = remaining / monthInfo.daysRemaining
        paceInfo = `Pode gastar ${formatCurrency(perDay)}/dia (${monthInfo.daysRemaining}d restantes)`
      } else {
        paceInfo = `Limite mensal excedido com ${monthInfo.daysRemaining}d restantes`
      }
      if (spent > 0 && monthInfo.dayOfMonth > 0) {
        const projected = (spent / monthInfo.dayOfMonth) * monthInfo.totalDays
        projectedOver = projected > limit
        projectionInfo = `Projeção do mês: ${formatCurrency(projected)}`
      }
    } else if (monthInfo.isPastMonth) {
      paceInfo = pct > 100 ? 'Mês encerrado acima do limite' : 'Mês encerrado dentro do limite'
    }

    return {
      ...b,
      period,
      spent,
      remaining,
      pct,
      status,
      statusLabel,
      paceInfo,
      projectionInfo,
      projectedOver,
      periodWindowLabel: period === 'weekly' ? weekInfo.label : monthLabel.value,
      transactions: txns,
    }
  })
})

const filteredBudgetRows = computed(() => {
  let rows = budgetRows.value
  if (periodFilter.value !== 'all') {
    rows = rows.filter(b => b.period === periodFilter.value)
  }
  const copy = rows.slice()
  if (sortBy.value === 'risk') {
    copy.sort((a, b) => b.pct - a.pct || a.category.localeCompare(b.category, 'pt-BR'))
  } else if (sortBy.value === 'limit') {
    copy.sort((a, b) => b.limit - a.limit || a.category.localeCompare(b.category, 'pt-BR'))
  } else {
    copy.sort((a, b) => a.category.localeCompare(b.category, 'pt-BR'))
  }
  return copy
})

const summary = computed(() => {
  const rows = filteredBudgetRows.value
  const monthlyRows = rows.filter(b => b.period === 'monthly')
  const weeklyRows = rows.filter(b => b.period === 'weekly')

  const monthlyLimit = monthlyRows.reduce((s, b) => s + b.limit, 0)
  const monthlySpent = monthlyRows.reduce((s, b) => s + b.spent, 0)
  const weeklyLimit = weeklyRows.reduce((s, b) => s + b.limit, 0)
  const weeklySpent = weeklyRows.reduce((s, b) => s + b.spent, 0)

  const monthInfo = getMonthTimeInfo(app.currentMonth)
  const weeksInMonth = monthInfo.totalDays / 7
  const weeklyMonthlyEquivalent = weeklyLimit * weeksInMonth

  const isWeeklyView = periodFilter.value === 'weekly' || (periodFilter.value === 'all' && monthlyRows.length === 0 && weeklyRows.length > 0)
  const hasBothPeriods = periodFilter.value === 'all' && monthlyRows.length > 0 && weeklyRows.length > 0

  // Keep primary total on a single coherent time base (never naively add weekly + monthly)
  const primaryLimit = isWeeklyView ? weeklyLimit : monthlyLimit
  const primarySpent = isWeeklyView ? weeklySpent : monthlySpent
  const primaryLimitLabel = isWeeklyView
    ? 'Total Orçado (Semana)'
    : `Total Orçado Mensal (${monthLabel.value})`
  const primarySpentLabel = isWeeklyView
    ? 'Total Gasto (Semana)'
    : hasBothPeriods
      ? 'Total Gasto (Mensais)'
      : 'Total Gasto nos Orçamentos'

  // Per-category exceeded & free totals (never offset one exceeded category with another's unused limit)
  const totalExceeded = rows.reduce((s, b) => s + Math.max(0, b.spent - b.limit), 0)
  const totalFree = rows.reduce((s, b) => s + Math.max(0, b.limit - b.spent), 0)

  const overallPct = primaryLimit > 0 ? (primarySpent / primaryLimit) * 100 : 0
  const overallStatus = overallPct > 100 ? 'over' : overallPct >= 90 ? 'red' : overallPct >= 70 ? 'yellow' : 'green'

  const monthIncome = data.dashboardData?.income || 0
  const monthlyEquivalentTotal = monthlyLimit + weeklyMonthlyEquivalent
  const incomeCommitmentPct = monthIncome > 0 ? (monthlyEquivalentTotal / monthIncome) * 100 : 0

  return {
    primaryLimit,
    primarySpent,
    primaryLimitLabel,
    primarySpentLabel,
    monthlyLimit,
    monthlySpent,
    weeklyLimit,
    weeklySpent,
    weeklyMonthlyEquivalent,
    isWeeklyView,
    hasBothPeriods,
    totalExceeded,
    totalFree,
    overallPct,
    overallStatus,
    monthlyCount: monthlyRows.length,
    weeklyCount: weeklyRows.length,
    overCount: rows.filter(b => b.pct > 100).length,
    warningCount: rows.filter(b => b.pct >= 70 && b.pct <= 100).length,
    monthIncome,
    incomeCommitmentPct,
  }
})

const unbudgetedCategories = computed(() => {
  const budgetedSet = new Set(data.budgets.map(b => b.category.toLowerCase()))
  const map = new Map()
  for (const t of monthlyExpensesList.value) {
    if (t.type !== 'despesa') continue
    const key = t.category.toLowerCase()
    if (budgetedSet.has(key)) continue
    const curr = map.get(key) || { category: t.category, spent: 0, count: 0 }
    curr.spent += Number(t.amount) || 0
    curr.count += 1
    map.set(key, curr)
  }
  return [...map.values()].sort((a, b) => b.spent - a.spent)
})

const unbudgetedTotal = computed(() =>
  unbudgetedCategories.value.reduce((s, c) => s + c.spent, 0)
)

function statusTextClass(status) {
  if (status === 'over' || status === 'red') return 'tone-red'
  if (status === 'yellow') return 'tone-yellow'
  return 'tone-green'
}

function formatShortDate(dateStr) {
  if (!dateStr || dateStr.length < 10) return dateStr || ''
  const [, m, d] = dateStr.split('-')
  return `${d}/${m}`
}

function toggleExpand(id) {
  expandedBudgetId.value = expandedBudgetId.value === id ? null : id
}

function handleSubmit() {
  data.saveBudget({
    category: form.value.category,
    limit: form.value.limit,
    period: form.value.period || 'monthly',
  }).then(ok => {
    if (ok) {
      form.value = { category: '', limit: null, period: 'monthly' }
    }
  })
}

function editBudget(b) {
  data.editingBudgetId = b.id
  form.value = { category: b.category, limit: b.limit, period: b.period || 'monthly' }
  formPanelRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function cancelEdit() {
  data.editingBudgetId = null
  form.value = { category: '', limit: null, period: 'monthly' }
}

function quickCreateBudget(item) {
  data.editingBudgetId = null
  // Suggest a clean rounded limit slightly above current spent
  const suggested = Math.max(50, Math.ceil(item.spent / 50) * 50)
  form.value = {
    category: item.category,
    limit: suggested,
    period: 'monthly',
  }
  formPanelRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

async function confirmDeleteBudget(b) {
  const ok = await confirm({
    title: 'Excluir orçamento',
    message: `Deseja excluir o orçamento de "${b.category}"?`,
    confirmLabel: 'Excluir',
    tone: 'danger',
  })
  if (!ok) return
  data.deleteBudget(b.id)
}
</script>

<style scoped>
.budgets-page {
  display: flex;
  flex-direction: column;
  gap: 1.15rem;
}

.budget-kpi-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 0.9rem;
}

.budget-kpi-card {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  padding: 1rem 1.15rem;
}

.kpi-label {
  font-size: 0.78rem;
  color: var(--text-secondary);
  font-weight: 600;
}

.kpi-value {
  font-size: 1.35rem;
  font-weight: 800;
  color: var(--text);
}

.kpi-sub {
  font-size: 0.78rem;
  color: var(--text-secondary);
}

.tone-green { color: #10b981; }
.tone-yellow { color: #f59e0b; }
.tone-red { color: #ef4444; }

.budget-panel-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.85rem;
}

.panel-sub {
  margin: 0.2rem 0 0;
  font-size: 0.84rem;
  color: var(--text-secondary);
}

.budget-controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.6rem;
}

.pill-group {
  display: inline-flex;
  background: var(--surface-alt);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 2px;
}

.pill-btn {
  border: 0;
  background: transparent;
  color: var(--text-secondary);
  font-size: 0.78rem;
  font-weight: 600;
  padding: 0.35rem 0.65rem;
  border-radius: 8px;
  cursor: pointer;
}

.pill-btn.active {
  background: var(--primary, #5e7fff);
  color: #fff;
}

.sort-select {
  font-size: 0.82rem;
  padding: 0.38rem 2.1rem 0.38rem 0.65rem;
  border-radius: 8px;
}

.budget-form-enhanced {
  display: grid;
  grid-template-columns: minmax(180px, 1.5fr) minmax(130px, 1fr) minmax(175px, 1.15fr) auto;
  gap: 0.75rem;
  align-items: end;
}

.budget-form-enhanced label {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  font-size: 0.82rem;
  font-weight: 600;
}

.budget-form-actions {
  display: flex;
  gap: 0.45rem;
}

@media (max-width: 780px) {
  .budget-form-enhanced {
    grid-template-columns: 1fr;
  }
}

.budget-card {
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
  border-left: 4px solid #10b981;
  transition: border-color 0.2s ease, transform 0.15s ease;
}

.budget-card.status-yellow { border-left-color: #f59e0b; }
.budget-card.status-red,
.budget-card.status-over { border-left-color: #ef4444; }

.budget-card-top {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: flex-start;
  gap: 0.65rem;
  cursor: pointer;
}

.budget-title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.45rem;
}

.budget-title-row h4 {
  margin: 0;
}

.cycle-badge {
  font-size: 0.7rem;
  font-weight: 700;
  padding: 0.14rem 0.5rem;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface-alt);
  color: var(--text-secondary);
}

.cycle-badge.weekly {
  border-color: rgba(94, 127, 255, 0.45);
  color: #8ea8ff;
}

.risk-badge {
  font-size: 0.7rem;
  font-weight: 700;
  padding: 0.14rem 0.5rem;
  border-radius: 999px;
}

.risk-green {
  background: rgba(16, 185, 129, 0.14);
  color: #10b981;
}

.risk-yellow {
  background: rgba(245, 158, 11, 0.16);
  color: #f59e0b;
}

.risk-red,
.risk-over {
  background: rgba(239, 68, 68, 0.16);
  color: #ef4444;
}

.budget-amounts {
  margin: 0.25rem 0 0;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.45rem;
  font-size: 0.88rem;
}

.pct-pill {
  font-size: 0.75rem;
  font-weight: 700;
  padding: 0.1rem 0.45rem;
  border-radius: 6px;
}

.budget-right-meta {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 0.2rem;
}

.remaining-line {
  font-size: 0.88rem;
  font-weight: 700;
}

.txn-count-link {
  font-size: 0.76rem;
  color: var(--text-secondary);
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
}

.budget-progress {
  cursor: pointer;
}

.budget-progress.bar-green span { background: linear-gradient(90deg, #059669, #10b981); }
.budget-progress.bar-yellow span { background: linear-gradient(90deg, #d97706, #f59e0b); }
.budget-progress.bar-red span,
.budget-progress.bar-over span { background: linear-gradient(90deg, #dc2626, #ef4444); }

.budget-pace-row {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}

.pace-chip {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  font-size: 0.76rem;
  color: var(--text-secondary);
  background: var(--surface-alt);
  border: 1px solid var(--border);
  padding: 0.25rem 0.6rem;
  border-radius: 8px;
}

.pace-chip.pace-alert {
  border-color: rgba(239, 68, 68, 0.45);
  color: #f87171;
  background: rgba(239, 68, 68, 0.08);
}

.pace-chip.subtle {
  opacity: 0.85;
}

.budget-card-actions {
  margin-top: 0.1rem;
}

.drilldown-box {
  margin-top: 0.35rem;
  padding-top: 0.65rem;
  border-top: 1px solid var(--border);
}

.drilldown-empty {
  font-size: 0.82rem;
  color: var(--text-secondary);
}

.drilldown-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
}

.drilldown-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.45rem 0.6rem;
  border-radius: 8px;
  background: var(--surface-alt);
  font-size: 0.82rem;
}

.drilldown-main {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
  min-width: 0;
}

.drilldown-date {
  font-family: 'JetBrains Mono', monospace;
  font-size: 0.75rem;
  color: var(--text-secondary);
}

.drilldown-desc {
  font-weight: 600;
  color: var(--text);
}

.drilldown-method {
  font-size: 0.72rem;
  color: var(--text-secondary);
  text-transform: uppercase;
  padding: 0.08rem 0.4rem;
  border-radius: 5px;
  border: 1px solid var(--border);
}

.drilldown-amount {
  white-space: nowrap;
  color: var(--text);
}

.unbudgeted-total {
  font-size: 0.88rem;
  font-weight: 700;
  color: #f59e0b;
}

.unbudgeted-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
  gap: 0.75rem;
  margin-top: 0.85rem;
}

.unbudgeted-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.75rem 0.9rem;
  border-radius: 10px;
  border: 1px solid var(--border);
  background: var(--surface-alt);
}

.unbudgeted-card p {
  margin: 0.2rem 0 0;
  font-size: 0.8rem;
  color: var(--text-secondary);
}
</style>
