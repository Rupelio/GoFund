<template>
  <div class="v2-goals-page">
    <!-- Top Summary KPIs -->
    <section class="v2-kpi-grid">
      <article class="v2-kpi-card">
        <span class="v2-kpi-label">Total Acumulado</span>
        <strong class="v2-kpi-val v2-tone-green">{{ formatCurrency(totals.current) }}</strong>
        <span class="v2-kpi-sub">{{ totals.overallPct.toFixed(1) }}% dos objetivos</span>
      </article>
      <article class="v2-kpi-card">
        <span class="v2-kpi-label">Objetivo Total</span>
        <strong class="v2-kpi-val">{{ formatCurrency(totals.target) }}</strong>
        <span class="v2-kpi-sub">Faltam {{ formatCurrency(Math.max(0, totals.target - totals.current)) }}</span>
      </article>
      <article class="v2-kpi-card">
        <span class="v2-kpi-label">Status das Metas</span>
        <strong class="v2-kpi-val v2-tone-primary">{{ totals.completed }} / {{ data.goals.length }}</strong>
        <span class="v2-kpi-sub">{{ totals.completed }} concluída(s)</span>
      </article>
    </section>

    <div style="display:flex;align-items:center;justify-content:space-between;gap:0.75rem;flex-wrap:wrap">
      <span style="font-size:0.72rem;font-weight:800;letter-spacing:0.07em;color:var(--v2-text-3)">SEUS OBJETIVOS FINANCEIROS</span>
      <button class="v2-btn primary" type="button" @click="openNewDrawer">
        <AppIcon name="plus" :size="15" />
        <span>Nova Meta</span>
      </button>
    </div>

    <!-- Empty State -->
    <section v-if="!sortedGoals.length" class="v2-card v2-empty-goals">
      <AppIcon name="target" :size="30" style="color:var(--v2-text-3)" />
      <h3>Nenhuma meta cadastrada</h3>
      <p>Defina objetivos com valor alvo e prazo para acompanhar quanto guardar por mês.</p>
      <button class="v2-btn primary sm" type="button" @click="openNewDrawer">
        <AppIcon name="plus" :size="14" />
        <span>Criar primeira meta</span>
      </button>
    </section>

    <!-- 2-Column Visual Goal Cards -->
    <section v-else class="v2-goals-grid">
      <article v-for="g in sortedGoals" :key="g.id" class="v2-card v2-goal-card">
        <div class="v2-goal-head">
          <div style="display:flex;align-items:center;gap:0.6rem;min-width:0">
            <span class="v2-goal-icon" :class="g.tone">
              <AppIcon :name="g.isComplete ? 'check' : 'target'" :size="17" />
            </span>
            <h3 class="v2-goal-name">{{ g.name }}</h3>
          </div>
          <span class="v2-badge" :class="g.tone">{{ g.statusLabel }}</span>
        </div>

        <div class="v2-goal-nums">
          <div class="v2-mono">
            <strong class="v2-goal-curr">{{ formatCurrency(g.current) }}</strong>
            <span class="v2-goal-targ"> / {{ formatCurrency(g.target) }}</span>
          </div>
          <strong class="v2-mono" :class="g.tone === 'green' ? 'v2-tone-green' : g.tone === 'red' ? 'v2-tone-red' : 'v2-tone-primary'">
            {{ g.pct.toFixed(1) }}%
          </strong>
        </div>

        <div class="v2-progress" :class="g.tone">
          <span :style="{ width: Math.min(g.pct, 100) + '%' }"></span>
        </div>

        <p class="v2-goal-meta">
          <span>Prazo: {{ g.dueText }}</span>
          <span v-if="g.monthlyNeeded > 0">• Faltam {{ formatCurrency(g.remaining) }} ({{ formatCurrency(g.monthlyNeeded) }}/mês)</span>
          <span v-else-if="g.isComplete">• Objetivo 100% atingido</span>
        </p>

        <div class="v2-goal-footer">
          <form v-if="!g.isComplete" class="v2-contrib-form" @submit.prevent="doContribution(g)">
            <input
              v-model.number="contributions[g.id]"
              type="number"
              min="0.01"
              step="0.01"
              placeholder="Aporte (R$)"
              required
            />
            <button class="v2-btn primary sm" type="submit">
              <AppIcon name="plus" :size="13" />
              <span>Aportar</span>
            </button>
          </form>
          <div style="display:flex;gap:0.4rem;margin-left:auto">
            <button class="v2-btn sm" type="button" @click="editGoal(g)">Editar</button>
            <button class="v2-btn danger sm" type="button" @click="confirmDeleteGoal(g)">Excluir</button>
          </div>
        </div>
      </article>
    </section>

    <!-- Slide-Over Drawer: Nova / Editar Meta -->
    <Teleport to="body">
      <div v-if="drawerOpen" class="v2-drawer-backdrop" @click.self="closeDrawer">
      <section class="v2-drawer" role="dialog" aria-modal="true">
        <header class="v2-drawer-head">
          <h3>{{ editingId ? 'Editar Meta' : 'Nova Meta Financeira' }}</h3>
          <button class="v2-icon-btn" type="button" aria-label="Fechar" @click="closeDrawer">
            <AppIcon name="x" :size="16" />
          </button>
        </header>

        <form id="goal-drawer-form" class="v2-drawer-body" @submit.prevent="handleSubmit">
          <label class="v2-field">
            <span>Nome do objetivo</span>
            <input v-model="form.name" type="text" placeholder="Ex: Reserva de Emergência, Viagem..." maxlength="60" required />
          </label>
          <div style="display:grid;grid-template-columns:1fr 1fr;gap:0.75rem">
            <label class="v2-field">
              <span>Valor Alvo (R$)</span>
              <input v-model.number="form.target" type="number" min="0.01" step="0.01" placeholder="10000" required />
            </label>
            <label class="v2-field">
              <span>Valor Atual (R$)</span>
              <input v-model.number="form.current" type="number" min="0" step="0.01" placeholder="0" required />
            </label>
          </div>
          <label class="v2-field">
            <span>Prazo desejado (opcional)</span>
            <input v-model="form.dueDate" type="date" />
          </label>
        </form>

        <footer class="v2-drawer-foot">
          <button class="v2-btn" type="button" @click="closeDrawer">Cancelar</button>
          <button class="v2-btn primary" type="submit" form="goal-drawer-form">
            <AppIcon name="check" :size="15" />
            <span>{{ editingId ? 'Atualizar Meta' : 'Criar Meta' }}</span>
          </button>
        </footer>
      </section>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, computed, inject } from 'vue'
