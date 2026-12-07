<template>
  <div class="v2-budgets-page">
    <!-- KPI Summary Strip -->
    <section class="v2-kpi-grid">
      <article class="v2-kpi-card">
        <span class="v2-kpi-label">{{ summary.primaryLimitLabel }}</span>
        <strong class="v2-kpi-val">{{ formatCurrency(summary.primaryLimit) }}</strong>
        <span class="v2-kpi-sub">
          <template v-if="summary.hasBothPeriods">
            {{ summary.monthlyCount }} mensal(is) • +{{ formatCurrency(summary.weeklyLimit) }}/sem
          </template>
          <template v-else-if="summary.isWeeklyView">
            {{ summary.weeklyCount }} semanal(is) • ~{{ formatCurrency(summary.weeklyMonthlyEquivalent) }}/mês
          </template>
          <template v-else>
            {{ summary.monthlyCount }} mensal(is)
          </template>
        </span>
      </article>

      <article class="v2-kpi-card">
        <span class="v2-kpi-label">{{ summary.primarySpentLabel }}</span>
        <strong class="v2-kpi-val" :class="statusToneClass(summary.overallStatus)">
          {{ formatCurrency(summary.primarySpent) }}
        </strong>
        <span class="v2-kpi-sub">
          {{ summary.overallPct.toFixed(1) }}% usado
          <template v-if="summary.hasBothPeriods">
            • Semanal: {{ formatCurrency(summary.weeklySpent) }}/{{ formatCurrency(summary.weeklyLimit) }}
          </template>
        </span>
      </article>

      <article class="v2-kpi-card">
        <span class="v2-kpi-label">{{ summary.totalExceeded > 0 ? 'Excedido nos Orçamentos' : 'Livre nos Orçamentos' }}</span>
        <strong class="v2-kpi-val" :class="summary.totalExceeded > 0 ? 'v2-tone-red' : 'v2-tone-green'">
          {{ formatCurrency(summary.totalExceeded > 0 ? summary.totalExceeded : summary.totalFree) }}
        </strong>
        <span class="v2-kpi-sub">
          <template v-if="summary.overCount > 0">
            {{ summary.overCount }} estourada(s)<template v-if="summary.totalFree > 0"> • Livre: {{ formatCurrency(summary.totalFree) }}</template>
          </template>
          <template v-else-if="summary.warningCount > 0">
            {{ summary.warningCount }} categoria(s) em atenção
          </template>
          <template v-else>
            Todos os limites sob controle
          </template>
        </span>
      </article>

      <article class="v2-kpi-card">
        <span class="v2-kpi-label">Comprometimento da Renda</span>
        <strong class="v2-kpi-val v2-tone-primary">
          <template v-if="summary.monthIncome > 0">{{ summary.incomeCommitmentPct.toFixed(1) }}%</template>
          <template v-else>—</template>
        </strong>
        <span class="v2-kpi-sub">
          <template v-if="summary.monthIncome > 0">Base: {{ formatCurrency(summary.monthIncome) }}</template>
          <template v-else>Sem receitas em {{ monthLabel }}</template>
        </span>
      </article>
    </section>

    <!-- Controls Bar -->
    <div class="v2-budget-bar">
      <div class="v2-tabs" role="group" aria-label="Filtrar ciclo">
        <button type="button" class="v2-tab" :class="{ 'is-active': periodFilter === 'all' }" @click="periodFilter = 'all'">
          Todos ({{ data.budgets.length }})
        </button>
        <button type="button" class="v2-tab" :class="{ 'is-active': periodFilter === 'monthly' }" @click="periodFilter = 'monthly'">
          Mensais ({{ monthlyTotalCount }})
        </button>
        <button type="button" class="v2-tab" :class="{ 'is-active': periodFilter === 'weekly' }" @click="periodFilter = 'weekly'">
          Semanais ({{ weeklyTotalCount }})
        </button>
      </div>

      <div class="v2-budget-controls">
        <select v-model="sortBy" aria-label="Ordenar orçamentos">
          <option value="risk">Ordenar: Mais críticos primeiro</option>
          <option value="alpha">Ordenar: Alfabética</option>
          <option value="limit">Ordenar: Maior limite</option>
        </select>
        <button class="v2-btn primary" type="button" @click="openNewDrawer">
          <AppIcon name="plus" :size="15" />
          <span>Novo Limite</span>
        </button>
      </div>
    </div>

    <!-- Budget List -->
    <section v-if="filteredBudgetRows.length" class="v2-budget-list">
      <article v-for="b in filteredBudgetRows" :key="b.id" class="v2-card v2-bcard">
        <div class="v2-bcard-top" @click="toggleExpand(b.id)">
          <div class="v2-bcard-left">
            <strong class="v2-bcard-title">{{ b.category }}</strong>
            <span class="v2-badge">{{ b.period === 'weekly' ? 'Semanal (Seg–Dom)' : 'Mensal' }}</span>
            <span class="v2-badge" :class="badgeTone(b.status)">{{ b.statusLabel }} {{ b.pct.toFixed(0) }}%</span>
          </div>

          <div class="v2-bcard-right v2-mono">
            <strong>{{ formatCurrency(b.spent) }}</strong>
            <span>de {{ formatCurrency(b.limit) }}</span>
          </div>
        </div>

        <div class="v2-progress" :class="progressTone(b.status)" style="cursor:pointer" @click="toggleExpand(b.id)">
          <span :style="{ width: Math.min(b.pct, 100) + '%' }"></span>
        </div>

        <div class="v2-bcard-foot">
          <div class="v2-bcard-meta">
            <span v-if="b.paceInfo">{{ b.paceInfo }}</span>
            <span v-if="b.projectionInfo" :class="{ 'v2-tone-red': b.projectedOver }">• {{ b.projectionInfo }}</span>
          </div>
          <div class="v2-bcard-actions">
            <button type="button" class="v2-link-btn" @click="toggleExpand(b.id)">
              {{ expandedBudgetId === b.id ? 'Ocultar' : `Ver lançamentos (${b.transactions.length})` }}
            </button>
            <button type="button" class="v2-link-btn" @click="editBudget(b)">Editar</button>
            <button type="button" class="v2-link-btn danger" @click="confirmDeleteBudget(b)">Excluir</button>
          </div>
        </div>

        <!-- Expanded Drill-down Transactions -->
        <div v-if="expandedBudgetId === b.id" class="v2-drilldown">
          <p v-if="!b.transactions.length" class="v2-drill-empty">Nenhum lançamento em {{ b.category }} neste período.</p>
          <div v-else class="v2-drill-list">
            <div v-for="t in b.transactions" :key="t.id" class="v2-drill-row">
              <div style="display:flex;align-items:center;gap:0.6rem;min-width:0">
                <span class="v2-mono" style="font-size:0.75rem;color:var(--v2-text-3)">{{ formatShortDate(t.date) }}</span>
                <span style="font-weight:600;color:var(--v2-text);white-space:nowrap;overflow:hidden;text-overflow:ellipsis">{{ t.description }}</span>
                <span class="v2-badge">{{ getMethodLabel(t.method) }}</span>
              </div>
              <strong class="v2-mono" style="font-size:0.84rem">{{ formatCurrency(t.amount) }}</strong>
            </div>
          </div>
        </div>
      </article>
    </section>

    <section v-else class="v2-card v2-empty-budgets">
      <AppIcon name="pie" :size="28" style="color:var(--v2-text-3)" />
      <h3>{{ data.budgets.length ? 'Nenhum orçamento neste filtro' : 'Crie seu primeiro orçamento' }}</h3>
      <p>Defina limites mensais (Mercado, Moradia) ou semanais (Delivery, Lazer) para calcular seu ritmo diário seguro.</p>
      <button class="v2-btn primary sm" type="button" @click="openNewDrawer">
        <AppIcon name="plus" :size="14" />
        <span>Novo Limite</span>
      </button>
    </section>

    <!-- Unbudgeted Categories Banner -->
    <section v-if="unbudgetedCategories.length" class="v2-unbudgeted-banner">
      <div class="v2-unb-head">
        <div style="display:flex;align-items:center;gap:0.55rem">
          <AppIcon name="alert" :size="18" class="v2-tone-amber" />
          <div>
            <strong>Gastos sem limite definido em {{ monthLabel }}</strong>
            <span class="v2-unb-sub"> — Total: {{ formatCurrency(unbudgetedTotal) }}</span>
          </div>
        </div>
      </div>
      <div class="v2-unb-chips">
        <div v-for="item in unbudgetedCategories" :key="item.category" class="v2-unb-item">
          <div>
            <strong>{{ item.category }}</strong>
            <span>{{ formatCurrency(item.spent) }} ({{ item.count }}x)</span>
          </div>
          <button type="button" class="v2-btn sm" @click="quickCreateBudget(item)">
            <AppIcon name="plus" :size="13" />
            <span>Criar limite</span>
          </button>
        </div>
      </div>
    </section>

    <!-- Slide-Over Drawer: Novo / Editar Limite -->
    <Teleport to="body">
      <div v-if="drawerOpen" class="v2-drawer-backdrop" @click.self="closeDrawer">
      <section class="v2-drawer" role="dialog" aria-modal="true">
        <header class="v2-drawer-head">
          <h3>{{ editingId ? 'Editar Limite' : 'Novo Limite de Orçamento' }}</h3>
          <button class="v2-icon-btn" type="button" aria-label="Fechar" @click="closeDrawer">
            <AppIcon name="x" :size="16" />
          </button>
        </header>

        <form id="budget-drawer-form" class="v2-drawer-body" @submit.prevent="handleSubmit">
          <label class="v2-field">
            <span>Categoria</span>
            <select v-model="form.category" required>
              <option value="" disabled>Selecione uma categoria...</option>
              <option v-for="cat in categoryChoices" :key="cat" :value="cat">{{ cat }}</option>
            </select>
          </label>

          <label class="v2-field">
            <span>Limite máximo (R$)</span>
            <input v-model.number="form.limit" type="number" min="0.01" step="0.01" placeholder="Ex: 800,00" required />
          </label>

          <label class="v2-field">
            <span>Ciclo do orçamento</span>
            <select v-model="form.period">
              <option value="monthly">Mensal (mês inteiro)</option>
              <option value="weekly">Semanal (Segunda a Domingo)</option>
            </select>
          </label>
        </form>

        <footer class="v2-drawer-foot">
          <button class="v2-btn" type="button" @click="closeDrawer">Cancelar</button>
          <button class="v2-btn primary" type="submit" form="budget-drawer-form">
            <AppIcon name="check" :size="15" />
            <span>{{ editingId ? 'Atualizar Limite' : 'Salvar Limite' }}</span>
          </button>
        </footer>
      </section>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, inject } from 'vue'
