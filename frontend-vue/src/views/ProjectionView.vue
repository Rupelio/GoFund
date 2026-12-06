<template>
  <div class="v2-proj-page">
    <!-- Official BCB Rates Strip (Selic / CDI / Caixinha / IPCA) -->
    <section class="v2-card v2-bcb-strip">
      <div class="v2-bcb-head">
        <div style="display:flex;align-items:center;gap:0.55rem">
          <span class="v2-bcb-icon"><AppIcon name="bank" :size="16" /></span>
          <div>
            <strong style="font-size:0.88rem;color:var(--v2-text)">Taxas Oficiais do Mercado (Banco Central — BCB)</strong>
            <p style="margin:0;font-size:0.75rem;color:var(--v2-text-3)">
              Referência {{ rates?.referenceDate || 'hoje' }} •
              {{ rates?.source === 'bcb' ? 'Sincronizado via API oficial BCB SGS' : 'Taxa de referência ativa' }}
            </p>
          </div>
        </div>
        <button class="v2-btn sm" type="button" :disabled="data.marketRatesLoading" @click="refreshRates">
          <AppIcon name="refresh" :size="14" />
          <span>{{ data.marketRatesLoading ? 'Atualizando...' : 'Atualizar BCB' }}</span>
        </button>
      </div>

      <div v-if="rates" class="v2-bcb-grid">
        <div class="v2-bcb-metric">
          <span>Selic Meta</span>
          <strong class="v2-mono">{{ rates.selicAnnual.toFixed(2) }}% a.a.</strong>
          <small>{{ rates.selicMonthly.toFixed(2) }}% a.m.</small>
        </div>
        <div class="v2-bcb-metric">
          <span>CDI (100%)</span>
          <strong class="v2-mono v2-tone-primary">{{ rates.cdiAnnual.toFixed(2) }}% a.a.</strong>
          <small>{{ rates.cdiMonthly.toFixed(2) }}% a.m. bruto</small>
        </div>
        <div class="v2-bcb-metric">
          <span>Caixinha 100% CDI</span>
          <strong class="v2-mono v2-tone-green">~{{ rates.caixinha100CdiNetMonthly.toFixed(2) }}% a.m.</strong>
          <small>Líq. est. (IR 17,5%) • Turbo 115%: {{ rates.caixinha115CdiMonthly.toFixed(2) }}%</small>
        </div>
        <div class="v2-bcb-metric">
          <span>IPCA (12 meses)</span>
          <strong class="v2-mono v2-tone-amber">{{ rates.ipca12mAnnual.toFixed(2) }}% a.a.</strong>
          <small>Juro real CDI: +{{ rates.realRateAnnual.toFixed(2) }}% a.a.</small>
        </div>
      </div>
    </section>

    <!-- Main 2-Column Simulator Layout -->
    <div class="v2-proj-grid">
      <!-- Left: Scenario Controls -->
      <section class="v2-card v2-proj-controls">
        <h2 class="v2-card-title">Parâmetros do Cenário</h2>
        <p class="v2-card-sub" style="margin-bottom:0.9rem">
          Deixe vazio para usar automaticamente sua média real dos últimos 3 meses.
        </p>

        <form class="v2-proj-form" @submit.prevent="handleSubmit">
          <div class="v2-field">
            <span>Horizonte de simulação</span>
            <div class="v2-horizon-pills">
              <button
                v-for="m in [6, 12, 24]"
                :key="m"
                type="button"
                class="v2-h-pill"
                :class="{ active: form.months === m }"
                @click="selectHorizon(m)"
              >
                {{ m }} meses
              </button>
            </div>
          </div>

          <label class="v2-field">
            <span>Receita mensal (R$)</span>
            <input
              v-model.number="form.income"
              type="number"
              min="0"
              step="0.01"
              :placeholder="model ? `Auto (média ${formatCurrency(model.expectedIncome)})` : 'Auto'"
            />
          </label>

          <label class="v2-field">
            <span>Despesa mensal (R$)</span>
            <input
              v-model.number="form.expense"
              type="number"
              min="0"
              step="0.01"
              :placeholder="model ? `Auto (média ${formatCurrency(model.expectedExpense)})` : 'Auto'"
            />
          </label>

          <label class="v2-field">
            <span>Aporte mensal em investimentos (R$)</span>
            <input
              v-model.number="form.investment"
              type="number"
              min="0"
              step="0.01"
              :placeholder="model ? `Auto (média ${formatCurrency(model.expectedInvestment)})` : 'Auto'"
            />
          </label>

          <button class="v2-btn primary" type="submit" style="width:100%;margin-top:0.25rem">
            <AppIcon name="refresh" :size="15" />
            <span>Atualizar Simulação</span>
          </button>
        </form>

        <!-- Benchmark Comparison Box -->
        <div v-if="rates && model && model.investedCapital > 0" class="v2-bcb-sim-box">
          <span class="v2-kpi-label">Comparativo Caixinha 100% CDI</span>
          <p>
            Seu capital investido atual ({{ formatCurrency(model.investedCapital) }}) rendendo a
            <strong>{{ rates.caixinha100CdiNetMonthly.toFixed(2) }}% a.m. líq.</strong> gera cerca de
            <strong class="v2-tone-green">{{ formatCurrency(model.investedCapital * (rates.caixinha100CdiNetMonthly / 100)) }}/mês</strong>
            em juros compostos.
          </p>
        </div>
      </section>

      <!-- Right: KPI Results + Growth Curve -->
      <section class="v2-card v2-proj-main">
        <div v-if="model" class="v2-proj-kpis">
          <div class="v2-pkpi">
            <span>Caixa projetado ({{ horizonLabel }})</span>
            <strong class="v2-mono v2-tone-green">{{ formatCurrency(model.projectedEndCash) }}</strong>
          </div>
          <div class="v2-pkpi">
            <span>Patrimônio total ({{ horizonLabel }})</span>
            <strong class="v2-mono v2-tone-primary">{{ formatCurrency(model.projectedEndPatrimonio || model.projectedEndCash) }}</strong>
          </div>
          <div class="v2-pkpi">
            <span>{{ model.expectedNet >= 0 ? 'Crescimento mensal' : 'Redução mensal' }}</span>
            <strong class="v2-mono" :class="model.expectedNet >= 0 ? 'v2-tone-green' : 'v2-tone-red'">
              {{ model.expectedNet >= 0 ? '+' : '' }} {{ formatCurrency(model.expectedNet) }}
            </strong>
          </div>
        </div>

        <div class="v2-card-head" style="margin-top:0.35rem;margin-bottom:0.65rem">
          <div>
            <h2 class="v2-card-title">Curva de Crescimento: Patrimônio Total vs Caixa</h2>
            <p v-if="model" class="v2-card-sub">
              Base: {{ model.basisDescription }} • Saldo atual: {{ formatCurrency(model.currentCash) }}
            </p>
          </div>
        </div>

        <div class="v2-proj-chart-wrap">
          <canvas ref="chartCanvas"></canvas>
        </div>

        <div v-if="model && model.investedCapital > 0" class="v2-proj-foot-pills">
          <span class="v2-badge">Investido: {{ formatCurrency(model.investedCapital) }}</span>
          <span v-if="model.avgYieldRate > 0" class="v2-badge green">
            Rend. mensal est.: {{ formatCurrency(model.estimatedMonthlyYield) }} ({{ model.avgYieldRate.toFixed(2) }}%/mês)
          </span>
          <span v-if="model.totalProjectedYields > 0" class="v2-badge primary">
            Juros acumulados ({{ model.futureMonths.length }}m): {{ formatCurrency(model.totalProjectedYields) }}
          </span>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, nextTick } from 'vue'
