<template>
  <div class="v2-inst-page">
    <!-- Top 3 KPIs -->
    <section v-if="months.length" class="v2-kpi-grid">
      <article class="v2-kpi-card">
        <span class="v2-kpi-label">Compromisso Total Futuro</span>
        <strong class="v2-kpi-val v2-tone-red">{{ formatCurrency(totalFutureCommitment) }}</strong>
        <span class="v2-kpi-sub">Distribuído nos próximos {{ months.length }} {{ months.length === 1 ? 'mês' : 'meses' }}</span>
      </article>
      <article class="v2-kpi-card">
        <span class="v2-kpi-label">Parcelas em {{ formatMonthLabel(app.currentMonth) }}</span>
        <strong class="v2-kpi-val">{{ formatCurrency(currentMonthTotal) }}</strong>
        <span class="v2-kpi-sub">{{ currentMonthCount }} compra(s) ativa(s) neste mês</span>
      </article>
      <article class="v2-kpi-card">
        <span class="v2-kpi-label">Próximo Alívio na Fatura</span>
        <strong class="v2-kpi-val v2-tone-green">{{ nextRelief ? formatMonthLabel(nextRelief.reliefMonth) : 'Em breve' }}</strong>
        <span class="v2-kpi-sub">
          <template v-if="nextRelief">
            Termina "{{ nextRelief.description }}" (-{{ formatCurrency(nextRelief.amount) }}/mês)
          </template>
          <template v-else>
            Acompanhe o cronograma abaixo
          </template>
        </span>
      </article>
    </section>

    <!-- Empty states -->
    <section v-if="!installmentTx.length" class="v2-card v2-empty-inst">
      <AppIcon name="calendar" :size="30" style="color:var(--v2-text-3)" />
      <h3>Nenhuma compra parcelada encontrada</h3>
      <p>Registre uma compra com parcelas maiores que 1 no Extrato para visualizar quanto das próximas faturas está comprometido.</p>
      <button class="v2-btn primary sm" type="button" @click="goNewInstallment">
        <AppIcon name="plus" :size="14" />
        <span>Nova Compra Parcelada</span>
      </button>
    </section>

    <section v-else-if="!months.length" class="v2-card v2-empty-inst">
      <AppIcon name="check" :size="30" class="v2-tone-green" />
      <h3>Nenhuma parcela futura pendente</h3>
      <p>Todas as suas compras parceladas anteriores já foram encerradas antes de {{ formatMonthLabel(app.currentMonth) }}.</p>
    </section>

    <template v-else>
      <!-- Visual Monthly Commitment Bar Chart -->
      <section class="v2-card">
        <div class="v2-card-head">
          <div>
            <h2 class="v2-card-title">Evolução do Comprometimento Mensal</h2>
            <p class="v2-card-sub">Valor comprometido em parcelas mês a mês</p>
          </div>
          <button class="v2-btn primary sm" type="button" @click="goNewInstallment">
            <AppIcon name="plus" :size="14" />
            <span>Nova Parcelada</span>
          </button>
        </div>

        <div class="v2-bars-scroll">
          <div class="v2-bars-grid">
            <div v-for="m in chartMonths" :key="'bar-' + m" class="v2-bar-col">
              <span class="v2-bar-val v2-mono" :class="{ current: m === app.currentMonth }">
                {{ formatCompact(monthTotal(m)) }}
              </span>
              <div class="v2-bar-track">
                <div
                  class="v2-bar-fill"
                  :class="{ current: m === app.currentMonth }"
                  :style="{ height: barHeightPct(m) + '%' }"
                ></div>
              </div>
              <span class="v2-bar-lbl" :class="{ current: m === app.currentMonth }">
                {{ shortMonthLabel(m) }}
              </span>
            </div>
          </div>
        </div>
      </section>

      <!-- Detailed Timeline -->
      <section class="v2-timeline-stack">
        <article
          v-for="m in months"
          :key="m"
          class="v2-card v2-month-card"
          :class="{ 'is-current': m === app.currentMonth }"
        >
          <div class="v2-month-card-head">
            <div style="display:flex;align-items:center;gap:0.5rem">
              <h3 class="v2-month-card-title">{{ formatMonthLabel(m) }}</h3>
              <span v-if="m === app.currentMonth" class="v2-badge primary">Mês atual</span>
            </div>
            <strong class="v2-mono v2-tone-red">{{ formatCurrency(monthTotal(m)) }}</strong>
          </div>

          <div class="v2-inst-rows">
            <div v-for="(item, idx) in futureByMonth[m]" :key="idx" class="v2-inst-row">
              <div class="v2-tx-icon despesa">
                <AppIcon :name="getCategoryIconName(item.category)" :size="16" />
              </div>
              <div style="flex:1;min-width:0">
                <p class="v2-tx-title">{{ item.description }}</p>
                <p class="v2-tx-meta">
                  <span>Parcela {{ item.installment }} de {{ item.total }}</span>
                  <span>•</span>
                  <span>{{ item.category }}</span>
                  <span v-if="item.installment === item.total" class="v2-badge green">Última parcela</span>
                </p>
              </div>
              <strong class="v2-mono v2-tone-red">{{ formatCurrency(item.amount) }}</strong>
            </div>
          </div>
        </article>
      </section>
    </template>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useDataStore } from '../stores/data.js'