import { useDataStore } from '../stores/data.js'
import { useAppStore } from '../stores/app.js'
import AppIcon from '../components/AppIcon.vue'
import { formatCurrency, formatMonthLabel, getTodayDate, getMethodLabel } from '../helpers.js'

const data = useDataStore()
const app = useAppStore()
const confirm = inject('confirm')

const drawerOpen = ref(false)
const form = ref({ category: '', limit: null, period: 'monthly' })
const periodFilter = ref('all')
const sortBy = ref('risk')
const expandedBudgetId = ref(null)

const editingId = computed(() => data.editingBudgetId)
const monthLabel = computed(() => formatMonthLabel(app.currentMonth))

const categoryChoices = computed(() => {
  const s = new Set(data.allCategoryNames)
  if (form.value.category) s.add(form.value.category)
  return [...s].sort((a, b) => a.localeCompare(b, 'pt-BR'))
})

const monthlyTotalCount = computed(() => data.budgets.filter(b => (b.period || 'monthly') === 'monthly').length)
const weeklyTotalCount = computed(() => data.budgets.filter(b => b.period === 'weekly').length)

function getCurrentWeekWindow() {
  const todayStr = getTodayDate()
  const [y, m, d] = todayStr.split('-').map(Number)
  const today = new Date(y, m - 1, d)
  const weekdayOffset = (today.getDay() + 6) % 7
  const monday = new Date(y, m - 1, d - weekdayOffset)
  const sunday = new Date(monday.getFullYear(), monday.getMonth(), monday.getDate() + 6)
  const fmt = dt => `${dt.getFullYear()}-${String(dt.getMonth() + 1).padStart(2, '0')}-${String(dt.getDate()).padStart(2, '0')}`
  const fmtBR = dt => `${String(dt.getDate()).padStart(2, '0')}/${String(dt.getMonth() + 1).padStart(2, '0')}`
  return {
    startStr: fmt(monday),
    endStr: fmt(sunday),
    label: `Semana ${fmtBR(monday)} a ${fmtBR(sunday)}`,
    daysElapsed: weekdayOffset + 1,
    daysRemaining: Math.max(1, 7 - weekdayOffset),
  }
}