import { useDataStore } from '../stores/data.js'
import AppIcon from '../components/AppIcon.vue'
import { formatCurrency, formatGoalDueDate, getTodayDate } from '../helpers.js'

const data = useDataStore()
const confirm = inject('confirm')

const drawerOpen = ref(false)
const form = ref({ name: '', target: null, current: 0, dueDate: '' })
const editingId = computed(() => data.editingGoalId)
const contributions = reactive({})

const sortedGoals = computed(() => {
  const today = new Date(`${getTodayDate()}T00:00:00`)
  return [...data.goals]
    .sort((a, b) => {
      if (!a.dueDate && !b.dueDate) return a.name.localeCompare(b.name, 'pt-BR')
      if (!a.dueDate) return 1
      if (!b.dueDate) return -1
      return a.dueDate.localeCompare(b.dueDate)
    })
    .map(g => {
      const ratio = g.target > 0 ? g.current / g.target : 0
      const pct = ratio * 100
      const remaining = Math.max(0, (g.target || 0) - (g.current || 0))
      const due = g.dueDate ? new Date(`${g.dueDate}T00:00:00`) : null
      const isComplete = g.current >= g.target && g.target > 0
      const isOverdue = Boolean(due && !isComplete && due < today)
      const dueText = g.dueDate ? formatGoalDueDate(g.dueDate) : 'Sem prazo'
      const statusLabel = isComplete ? 'Concluída' : isOverdue ? 'Atrasada' : 'Em andamento'
      const tone = isComplete ? 'green' : isOverdue ? 'red' : 'primary'

      let monthlyNeeded = 0
      if (!isComplete && due && due > today && remaining > 0) {
        const months = Math.max(1, Math.ceil((due - today) / (86400000 * 30)))
        monthlyNeeded = remaining / months
      }
      return { ...g, pct, remaining, isComplete, isOverdue, dueText, statusLabel, tone, monthlyNeeded }
    })
})

