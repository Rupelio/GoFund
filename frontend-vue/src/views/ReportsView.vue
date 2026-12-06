<template>
  <div class="v2-rep-page">
    <!-- Top Tabs + Export PDF -->
    <div class="v2-rep-bar">
      <div class="v2-tabs" role="tablist">
        <button type="button" class="v2-tab" :class="{ 'is-active': activeTab === 'summary' }" @click="activeTab = 'summary'">
          <AppIcon name="chart" :size="15" />
          <span>Resumo do Mês</span>
        </button>
        <button type="button" class="v2-tab" :class="{ 'is-active': activeTab === 'compare' }" @click="activeTab = 'compare'">
          <AppIcon name="arrows" :size="15" />
          <span>Comparar Meses</span>
        </button>
        <button type="button" class="v2-tab" :class="{ 'is-active': activeTab === 'audit' }" @click="activeTab = 'audit'">
          <AppIcon name="check" :size="15" />
          <span>Conciliação Bancária</span>
        </button>
      </div>

      <button class="v2-btn primary" type="button" @click="exportPdf">
        <AppIcon name="download" :size="15" />
        <span>Exportar PDF</span>
      </button>
    </div>

    <!-- TAB 1: Resumo do Mês -->
    <template v-if="activeTab === 'summary'">
      <section class="v2-kpi-grid">
        <article class="v2-kpi-card">
          <span class="v2-kpi-label">Receitas</span>
          <strong class="v2-kpi-val v2-tone-green">{{ formatCurrency(cur.income) }}</strong>
          <span class="v2-kpi-sub" :class="changeTone(incChange.cls)">{{ arrow(incChange.cls) }} {{ Math.abs(incChange.pct).toFixed(1) }}% vs mês ant.</span>
        </article>
        <article class="v2-kpi-card">
          <span class="v2-kpi-label">Despesas</span>
          <strong class="v2-kpi-val v2-tone-red">{{ formatCurrency(cur.expense) }}</strong>
          <span class="v2-kpi-sub" :class="changeTone(expChangeInverted)">{{ arrow(expChange.cls) }} {{ Math.abs(expChange.pct).toFixed(1) }}% vs mês ant.</span>
        </article>
        <article class="v2-kpi-card">
          <span class="v2-kpi-label">Investimentos</span>
          <strong class="v2-kpi-val v2-tone-primary">{{ formatCurrency(cur.investment) }}</strong>
          <span class="v2-kpi-sub" :class="changeTone(invChange.cls)">{{ arrow(invChange.cls) }} {{ Math.abs(invChange.pct).toFixed(1) }}% vs mês ant.</span>
        </article>
        <article class="v2-kpi-card">
          <span class="v2-kpi-label">Saldo Líquido</span>
          <strong class="v2-kpi-val" :class="cur.balance >= 0 ? '' : 'v2-tone-red'">{{ formatCurrency(cur.balance) }}</strong>
          <span class="v2-kpi-sub" :class="changeTone(balChange.cls)">{{ arrow(balChange.cls) }} {{ Math.abs(balChange.pct).toFixed(1) }}% vs mês ant.</span>
        </article>
      </section>

      <div class="v2-rep-grid">
        <!-- Patrimônio Evolution -->
        <section class="v2-card">
          <div class="v2-card-head">
            <div>
              <h2 class="v2-card-title">Evolução Patrimonial (12 meses)</h2>
              <p class="v2-card-sub">
                Cálculo mês a mês sem vazamento retroativo
                <template v-if="rates"> • Benchmark CDI: {{ rates.cdiAnnual.toFixed(2) }}% a.a. vs IPCA {{ rates.ipca12mAnnual.toFixed(2) }}%</template>
              </p>
            </div>
          </div>
          <div class="v2-rep-chart"><canvas ref="patrimonioCanvas"></canvas></div>
        </section>

        <!-- Expenses by Category -->
        <section class="v2-card">
          <div class="v2-card-head">
            <div>
              <h2 class="v2-card-title">Despesas por Categoria</h2>
              <p class="v2-card-sub">Comparativo frente ao mês anterior</p>
            </div>
          </div>

          <div v-if="sortedCats.length" class="v2-cat-bars">
            <div v-for="[cat, amount] in sortedCats" :key="cat" class="v2-cat-bar-item">
              <div class="v2-cat-bar-row">
                <strong class="v2-cat-bar-name">{{ cat }}</strong>
                <span class="v2-mono v2-cat-bar-val">
                  {{ formatCurrency(amount) }}
                  <span class="v2-cat-delta" :class="catChange(cat).cls === 'up' ? 'v2-tone-red' : catChange(cat).cls === 'down' ? 'v2-tone-green' : ''">
                    ({{ arrow(catChange(cat).cls) }} {{ Math.abs(catChange(cat).pct).toFixed(0) }}%)
                  </span>
                </span>
              </div>
              <div class="v2-progress">
                <span :style="{ width: maxCatAmount > 0 ? Math.min(100, (amount / maxCatAmount) * 100) + '%' : '0%' }"></span>
              </div>
            </div>
          </div>
          <p v-else class="v2-empty-inline">Nenhuma despesa registrada neste mês.</p>
        </section>
      </div>
    </template>

    <!-- TAB 2: Comparar Meses -->
    <section v-if="activeTab === 'compare'" class="v2-card">
      <div class="v2-card-head">
        <div>
          <h2 class="v2-card-title">Comparativo entre Meses</h2>
          <p class="v2-card-sub">Compare {{ formatMonthLabel(app.currentMonth) }} lado a lado com outro período</p>
        </div>
        <input type="month" v-model="compareMonth" aria-label="Mês para comparar" />
      </div>

      <template v-if="compareMonth && /^\d{4}-\d{2}$/.test(compareMonth)">
        <div class="v2-cmp-cols">
          <div class="v2-cmp-col">
            <h3>{{ formatMonthLabel(app.currentMonth) }}</h3>
            <div class="v2-cmp-list">
              <div><span>Receitas</span><strong class="v2-mono v2-tone-green">{{ formatCurrency(cmpCur.income) }}</strong></div>
              <div><span>Despesas</span><strong class="v2-mono v2-tone-red">{{ formatCurrency(cmpCur.expense) }}</strong></div>
              <div><span>Investimentos</span><strong class="v2-mono v2-tone-primary">{{ formatCurrency(cmpCur.investment) }}</strong></div>
              <div><span>Cartão de Crédito</span><strong class="v2-mono v2-tone-amber">{{ formatCurrency(cmpCur.creditCard) }}</strong></div>
              <div><span>Saldo Líquido</span><strong class="v2-mono">{{ formatCurrency(cmpCur.balance) }}</strong></div>
            </div>
            <p class="v2-cmp-foot">{{ cmpCurAll.length }} transações ({{ cmpCurCash.length }} em caixa)</p>
          </div>

          <div class="v2-cmp-col">
            <h3>{{ formatMonthLabel(compareMonth) }}</h3>
            <div class="v2-cmp-list">
              <div><span>Receitas</span><strong class="v2-mono v2-tone-green">{{ formatCurrency(cmpOther.income) }}</strong></div>
              <div><span>Despesas</span><strong class="v2-mono v2-tone-red">{{ formatCurrency(cmpOther.expense) }}</strong></div>
              <div><span>Investimentos</span><strong class="v2-mono v2-tone-primary">{{ formatCurrency(cmpOther.investment) }}</strong></div>
              <div><span>Cartão de Crédito</span><strong class="v2-mono v2-tone-amber">{{ formatCurrency(cmpOther.creditCard) }}</strong></div>
              <div><span>Saldo Líquido</span><strong class="v2-mono">{{ formatCurrency(cmpOther.balance) }}</strong></div>
            </div>
            <p class="v2-cmp-foot">{{ cmpOtherAll.length }} transações ({{ cmpOtherCash.length }} em caixa)</p>
          </div>
        </div>

        <div class="v2-kpi-grid" style="margin-top:1rem">
          <div class="v2-kpi-card"><span class="v2-kpi-label">Δ Receitas</span><strong class="v2-kpi-val">{{ formatCurrency(cmpCur.income - cmpOther.income) }}</strong><span class="v2-kpi-sub">{{ diffBadge(cmpCur.income, cmpOther.income) }}</span></div>
          <div class="v2-kpi-card"><span class="v2-kpi-label">Δ Despesas</span><strong class="v2-kpi-val">{{ formatCurrency(cmpCur.expense - cmpOther.expense) }}</strong><span class="v2-kpi-sub">{{ diffBadge(cmpCur.expense, cmpOther.expense) }}</span></div>
          <div class="v2-kpi-card"><span class="v2-kpi-label">Δ Investimentos</span><strong class="v2-kpi-val">{{ formatCurrency(cmpCur.investment - cmpOther.investment) }}</strong><span class="v2-kpi-sub">{{ diffBadge(cmpCur.investment, cmpOther.investment) }}</span></div>
          <div class="v2-kpi-card"><span class="v2-kpi-label">Δ Cartão</span><strong class="v2-kpi-val">{{ formatCurrency(cmpCur.creditCard - cmpOther.creditCard) }}</strong><span class="v2-kpi-sub">{{ diffBadge(cmpCur.creditCard, cmpOther.creditCard) }}</span></div>
        </div>
      </template>
      <p v-else class="v2-empty-inline">Selecione um mês no seletor acima para comparar lado a lado.</p>
    </section>

    <!-- TAB 3: Conciliação Bancária -->
    <section v-if="activeTab === 'audit'" class="v2-card">
      <div class="v2-card-head">
        <div>
          <h2 class="v2-card-title">Fechamento e Conciliação Bancária</h2>
          <p class="v2-card-sub">Compare o saldo calculado pelo GoFund com o saldo real exibido no seu banco</p>
        </div>
      </div>

      <div class="v2-kpi-grid">
        <div class="v2-kpi-card">
          <span class="v2-kpi-label">Saldo Calculado (Sistema)</span>
          <strong class="v2-kpi-val">{{ formatCurrency(cur.balance) }}</strong>
          <span class="v2-kpi-sub">Transações em caixa (sem crédito e sem transferência interna)</span>
        </div>
        <div class="v2-kpi-card">
          <span class="v2-kpi-label">Saldo do Extrato (Banco)</span>
          <input v-model="statementBalanceInput" type="number" step="0.01" placeholder="Ex: 1520.75" style="margin-top:0.25rem" />
          <span class="v2-kpi-sub">Informe para calcular divergência</span>
        </div>
        <div class="v2-kpi-card">
          <span class="v2-kpi-label">Divergência de Fechamento</span>
          <strong class="v2-kpi-val" :class="statementDiffClass === 'up' ? 'v2-tone-green' : statementDiffClass === 'down' ? 'v2-tone-red' : ''">
            {{ statementDiff === null ? '—' : formatCurrency(statementDiff) }}
          </strong>
          <span class="v2-kpi-sub">{{ statementDiffMessage }}</span>
        </div>
      </div>

      <div style="margin-top:1.15rem">
        <h3 style="margin:0 0 0.6rem;font-size:0.88rem;color:var(--v2-text)">Auditoria Estrutural de Transferências</h3>
        <div v-if="divergenceItems.length" class="v2-audit-list">
          <div v-for="item in divergenceItems" :key="item.id" class="v2-audit-row">
            <span>{{ item.label }}</span>
            <span class="v2-badge red">{{ item.count }}</span>
          </div>
        </div>
        <div v-else class="v2-audit-ok">
          <AppIcon name="check" :size="16" />
          <span>Sem divergências estruturais detectadas em {{ formatMonthLabel(app.currentMonth) }}.</span>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, nextTick } from 'vue'