import { useAppStore } from '../stores/app.js'
import AppIcon from '../components/AppIcon.vue'
import { getCategoryIconName } from '../utils/categoryIcons.js'
import { formatCurrency, formatMonthLabel, getMonthShift } from '../helpers.js'

const router = useRouter()
const data = useDataStore()
const app = useAppStore()

const installmentTx = computed(() => data.transactions.filter(t => t.installments > 1))

const futureByMonth = computed(() => {
  const byMonth = {}
  installmentTx.value.forEach(t => {
    const [sy, sm] = t.date.slice(0, 7).split('-').map(Number)
    for (let i = 0; i < t.installments; i++) {
      const d = new Date(sy, sm - 1 + i, 1)
      const m = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
      if (m < app.currentMonth) continue
      if (!byMonth[m]) byMonth[m] = []
      byMonth[m].push({
        description: t.description,
        category: t.category,
        amount: t.amount,
        installment: i + 1,
        total: t.installments,
      })
    }
  })
  return byMonth
})

const months = computed(() => Object.keys(futureByMonth.value).sort())
const chartMonths = computed(() => months.value.slice(0, 8))

function monthTotal(m) {
  return (futureByMonth.value[m] || []).reduce((s, i) => s + i.amount, 0)
}

const totalFutureCommitment = computed(() => months.value.reduce((sum, m) => sum + monthTotal(m), 0))
const currentMonthTotal = computed(() => monthTotal(app.currentMonth))
const currentMonthCount = computed(() => (futureByMonth.value[app.currentMonth] || []).length)

const maxBarVal = computed(() => {
  const vals = chartMonths.value.map(monthTotal)
  return Math.max(1, ...vals)
})

function barHeightPct(m) {
  return Math.max(12, Math.round((monthTotal(m) / maxBarVal.value) * 100))
}

function formatCompact(val) {
  if (val >= 1000) return `R$ ${(val / 1000).toFixed(1)}k`
  return `R$ ${Math.round(val)}`
}

function shortMonthLabel(ym) {
  const [y, m] = ym.split('-').map(Number)
  const dt = new Date(y, m - 1, 1)
  const mon = dt.toLocaleDateString('pt-BR', { month: 'short' }).replace('.', '')
  return `${mon.charAt(0).toUpperCase()}${mon.slice(1).toLowerCase()}/${String(y).slice(-2)}`
}

// Find earliest finishing installment -> relief starts the following month
const nextRelief = computed(() => {
  for (const m of months.value) {
    const ending = (futureByMonth.value[m] || []).filter(i => i.installment === i.total)
    if (ending.length) {
      const biggest = ending.slice().sort((a, b) => b.amount - a.amount)[0]
      return {
        description: biggest.description,
        amount: biggest.amount,
        lastMonth: m,
        reliefMonth: getMonthShift(m, 1),
      }
    }
  }
  return null
})

function goNewInstallment() {
  app.requestNewTransaction()
  router.push({ name: 'transactions' })
}
</script>

<style scoped>
.v2-inst-page { display: flex; flex-direction: column; gap: 1.15rem; }
.v2-bars-scroll { overflow-x: auto; padding-bottom: 0.25rem; }
.v2-bars-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(76px, 1fr));
  gap: 0.85rem;
}
@media (max-width: 640px) {
  .v2-bars-grid {
    grid-template-columns: repeat(auto-fit, minmax(54px, 1fr));
    gap: 0.45rem;
  }
  .v2-bar-val { font-size: 0.68rem; }
  .v2-bar-lbl { font-size: 0.7rem; }
}
.v2-bar-col {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.45rem;
}
.v2-bar-val { font-size: 0.74rem; color: var(--v2-text-3); font-weight: 700; }
.v2-bar-val.current { color: var(--v2-primary); }
.v2-bar-track {
  width: 100%;
  max-width: 96px;
  height: 118px;
  display: flex;
  align-items: flex-end;
  justify-content: center;
}
.v2-bar-fill {
  width: 100%;
  border-radius: 10px;
  background: var(--v2-primary-soft);
  border: 1px solid var(--v2-primary-border);
  transition: height 0.25s ease;
}
.v2-bar-fill.current {
  background: var(--v2-primary);
  border-color: var(--v2-primary);
}
.v2-bar-lbl { font-size: 0.76rem; color: var(--v2-text-3); font-weight: 600; }
.v2-bar-lbl.current { color: var(--v2-text); font-weight: 800; }

.v2-timeline-stack { display: flex; flex-direction: column; gap: 0.9rem; }
.v2-month-card.is-current { border-color: var(--v2-primary-border); }
.v2-month-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  margin-bottom: 0.8rem;
}
.v2-month-card-title { margin: 0; font-size: 0.98rem; font-weight: 800; color: var(--v2-text); text-transform: capitalize; }
.v2-inst-rows { display: flex; flex-direction: column; gap: 0.5rem; }
.v2-inst-row {
  display: flex;
  align-items: center;
  gap: 0.8rem;
  padding: 0.7rem 0.85rem;
  border-radius: 12px;
  background: var(--v2-surface-2);
}
.v2-empty-inst {
  text-align: center;
  padding: 2.5rem 1.25rem;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.5rem;
}
.v2-empty-inst h3 { margin: 0; font-size: 1rem; color: var(--v2-text); }
.v2-empty-inst p { margin: 0 0 0.5rem; font-size: 0.84rem; color: var(--v2-text-3); max-width: 440px; }
</style>