import { useDataStore } from '../stores/data.js'
import { useAppStore } from '../stores/app.js'
import AppIcon from '../components/AppIcon.vue'
import { formatCurrency, formatMonthLabel, getChartTheme, withAlpha, getYAxisConfig } from '../helpers.js'

const data = useDataStore()
const app = useAppStore()
const chartCanvas = ref(null)
let chartInstance = null

const form = ref({
  months: data.projection.months || 12,
  income: data.projection.income,
  expense: data.projection.expense,
  investment: data.projection.investment,
})

const rates = computed(() => data.marketRates)

const model = computed(() => {
  if (!data.transactions.length && !data.projection.months) return null
  return data.buildProjectionModel()
})

const horizonLabel = computed(() => {
  if (!model.value || !model.value.futureMonths.length) return `${form.value.months}m`
  const last = model.value.futureMonths[model.value.futureMonths.length - 1] || app.currentMonth
  return formatMonthLabel(last)
})

function selectHorizon(m) {
  form.value.months = m
  handleSubmit()
}

function handleSubmit() {
  data.saveProjection({
    months: form.value.months,
    income: form.value.income || null,
    expense: form.value.expense || null,
    investment: form.value.investment || null,
  })
}

async function refreshRates() {
  await data.fetchMarketRates(true)
  app.showMessage('Taxas oficiais Selic, CDI e IPCA atualizadas via Banco Central.', 'success')
}