import { useDataStore } from '../stores/data.js'
import { useAppStore } from '../stores/app.js'
import AppIcon from '../components/AppIcon.vue'
import {
  formatCurrency, round2, getMonthShift, getMonthSequence,
  getMonthlyTransactions, sumByType, formatMonthLabel, getChartTheme,
  withAlpha, formatAxisValue, getClosingCash, getInvestmentStats,
  isCashAffectingTransaction, isInitialBalanceTransaction, isTransferLikeTransaction, normalizeTransferDirection, normalizeString,
} from '../helpers.js'

const data = useDataStore()
const app = useAppStore()
const activeTab = ref('summary')

const rates = computed(() => data.marketRates)

function isCashForKpi(t) {
  return isCashAffectingTransaction(t, { excludeInternalTransfers: app.neutralizeInternalTransfersInKpis === true })
}
function kpiCashOptions() { return { excludeInternalTransfers: app.neutralizeInternalTransfersInKpis === true } }

const patrimonioCanvas = ref(null)
let patrimonioChart = null
const compareMonth = ref(getMonthShift(app.currentMonth, -1))
const statementBalanceInput = ref('')

function statementBalanceKey(month) { return `gofund_statement_balance_${month}` }
function loadStatementBalance(month) { try { return localStorage.getItem(statementBalanceKey(month)) || '' } catch { return '' } }
function saveStatementBalance(month, value) {
  try {
    if (!normalizeString(value)) localStorage.removeItem(statementBalanceKey(month))
    else localStorage.setItem(statementBalanceKey(month), String(value))
  } catch {}
}