function getMonthTimeInfo(ym) {
  const [year, month] = ym.split('-').map(Number)
  const totalDays = new Date(year, month, 0).getDate()
  const todayStr = getTodayDate()
  const currentYm = todayStr.slice(0, 7)
  if (ym === currentYm) {
    const dayOfMonth = Math.max(1, Number(todayStr.slice(8, 10)))
    return { isCurrentMonth: true, isPastMonth: false, totalDays, dayOfMonth, daysRemaining: Math.max(1, totalDays - dayOfMonth + 1) }
  }
  return { isCurrentMonth: false, isPastMonth: ym < currentYm, totalDays, dayOfMonth: ym < currentYm ? totalDays : 0, daysRemaining: ym < currentYm ? 0 : totalDays }
}

const monthlyExpensesList = computed(() => data.monthlyTransactions(app.currentMonth).filter(t => t.type === 'despesa' || t.type === 'investimento'))

const budgetRows = computed(() => {
  const monthInfo = getMonthTimeInfo(app.currentMonth)
  const weekInfo = getCurrentWeekWindow()
  const monthlyByCat = {}
  for (const t of monthlyExpensesList.value) {
    const key = t.category.toLowerCase()
    if (!monthlyByCat[key]) monthlyByCat[key] = []
    monthlyByCat[key].push(t)
  }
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
      .slice().sort((a, c) => String(c.date).localeCompare(String(a.date)))
    const spent = txns.reduce((sum, t) => sum + (Number(t.amount) || 0), 0)
    const limit = Number(b.limit) || 0
    const remaining = limit - spent
    const pct = limit > 0 ? (spent / limit) * 100 : 0
    let status = 'green'; let statusLabel = 'Seguro'
    if (pct > 100) { status = 'over'; statusLabel = 'Estourado' }
    else if (pct >= 90) { status = 'red'; statusLabel = 'Crítico' }
    else if (pct >= 70) { status = 'yellow'; statusLabel = 'Atenção' }

    let paceInfo = ''; let projectionInfo = ''; let projectedOver = false
    if (period === 'weekly') {
      paceInfo = remaining > 0
        ? `Pode gastar ${formatCurrency(remaining / weekInfo.daysRemaining)}/dia nos próximos ${weekInfo.daysRemaining} dia(s)`
        : `Excedido em ${formatCurrency(Math.abs(remaining))}`
      if (spent > 0 && weekInfo.daysElapsed > 0) {
        const projected = (spent / weekInfo.daysElapsed) * 7
        projectedOver = projected > limit
        projectionInfo = `Projeção semanal: ${formatCurrency(projected)}`
      }
    } else if (monthInfo.isCurrentMonth) {
      paceInfo = remaining > 0
        ? `Pode gastar ${formatCurrency(remaining / monthInfo.daysRemaining)}/dia (${monthInfo.daysRemaining}d restantes)`
        : `Excedido em ${formatCurrency(Math.abs(remaining))}`
      if (spent > 0 && monthInfo.dayOfMonth > 0) {
        const projected = (spent / monthInfo.dayOfMonth) * monthInfo.totalDays
        projectedOver = projected > limit
        projectionInfo = `Projeção: ${formatCurrency(projected)}`
      }
    } else if (monthInfo.isPastMonth) {
      paceInfo = pct > 100 ? 'Mês encerrado acima do limite' : 'Mês encerrado dentro do limite'
    }

    return { ...b, period, spent, remaining, pct, status, statusLabel, paceInfo, projectionInfo, projectedOver, transactions: txns }
  })
})