const totals = computed(() => {
  const current = data.goals.reduce((s, g) => s + (Number(g.current) || 0), 0)
  const target = data.goals.reduce((s, g) => s + (Number(g.target) || 0), 0)
  const completed = sortedGoals.value.filter(g => g.isComplete).length
  const overallPct = target > 0 ? (current / target) * 100 : 0
  return { current, target, completed, overallPct }
})

function openNewDrawer() {
  data.editingGoalId = null
  form.value = { name: '', target: null, current: 0, dueDate: '' }
  drawerOpen.value = true
}
function closeDrawer() {
  drawerOpen.value = false
  data.editingGoalId = null
}
function handleSubmit() {
  data.saveGoal({
    name: form.value.name,
    target: form.value.target,
    current: form.value.current,
    dueDate: form.value.dueDate || undefined,
  }).then(ok => { if (ok) closeDrawer() })
}
function editGoal(g) {
  data.editingGoalId = g.id
  form.value = { name: g.name, target: g.target, current: g.current, dueDate: g.dueDate || '' }
  drawerOpen.value = true
}
function doContribution(g) {
  const amount = contributions[g.id]
  if (!amount || amount <= 0) return
  data.addGoalContribution(g.id, amount)
  contributions[g.id] = undefined
}
async function confirmDeleteGoal(g) {
  const ok = await confirm({ title: 'Excluir meta', message: `Deseja excluir a meta "${g.name}"?`, confirmLabel: 'Excluir', tone: 'danger' })
  if (!ok) return
  data.deleteGoal(g.id)
}
</script>

<style scoped>
.v2-goals-page { display: flex; flex-direction: column; gap: 1.15rem; }
.v2-goals-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(390px, 1fr));
  gap: 1rem;
}
@media (max-width: 500px) {
  .v2-goals-grid { grid-template-columns: 1fr; }
}
.v2-goal-card { display: flex; flex-direction: column; gap: 0.75rem; }
.v2-goal-head { display: flex; align-items: center; justify-content: space-between; gap: 0.6rem; }
.v2-goal-icon {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  flex-shrink: 0;
  background: var(--v2-primary-soft);
  color: var(--v2-primary);
}
.v2-goal-icon.green { background: var(--v2-green-soft); color: var(--v2-green); }
.v2-goal-icon.red { background: var(--v2-red-soft); color: var(--v2-red); }
.v2-goal-name { margin: 0; font-size: 1rem; font-weight: 800; color: var(--v2-text); }
.v2-goal-nums { display: flex; align-items: baseline; justify-content: space-between; gap: 0.5rem; }
.v2-goal-curr { font-size: 1.25rem; font-weight: 800; color: var(--v2-text); }
.v2-goal-targ { font-size: 0.86rem; color: var(--v2-text-3); }
.v2-goal-meta { margin: 0; font-size: 0.79rem; color: var(--v2-text-3); display: flex; gap: 0.35rem; flex-wrap: wrap; }
.v2-goal-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.65rem;
  flex-wrap: wrap;
  padding-top: 0.65rem;
  border-top: 1px solid var(--v2-border);
}
.v2-contrib-form {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  flex: 1 1 200px;
  min-width: 0;
}
.v2-contrib-form input {
  width: 110px;
  min-width: 85px;
  flex: 1 1 95px;
  max-width: 135px;
  padding: 0.35rem 0.6rem !important;
  font-size: 0.8rem !important;
}
.v2-empty-goals {
  text-align: center;
  padding: 2.5rem 1.25rem;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.5rem;
}
.v2-empty-goals h3 { margin: 0; font-size: 1rem; color: var(--v2-text); }
.v2-empty-goals p { margin: 0 0 0.5rem; font-size: 0.84rem; color: var(--v2-text-3); max-width: 420px; }
.v2-field { display: flex; flex-direction: column; gap: 0.3rem; }
.v2-field > span { font-size: 0.78rem; font-weight: 700; color: var(--v2-text-2); }
</style>