function changeInfo(curVal, prevVal) {
  if (prevVal === 0) return { pct: curVal > 0 ? 100 : 0, cls: curVal > 0 ? 'up' : 'neutral' }
  const pct = ((curVal - prevVal) / prevVal) * 100
  return { pct: round2(pct), cls: pct > 1 ? 'up' : pct < -1 ? 'down' : 'neutral' }
}
function arrow(cls) { return cls === 'up' ? '↑' : cls === 'down' ? '↓' : '→' }
function changeTone(cls) { return cls === 'up' ? 'v2-tone-green' : cls === 'down' ? 'v2-tone-red' : '' }

const curTxAll = computed(() => getMonthlyTransactions(data.transactions, app.currentMonth))
const prevTxAll = computed(() => getMonthlyTransactions(data.transactions, getMonthShift(app.currentMonth, -1)))
const curTx = computed(() => curTxAll.value.filter(isCashForKpi))
const prevTx = computed(() => prevTxAll.value.filter(isCashForKpi))

function sumIncome(list) { return sumByType(list.filter(t => !isInitialBalanceTransaction(t)), 'receita') }

const cur = computed(() => {
  const income = sumIncome(curTx.value)
  const expense = sumByType(curTx.value, 'despesa')
  const investment = sumByType(curTx.value, 'investimento')
  const totalOut = round2(expense + investment)
  const creditCard = curTxAll.value.filter(t => t.method === 'credito' && t.type === 'despesa').reduce((s, t) => s + t.amount, 0)
  return { income, expense, investment, totalOut, creditCard, balance: getClosingCash(data.transactions, app.currentMonth, kpiCashOptions()) }
})