const filteredBudgetRows = computed(() => {
  let rows = budgetRows.value
  if (periodFilter.value !== 'all') rows = rows.filter(b => b.period === periodFilter.value)
  const copy = rows.slice()
  if (sortBy.value === 'risk') copy.sort((a, b) => b.pct - a.pct || a.category.localeCompare(b.category, 'pt-BR'))
  else if (sortBy.value === 'limit') copy.sort((a, b) => b.limit - a.limit || a.category.localeCompare(b.category, 'pt-BR'))
  else copy.sort((a, b) => a.category.localeCompare(b.category, 'pt-BR'))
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
  const weeklyMonthlyEquivalent = weeklyLimit * (monthInfo.totalDays / 7)
  const isWeeklyView = periodFilter.value === 'weekly' || (periodFilter.value === 'all' && monthlyRows.length === 0 && weeklyRows.length > 0)
  const hasBothPeriods = periodFilter.value === 'all' && monthlyRows.length > 0 && weeklyRows.length > 0
  const primaryLimit = isWeeklyView ? weeklyLimit : monthlyLimit
  const primarySpent = isWeeklyView ? weeklySpent : monthlySpent
  const primaryLimitLabel = isWeeklyView ? 'Orçado (Semanal)' : `Orçado Mensal (${monthLabel.value})`
  const primarySpentLabel = isWeeklyView ? 'Gasto (Semanal)' : 'Gasto nos Limites'
  const totalExceeded = rows.reduce((s, b) => s + Math.max(0, b.spent - b.limit), 0)
  const totalFree = rows.reduce((s, b) => s + Math.max(0, b.limit - b.spent), 0)
  const overallPct = primaryLimit > 0 ? (primarySpent / primaryLimit) * 100 : 0
  const overallStatus = overallPct > 100 ? 'over' : overallPct >= 90 ? 'red' : overallPct >= 70 ? 'yellow' : 'green'
  const monthIncome = data.dashboardData?.income || 0
  const incomeCommitmentPct = monthIncome > 0 ? ((monthlyLimit + weeklyMonthlyEquivalent) / monthIncome) * 100 : 0

  return {
    primaryLimit, primarySpent, primaryLimitLabel, primarySpentLabel,
    weeklyLimit, weeklySpent, weeklyMonthlyEquivalent, isWeeklyView, hasBothPeriods,
    totalExceeded, totalFree, overallPct, overallStatus,
    monthlyCount: monthlyRows.length, weeklyCount: weeklyRows.length,
    overCount: rows.filter(b => b.pct > 100).length,
    warningCount: rows.filter(b => b.pct >= 70 && b.pct <= 100).length,
    monthIncome, incomeCommitmentPct,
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
const unbudgetedTotal = computed(() => unbudgetedCategories.value.reduce((s, c) => s + c.spent, 0))

function statusToneClass(status) {
  if (status === 'over' || status === 'red') return 'v2-tone-red'
  if (status === 'yellow') return 'v2-tone-amber'
  return 'v2-tone-green'
}
function badgeTone(status) {
  if (status === 'over' || status === 'red') return 'red'
  if (status === 'yellow') return 'amber'
  return 'green'
}
function progressTone(status) {
  if (status === 'over' || status === 'red') return 'red'
  if (status === 'yellow') return 'amber'
  return 'green'
}
function formatShortDate(dateStr) {
  if (!dateStr || dateStr.length < 10) return dateStr || ''
  const [, m, d] = dateStr.split('-')
  return `${d}/${m}`
}
function toggleExpand(id) { expandedBudgetId.value = expandedBudgetId.value === id ? null : id }

function openNewDrawer() {
  data.editingBudgetId = null
  form.value = { category: '', limit: null, period: 'monthly' }
  drawerOpen.value = true
}
function closeDrawer() {
  drawerOpen.value = false
  data.editingBudgetId = null
}
function handleSubmit() {
  data.saveBudget({ category: form.value.category, limit: form.value.limit, period: form.value.period || 'monthly' }).then(ok => {
    if (ok) closeDrawer()
  })
}
function editBudget(b) {
  data.editingBudgetId = b.id
  form.value = { category: b.category, limit: b.limit, period: b.period || 'monthly' }
  drawerOpen.value = true
}
function quickCreateBudget(item) {
  data.editingBudgetId = null
  const suggested = Math.max(50, Math.ceil(item.spent / 50) * 50)
  form.value = { category: item.category, limit: suggested, period: 'monthly' }
  drawerOpen.value = true
}
async function confirmDeleteBudget(b) {
  const ok = await confirm({ title: 'Excluir orçamento', message: `Deseja excluir o orçamento de "${b.category}"?`, confirmLabel: 'Excluir', tone: 'danger' })
  if (!ok) return
  data.deleteBudget(b.id)
}
</script>

<style scoped>
.v2-budgets-page { display: flex; flex-direction: column; gap: 1.15rem; }
.v2-budget-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  flex-wrap: wrap;
}
.v2-budget-list { display: flex; flex-direction: column; gap: 0.85rem; }
.v2-bcard { display: flex; flex-direction: column; gap: 0.7rem; }
.v2-budget-controls {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-wrap: nowrap;
}
.v2-budget-controls select {
  width: auto !important;
  min-width: 225px;
  height: 36px !important;
  padding: 0.35rem 2.15rem 0.35rem 0.7rem !important;
}
@media (max-width: 640px) {
  .v2-budget-controls {
    width: 100%;
    flex-wrap: wrap;
  }
  .v2-budget-controls select {
    flex: 1;
    min-width: 180px;
  }
}
.v2-bcard-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  flex-wrap: wrap;
  cursor: pointer;
}
.v2-bcard-left { display: flex; align-items: center; gap: 0.5rem; flex-wrap: wrap; }
.v2-bcard-title { font-size: 0.98rem; font-weight: 800; color: var(--v2-text); }
.v2-bcard-right { display: flex; align-items: baseline; gap: 0.35rem; font-size: 0.88rem; }
.v2-bcard-right strong { font-size: 0.96rem; color: var(--v2-text); }
.v2-bcard-right span { color: var(--v2-text-3); font-size: 0.82rem; }
.v2-bcard-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  flex-wrap: wrap;
  font-size: 0.8rem;
  color: var(--v2-text-3);
}
.v2-bcard-meta { display: flex; gap: 0.5rem; flex-wrap: wrap; }
.v2-bcard-actions { display: flex; gap: 0.75rem; }
.v2-link-btn {
  border: 0;
  background: transparent;
  padding: 0;
  color: var(--v2-primary);
  font-family: inherit;
  font-size: 0.8rem;
  font-weight: 700;
  cursor: pointer;
}
.v2-link-btn:hover { text-decoration: underline; }
.v2-link-btn.danger { color: var(--v2-red); }