function renderChart() {
  if (!chartCanvas.value || !model.value || typeof Chart === 'undefined') return
  if (chartInstance) chartInstance.destroy()
  const m = model.value
  const theme = getChartTheme()
  const yConfig = getYAxisConfig(theme, [m.actual.filter(v => v != null), m.projected.filter(v => v != null), m.projectedPatrimonio.filter(v => v != null)])
  chartInstance = new Chart(chartCanvas.value, {
    type: 'line',
    data: {
      labels: m.labels,
      datasets: [
        {
          label: 'Caixa Real',
          data: m.actual,
          borderColor: theme.actualColor,
          backgroundColor: withAlpha(theme.actualColor, 0.1),
          fill: true, tension: 0.35, pointRadius: 3, borderWidth: 2,
        },
        {
          label: 'Caixa Projetado',
          data: m.projected,
          borderColor: theme.projectedColor,
          backgroundColor: theme.projectedFill,
          borderDash: [6, 3], fill: true, tension: 0.35, pointRadius: 3, borderWidth: 2,
        },
        {
          label: 'Patrimônio Total Projetado',
          data: m.projectedPatrimonio,
          borderColor: theme.patrimonioColor,
          backgroundColor: theme.patrimonioFill,
          borderDash: [4, 4], fill: true, tension: 0.35, pointRadius: 3, borderWidth: 2,
        },
      ],
    },
    options: {
      responsive: true, maintainAspectRatio: false,
      interaction: { mode: 'index', intersect: false },
      plugins: {
        legend: { labels: { color: theme.labelColor, usePointStyle: true, boxWidth: 8 } },
        tooltip: { callbacks: { label: ctx => `${ctx.dataset.label}: ${formatCurrency(ctx.parsed.y)}` } },
      },
      scales: {
        x: { grid: { color: theme.gridColor }, ticks: { color: theme.labelColor } },
        y: yConfig,
      },
    },
  })
}

watch(() => [model.value, app.theme], () => nextTick(renderChart), { deep: true })
onMounted(() => {
  data.fetchMarketRates(false)
  if (model.value) nextTick(renderChart)
})
</script>

<style scoped>
.v2-proj-page { display: flex; flex-direction: column; gap: 1.15rem; }

.v2-bcb-strip { display: flex; flex-direction: column; gap: 0.9rem; }
.v2-bcb-head { display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; flex-wrap: wrap; }
.v2-bcb-icon {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  background: var(--v2-primary-soft);
  color: var(--v2-primary);
  display: grid;
  place-items: center;
  flex-shrink: 0;
}
.v2-bcb-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(175px, 1fr));
  gap: 0.75rem;
}
.v2-bcb-metric {
  background: var(--v2-surface-2);
  border: 1px solid var(--v2-border);
  border-radius: 12px;
  padding: 0.75rem 0.9rem;
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
}
.v2-bcb-metric span { font-size: 0.73rem; font-weight: 700; color: var(--v2-text-3); text-transform: uppercase; letter-spacing: 0.04em; }
.v2-bcb-metric strong { font-size: 1.05rem; font-weight: 800; color: var(--v2-text); }
.v2-bcb-metric small { font-size: 0.73rem; color: var(--v2-text-3); }

.v2-proj-grid {
  display: grid;
  grid-template-columns: 330px minmax(0, 1fr);
  gap: 1.15rem;
  align-items: start;
}
@media (max-width: 1040px) {
  .v2-proj-grid { grid-template-columns: 1fr; }
}

.v2-proj-form { display: flex; flex-direction: column; gap: 0.85rem; }
.v2-field { display: flex; flex-direction: column; gap: 0.3rem; }
.v2-field > span { font-size: 0.78rem; font-weight: 700; color: var(--v2-text-2); }
.v2-horizon-pills { display: grid; grid-template-columns: repeat(3, 1fr); gap: 0.45rem; }
.v2-h-pill {
  height: 34px;
  border-radius: 9px;
  border: 1px solid var(--v2-border);
  background: var(--v2-surface-2);
  color: var(--v2-text-2);
  font-family: inherit;
  font-size: 0.8rem;
  font-weight: 700;
  cursor: pointer;
}
.v2-h-pill.active {
  background: var(--v2-primary);
  border-color: var(--v2-primary);
  color: #fff;
}

.v2-bcb-sim-box {
  margin-top: 1rem;
  padding: 0.85rem;
  border-radius: 12px;
  background: var(--v2-primary-soft);
  border: 1px solid var(--v2-primary-border);
}
.v2-bcb-sim-box p { margin: 0.3rem 0 0; font-size: 0.8rem; line-height: 1.45; color: var(--v2-text-2); }

.v2-proj-main { display: flex; flex-direction: column; gap: 0.85rem; }
.v2-proj-kpis {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  gap: 0.75rem;
}
.v2-pkpi {
  padding: 0.85rem 1rem;
  border-radius: 12px;
  background: var(--v2-surface-2);
  border: 1px solid var(--v2-border);
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
}
.v2-pkpi span { font-size: 0.75rem; font-weight: 600; color: var(--v2-text-3); }
.v2-pkpi strong { font-size: 1.2rem; font-weight: 800; color: var(--v2-text); }
.v2-proj-chart-wrap { height: 300px; position: relative; }
.v2-proj-foot-pills { display: flex; gap: 0.5rem; flex-wrap: wrap; }
</style>