const prev = computed(() => {
  const income = sumIncome(prevTx.value)
  const expense = sumByType(prevTx.value, 'despesa')
  const investment = sumByType(prevTx.value, 'investimento')
  const totalOut = round2(expense + investment)
  const prevMonth = getMonthShift(app.currentMonth, -1)
  const creditCard = prevTxAll.value.filter(t => t.method === 'credito' && t.type === 'despesa').reduce((s, t) => s + t.amount, 0)
  return { income, expense, investment, totalOut, creditCard, balance: getClosingCash(data.transactions, prevMonth, kpiCashOptions()) }
})

const incChange = computed(() => changeInfo(cur.value.income, prev.value.income))
const expChange = computed(() => changeInfo(cur.value.expense, prev.value.expense))
const invChange = computed(() => changeInfo(cur.value.investment, prev.value.investment))
const ccChange = computed(() => changeInfo(cur.value.creditCard, prev.value.creditCard))
const totOutChange = computed(() => changeInfo(cur.value.totalOut, prev.value.totalOut))
const balChange = computed(() => changeInfo(cur.value.balance, prev.value.balance))
const expChangeInverted = computed(() => expChange.value.cls === 'up' ? 'down' : expChange.value.cls === 'down' ? 'up' : 'neutral')

const statementBalance = computed(() => {
  const raw = normalizeString(statementBalanceInput.value).replace(',', '.')
  if (!raw) return null
  const value = Number(raw)
  return Number.isFinite(value) ? value : null
})
const statementDiff = computed(() => statementBalance.value === null ? null : round2(statementBalance.value - cur.value.balance))
const statementDiffClass = computed(() => {
  if (statementDiff.value === null) return 'neutral'
  if (Math.abs(statementDiff.value) < 0.01) return 'up'
  return statementDiff.value > 0 ? 'up' : 'down'
})
const statementDiffMessage = computed(() => {
  if (statementDiff.value === null) return 'Informe o saldo do extrato para auditar.'
  if (Math.abs(statementDiff.value) < 0.01) return 'Fechamento conciliado (diferença zero).'
  return 'Diferença entre o banco e o sistema.'
})