.v2-drilldown {
  margin-top: 0.25rem;
  padding-top: 0.75rem;
  border-top: 1px solid var(--v2-border);
}
.v2-drill-empty { margin: 0; font-size: 0.82rem; color: var(--v2-text-3); }
.v2-drill-list { display: flex; flex-direction: column; gap: 0.4rem; }
.v2-drill-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.45rem 0.65rem;
  border-radius: 8px;
  background: var(--v2-surface-2);
  font-size: 0.82rem;
}

.v2-unbudgeted-banner {
  background: var(--v2-amber-soft);
  border: 1px solid rgba(217, 119, 6, 0.35);
  border-radius: 14px;
  padding: 1rem 1.15rem;
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
}
.v2-unb-head { font-size: 0.88rem; color: var(--v2-text); }
.v2-unb-sub { color: var(--v2-text-2); font-weight: 600; }
.v2-unb-chips {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(230px, 1fr));
  gap: 0.6rem;
}
.v2-unb-item {
  background: var(--v2-surface);
  border: 1px solid var(--v2-border);
  border-radius: 10px;
  padding: 0.65rem 0.8rem;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.6rem;
}
.v2-unb-item strong { display: block; font-size: 0.84rem; color: var(--v2-text); }
.v2-unb-item span { font-size: 0.76rem; color: var(--v2-text-3); }

.v2-empty-budgets {
  text-align: center;
  padding: 2.25rem 1rem;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.5rem;
}
.v2-empty-budgets h3 { margin: 0; font-size: 1rem; color: var(--v2-text); }
.v2-empty-budgets p { margin: 0 0 0.5rem; font-size: 0.84rem; color: var(--v2-text-3); max-width: 420px; }

.v2-field { display: flex; flex-direction: column; gap: 0.3rem; }
.v2-field > span { font-size: 0.78rem; font-weight: 700; color: var(--v2-text-2); }
</style>