const transferMonthRows = computed(() => curTxAll.value.filter(isTransferLikeTransaction))
const divergenceItems = computed(() => {
  const rows = transferMonthRows.value
  const withoutDirection = rows.filter(t => normalizeTransferDirection(t.transferDirection || t.transfer_direction) === '').length
  const withoutLink = rows.filter(t => {
    const from = normalizeString(t.transferFromAccountId || t.transfer_from_account_id || '')
    const to = normalizeString(t.transferToAccountId || t.transfer_to_account_id || '')
    return !from && !to && !normalizeString(t.accountId || '')
  }).length
  const legacyType = rows.filter(t => normalizeString(t.type).toLowerCase() !== 'transferencia').length
  return [
    { id: 'missing-direction', label: 'Transferências sem direção (in/out)', count: withoutDirection },
    { id: 'missing-account-link', label: 'Transferências sem vínculo de conta (origem/destino)', count: withoutLink },
    { id: 'legacy-type', label: 'Transferências em tipo legado (receita/despesa)', count: legacyType },
  ].filter(item => item.count > 0)
})

const curCats = computed(() => {
  const cats = {}
  curTx.value.filter(t => t.type === 'despesa').forEach(t => { cats[t.category] = (cats[t.category] || 0) + t.amount })
  return cats
})
const prevCats = computed(() => {
  const cats = {}
  prevTx.value.filter(t => t.type === 'despesa').forEach(t => { cats[t.category] = (cats[t.category] || 0) + t.amount })
  return cats
})
const sortedCats = computed(() => {
  const allKeys = new Set([...Object.keys(curCats.value), ...Object.keys(prevCats.value)])
  return [...allKeys].sort((a, b) => (curCats.value[b] || 0) - (curCats.value[a] || 0)).map(c => [c, curCats.value[c] || 0])
})
const maxCatAmount = computed(() => sortedCats.value.length ? Math.max(...sortedCats.value.map(([, v]) => v)) : 0)
function catChange(cat) { return changeInfo(curCats.value[cat] || 0, prevCats.value[cat] || 0) }

function renderPatrimonioChart() {
  if (!patrimonioCanvas.value || typeof Chart === 'undefined') return
  if (patrimonioChart) patrimonioChart.destroy()
  const theme = getChartTheme()
  const months = getMonthSequence(app.currentMonth, -11, 0)
  const labels = months.map(formatMonthLabel)
  const chartData = months.map(m => {
    const txUpToMonth = data.transactions.filter(t => t.date && t.date.slice(0, 7) <= m)
    const invUpToMonth = getInvestmentStats(txUpToMonth).totalInvested
    return round2(getClosingCash(data.transactions, m, kpiCashOptions()) + invUpToMonth)
  })
  patrimonioChart = new Chart(patrimonioCanvas.value, {
    type: 'line',
    data: {
      labels,
      datasets: [{
        label: 'Patrimônio Líquido',
        data: chartData,
        borderColor: theme.positiveColor,
        backgroundColor: withAlpha(theme.positiveColor, 0.14),
        fill: true, tension: 0.35, pointRadius: 3, pointHoverRadius: 6, borderWidth: 2,
      }],
    },
    options: {
      responsive: true, maintainAspectRatio: false,
      plugins: { legend: { display: false }, tooltip: { callbacks: { label: ctx => `${ctx.dataset.label}: ${formatCurrency(ctx.parsed.y)}` } } },
      scales: {
        x: { ticks: { color: theme.labelColor, font: { size: 11 } }, grid: { display: false } },
        y: { ticks: { color: theme.labelColor, callback: v => formatAxisValue(v) }, grid: { color: theme.gridColor } },
      },
    },
  })
}

function buildSums(month) {
  const all = getMonthlyTransactions(data.transactions, month)
  const cash = all.filter(isCashForKpi)
  const income = sumIncome(cash)
  const expense = sumByType(cash, 'despesa')
  const investment = sumByType(cash, 'investimento')
  const totalOut = round2(expense + investment)
  const creditCard = all.filter(t => t.method === 'credito' && t.type === 'despesa').reduce((s, t) => s + t.amount, 0)
  const balance = getClosingCash(data.transactions, month, kpiCashOptions())
  return { income, expense, investment, totalOut, creditCard, balance, all, cash }
}

const cmpCurData = computed(() => buildSums(app.currentMonth))
const cmpOtherData = computed(() => compareMonth.value ? buildSums(compareMonth.value) : { income: 0, expense: 0, investment: 0, totalOut: 0, creditCard: 0, balance: 0, all: [], cash: [] })
const cmpCur = computed(() => cmpCurData.value)
const cmpOther = computed(() => cmpOtherData.value)
const cmpCurAll = computed(() => cmpCurData.value.all)
const cmpCurCash = computed(() => cmpCurData.value.cash)
const cmpOtherAll = computed(() => cmpOtherData.value.all)
const cmpOtherCash = computed(() => cmpOtherData.value.cash)

function diffBadge(a, b) {
  if (b === 0) return '—'
  const pct = (((a - b) / Math.abs(b)) * 100).toFixed(1)
  return `${Number(pct) > 0 ? '+' : ''}${pct}% vs mês comparado`
}

async function exportPdf() {
  if (typeof jspdf === 'undefined') {
    app.showMessage('Biblioteca jsPDF não carregada. Recarregue a página.', 'error')
    return
  }
  try {
    const pdf = new jspdf.jsPDF({ orientation: 'portrait', unit: 'mm', format: 'a4' })
    const W = pdf.internal.pageSize.getWidth()
    const H = pdf.internal.pageSize.getHeight()
    const margin = 14
    const contentW = W - margin * 2
    let y = margin
    const dark = [14, 19, 34]; const cardBg = [33, 38, 45]; const border = [48, 54, 61]
    const textPrimary = [230, 237, 243]; const textMuted = [139, 148, 158]
    const green = [16, 216, 132]; const red = [248, 81, 73]; const orange = [255, 166, 87]; const purple = [158, 139, 255]; const blue = [94, 127, 255]

    function checkPage(needed) {
      if (y + needed > H - margin) { pdf.addPage(); pdf.setFillColor(...dark); pdf.rect(0, 0, W, H, 'F'); y = margin }
    }
    pdf.setFillColor(...dark); pdf.rect(0, 0, W, H, 'F')
    pdf.setFontSize(18); pdf.setFont('helvetica', 'bold'); pdf.setTextColor(...purple); pdf.text('GoFund', margin, y + 6)
    pdf.setFontSize(10); pdf.setFont('helvetica', 'normal'); pdf.setTextColor(...textMuted)
    pdf.text(`Relatório Financeiro - ${formatMonthLabel(app.currentMonth)}`, margin + 30, y + 6)
    y += 14
    pdf.setDrawColor(...border); pdf.setLineWidth(0.3); pdf.line(margin, y, W - margin, y); y += 8

    const kpis = [
      { label: 'Receitas', value: formatCurrency(cur.value.income), color: green, change: incChange.value },
      { label: 'Despesas', value: formatCurrency(cur.value.expense), color: red, change: expChange.value },
      { label: 'Investimentos', value: formatCurrency(cur.value.investment), color: orange, change: invChange.value },
      { label: 'Total de Saídas', value: formatCurrency(cur.value.totalOut), color: red, change: totOutChange.value },
      { label: 'Cartão de Crédito', value: formatCurrency(cur.value.creditCard), color: purple, change: ccChange.value },
      { label: 'Saldo Líquido', value: formatCurrency(cur.value.balance), color: cur.value.balance >= 0 ? green : red, change: balChange.value },
    ]
    const cardW = (contentW - 8) / 3; const cardH = 22; const cardGap = 4
    kpis.forEach((kpi, i) => {
      const col = i % 3; const row = Math.floor(i / 3)
      if (col === 0 && row > 0) y += cardH + cardGap
      if (col === 0) checkPage(cardH + 4)
      const cx = margin + col * (cardW + cardGap); const cy = y
      pdf.setFillColor(...cardBg); pdf.roundedRect(cx, cy, cardW, cardH, 2, 2, 'F')
      pdf.setFontSize(7); pdf.setFont('helvetica', 'normal'); pdf.setTextColor(...textMuted); pdf.text(kpi.label.toUpperCase(), cx + 4, cy + 6)
      pdf.setFontSize(11); pdf.setFont('helvetica', 'bold'); pdf.setTextColor(...kpi.color); pdf.text(kpi.value, cx + 4, cy + 14)
      const chSign = kpi.change.cls === 'up' ? '+' : kpi.change.cls === 'down' ? '-' : '='
      pdf.setFontSize(7); pdf.setFont('helvetica', 'normal'); pdf.setTextColor(...textMuted)
      pdf.text(`${chSign} ${Math.abs(kpi.change.pct).toFixed(1)}% vs mês anterior`, cx + 4, cy + 19)
    })
    y += cardH + 10

    if (sortedCats.value.length) {
      checkPage(20); pdf.setFontSize(12); pdf.setFont('helvetica', 'bold'); pdf.setTextColor(...textPrimary); pdf.text('Despesas por Categoria', margin, y); y += 7
      sortedCats.value.forEach(([cat, amount]) => {
        checkPage(7)
        pdf.setFontSize(8.5); pdf.setFont('helvetica', 'normal'); pdf.setTextColor(...textPrimary); pdf.text(cat, margin + 3, y + 2)
        pdf.setTextColor(...red); pdf.text(formatCurrency(amount), margin + contentW * 0.55, y + 2)
        y += 6.5
      })
    }

    pdf.save(`relatorio-${app.currentMonth}.pdf`)
    app.showMessage(`PDF salvo como relatorio-${app.currentMonth}.pdf`, 'success')
  } catch (err) {
    app.showMessage(`Erro ao gerar PDF: ${err.message || err}`, 'error')
  }
}

watch(() => app.currentMonth, month => {
  statementBalanceInput.value = loadStatementBalance(month)
}, { immediate: true })
watch(statementBalanceInput, value => saveStatementBalance(app.currentMonth, value))
watch(() => [app.currentMonth, app.theme, activeTab.value, data.transactions.length], () => {
  if (activeTab.value === 'summary') nextTick(renderPatrimonioChart)
}, { deep: true })
onMounted(() => {
  data.fetchMarketRates(false)
  nextTick(renderPatrimonioChart)
})
</script>

<style scoped>
.v2-rep-page { display: flex; flex-direction: column; gap: 1.15rem; }
.v2-rep-bar { display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; flex-wrap: wrap; }
.v2-rep-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.35fr) minmax(0, 1fr);
  gap: 1.15rem;
}
@media (max-width: 1040px) { .v2-rep-grid { grid-template-columns: 1fr; } }
.v2-rep-chart { height: 270px; position: relative; }

.v2-cat-bars { display: flex; flex-direction: column; gap: 0.85rem; }
.v2-cat-bar-item { display: flex; flex-direction: column; gap: 0.35rem; }
.v2-cat-bar-row { display: flex; align-items: baseline; justify-content: space-between; gap: 0.5rem; font-size: 0.84rem; }
.v2-cat-bar-name { color: var(--v2-text); font-weight: 700; }
.v2-cat-bar-val { font-size: 0.8rem; color: var(--v2-text-2); }
.v2-cat-delta { font-size: 0.74rem; font-weight: 700; margin-left: 0.2rem; }

.v2-cmp-cols { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 1rem; }
@media (max-width: 760px) { .v2-cmp-cols { grid-template-columns: 1fr; } }
.v2-cmp-col {
  padding: 1rem;
  border-radius: 14px;
  background: var(--v2-surface-2);
  border: 1px solid var(--v2-border);
}
.v2-cmp-col h3 { margin: 0 0 0.75rem; font-size: 0.96rem; color: var(--v2-text); text-transform: capitalize; }
.v2-cmp-list { display: flex; flex-direction: column; gap: 0.55rem; }
.v2-cmp-list > div { display: flex; justify-content: space-between; font-size: 0.85rem; color: var(--v2-text-2); }
.v2-cmp-foot { margin: 0.75rem 0 0; font-size: 0.76rem; color: var(--v2-text-3); }

.v2-audit-list { display: flex; flex-direction: column; gap: 0.45rem; }
.v2-audit-row {
  display: flex; align-items: center; justify-content: space-between;
  padding: 0.65rem 0.85rem; border-radius: 10px; background: var(--v2-surface-2); font-size: 0.84rem;
}
.v2-audit-ok {
  display: flex; align-items: center; gap: 0.5rem; padding: 0.75rem 0.95rem;
  border-radius: 10px; background: var(--v2-green-soft); color: var(--v2-green); font-size: 0.84rem; font-weight: 600;
}
.v2-empty-inline { margin: 0; font-size: 0.84rem; color: var(--v2-text-3); }
</style>
