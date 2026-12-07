<template>
  <div class="v2-accounts-page">
    <!-- Top KPI Strip + CTA -->
    <section class="v2-kpi-grid">
      <article class="v2-kpi-card">
        <span class="v2-kpi-label">Total em Contas (Liquidez)</span>
        <strong class="v2-kpi-val v2-tone-green">{{ formatCurrency(totals.liquid) }}</strong>
        <span class="v2-kpi-sub">{{ bankAccounts.length }} conta(s) bancária(s) / carteira</span>
      </article>
      <article class="v2-kpi-card">
        <span class="v2-kpi-label">Faturas Abertas (Crédito)</span>
        <strong class="v2-kpi-val v2-tone-red">{{ formatCurrency(totals.credit) }}</strong>
        <span class="v2-kpi-sub">{{ creditCards.length }} cartão(ões) cadastrado(s)</span>
      </article>
      <article class="v2-kpi-card">
        <span class="v2-kpi-label">Contas de Investimento</span>
        <strong class="v2-kpi-val v2-tone-primary">{{ formatCurrency(totals.investment) }}</strong>
        <span class="v2-kpi-sub">{{ investAccounts.length }} corretora(s) / conta(s)</span>
      </article>
    </section>

    <!-- Action Bar -->
    <div style="display:flex;align-items:center;justify-content:space-between;gap:0.75rem;flex-wrap:wrap">
      <span class="v2-section-kicker">CONTAS BANCÁRIAS, CARTEIRA E CORRETORAS</span>
      <button class="v2-btn primary" type="button" @click="openNewDrawer('corrente')">
        <AppIcon name="plus" :size="16" />
        <span>Nova Conta ou Cartão</span>
      </button>
    </div>

    <!-- Empty State -->
    <section v-if="!data.accounts.length" class="v2-card v2-empty-accounts">
      <AppIcon name="bank" :size="30" style="color:var(--v2-text-3)" />
      <h3>Nenhuma conta ou cartão cadastrado</h3>
      <p>Separe seu dinheiro líquido das faturas de cartão para ver o saldo real de cada instituição.</p>
      <button class="v2-btn primary sm" type="button" @click="openNewDrawer('corrente')">
        <AppIcon name="plus" :size="14" />
        <span>Cadastrar primeira conta</span>
      </button>
    </section>

    <!-- Section 1: Bank / Wallet / Investment Accounts -->
    <section v-if="nonCreditAccounts.length" class="v2-bank-grid">
      <article v-for="acc in nonCreditAccounts" :key="acc.id" class="v2-card v2-bank-card">
        <div class="v2-bank-head">
          <div class="v2-bank-icon" :style="{ background: hexTint(acc.color), color: acc.color || '#4F46E5' }">
            <AppIcon :name="acc.type === 'investimento' ? 'trend' : acc.type === 'carteira' ? 'wallet' : 'bank'" :size="18" />
          </div>
          <span class="v2-badge">{{ accountTypeLabel(acc.type) }}</span>
        </div>

        <h3 class="v2-bank-name">{{ acc.name }}</h3>
        <div class="v2-bank-balance v2-mono" :class="getBalance(acc.id) >= 0 ? '' : 'v2-tone-red'">
          {{ formatCurrency(getBalance(acc.id)) }}
        </div>

        <p class="v2-bank-csv">
          <AppIcon :name="accountCsvSource(acc.id) ? 'link' : 'info'" :size="13" />
          <span>{{ accountCsvSource(acc.id) ? `CSV vinculado: ${accountCsvSource(acc.id)?.label}` : 'Sem vínculo CSV automático' }}</span>
        </p>

        <div class="v2-bank-actions">
          <button class="v2-btn soft-primary sm" type="button" @click="router.push({ name: 'transactions' })">Ver extrato</button>
          <button class="v2-btn sm" type="button" @click="editAccount(acc)">Editar</button>
          <button v-if="accountCsvSource(acc.id)" class="v2-icon-btn" type="button" title="Desvincular CSV" @click="unlinkAccountSource(acc)">
            <AppIcon name="unlink" :size="14" />
          </button>
          <button class="v2-icon-btn" type="button" title="Excluir" @click="confirmDeleteAccount(acc)">
            <AppIcon name="trash" :size="14" />
          </button>
        </div>
      </article>
    </section>

    <!-- Section 2: Credit Cards -->
    <template v-if="creditCards.length">
      <div style="display:flex;align-items:center;justify-content:space-between;margin-top:0.35rem">
        <span class="v2-section-kicker">CARTÕES DE CRÉDITO (FATURA ATUAL)</span>
        <button class="v2-btn sm" type="button" @click="openNewDrawer('credito')">
          <AppIcon name="plus" :size="14" />
          <span>Adicionar Cartão</span>
        </button>
      </div>

      <section class="v2-cc-grid">
        <article
          v-for="card in creditCards"
          :key="card.id"
          class="v2-cc-card"
          :style="creditCardGradient(card.color)"
        >
          <div class="v2-cc-top">
            <strong class="v2-cc-name">{{ card.name }}</strong>
            <AppIcon name="card" :size="20" />
          </div>

          <div class="v2-cc-mid">
            <span class="v2-cc-label">FATURA / SALDO ATUAL</span>
            <div class="v2-cc-balance v2-mono">{{ formatCurrency(getBalance(card.id)) }}</div>
            <span class="v2-cc-meta">{{ countMonthTransactions(card.id) }} lançamento(s) vinculado(s) em {{ app.monthLabel }}</span>
          </div>

          <div class="v2-cc-actions">
            <button type="button" class="v2-cc-btn" @click="router.push({ name: 'transactions' })">Ver extrato</button>
            <button type="button" class="v2-cc-btn" @click="editAccount(card)">Editar</button>
            <button v-if="accountCsvSource(card.id)" type="button" class="v2-cc-btn" @click="unlinkAccountSource(card)">Desvincular CSV</button>
            <button type="button" class="v2-cc-btn danger" title="Excluir cartão" aria-label="Excluir cartão" @click="confirmDeleteAccount(card)">
              <AppIcon name="trash" :size="14" />
            </button>
          </div>
        </article>
      </section>
    </template>

    <!-- Slide-Over Drawer: Nova / Editar Conta -->
    <Teleport to="body">
      <div v-if="drawerOpen" class="v2-drawer-backdrop" @click.self="closeDrawer">
      <section class="v2-drawer" role="dialog" aria-modal="true">
        <header class="v2-drawer-head">
          <h3>{{ editingId ? 'Editar Conta' : 'Nova Conta ou Cartão' }}</h3>
          <button class="v2-icon-btn" type="button" aria-label="Fechar" @click="closeDrawer">
            <AppIcon name="x" :size="16" />
          </button>
        </header>

        <form id="account-drawer-form" class="v2-drawer-body" @submit.prevent="handleSubmit">
          <label class="v2-field">
            <span>Nome da instituição / cartão</span>
            <input v-model="form.name" type="text" placeholder="Ex: Nubank Corrente, Inter Black..." maxlength="40" required />
          </label>

          <label class="v2-field">
            <span>Tipo</span>
            <select v-model="form.type" required>
              <option value="corrente">Conta Corrente</option>
              <option value="poupanca">Poupança / Reserva</option>
              <option value="carteira">Carteira / Dinheiro</option>
              <option value="investimento">Corretora / Investimento</option>
              <option value="credito">Cartão de Crédito</option>
            </select>
          </label>

          <label class="v2-field">
            <span>Saldo Inicial (R$)</span>
            <input v-model.number="form.initialBalance" type="number" step="0.01" />
          </label>

          <label class="v2-field">
            <span>Cor de identificação</span>
            <div style="display:flex;align-items:center;gap:0.65rem">
              <input v-model="form.color" type="color" style="width:44px;height:36px;border:0;border-radius:8px;cursor:pointer" />
              <span class="v2-mono" style="font-size:0.82rem;color:var(--v2-text-3)">{{ form.color }}</span>
            </div>
          </label>
        </form>

        <footer class="v2-drawer-foot">
          <button class="v2-btn" type="button" @click="closeDrawer">Cancelar</button>
          <button class="v2-btn primary" type="submit" form="account-drawer-form">
            <AppIcon name="check" :size="15" />
            <span>{{ editingId ? 'Atualizar' : 'Salvar Conta' }}</span>
          </button>
        </footer>
      </section>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, inject } from 'vue'
import { useRouter } from 'vue-router'
import { useDataStore } from '../stores/data.js'
import { useAppStore } from '../stores/app.js'
import AppIcon from '../components/AppIcon.vue'
import { formatCurrency, getAccountBalance } from '../helpers.js'

const router = useRouter()
const data = useDataStore()
const app = useAppStore()
const confirm = inject('confirm')

const drawerOpen = ref(false)
const form = ref({ name: '', type: 'corrente', initialBalance: 0, color: '#4F46E5' })
const editingId = computed(() => data.editingAccountId)

const typeLabels = {
  corrente: 'Conta Corrente',
  poupanca: 'Poupança',
  carteira: 'Carteira',
  investimento: 'Corretora',
  credito: 'Cartão de Crédito',
}

function accountTypeLabel(type) { return typeLabels[type] || type }

const sortedAccounts = computed(() => [...data.accounts].sort((a, b) => a.name.localeCompare(b.name, 'pt-BR')))
const bankAccounts = computed(() => sortedAccounts.value.filter(a => ['corrente', 'poupanca', 'carteira'].includes(a.type)))
const investAccounts = computed(() => sortedAccounts.value.filter(a => a.type === 'investimento'))
const nonCreditAccounts = computed(() => sortedAccounts.value.filter(a => a.type !== 'credito'))
const creditCards = computed(() => sortedAccounts.value.filter(a => a.type === 'credito'))

function getBalance(id) { return getAccountBalance(id, data.accounts, data.transactions) }
function accountCsvSource(accountId) { return data.getAccountCsvSource(accountId) }

const totals = computed(() => ({
  liquid: bankAccounts.value.reduce((s, a) => s + getBalance(a.id), 0),
  credit: creditCards.value.reduce((s, a) => s + getBalance(a.id), 0),
  investment: investAccounts.value.reduce((s, a) => s + getBalance(a.id), 0),
}))

function countMonthTransactions(accId) {
  return data.monthlyTransactions(app.currentMonth).filter(t => t.accountId === accId).length
}

function hexTint(hex) {
  const c = String(hex || '#4F46E5').replace('#', '')
  if (c.length !== 6) return 'var(--v2-primary-soft)'
  const r = parseInt(c.slice(0, 2), 16)
  const g = parseInt(c.slice(2, 4), 16)
  const b = parseInt(c.slice(4, 6), 16)
  return `rgba(${r}, ${g}, ${b}, 0.14)`
}

function creditCardGradient(hex) {
  const base = hex || '#312E81'
  return {
    background: `linear-gradient(135deg, ${base} 0%, #0F172A 100%)`,
  }
}

function openNewDrawer(defaultType = 'corrente') {
  data.editingAccountId = null
  form.value = { name: '', type: defaultType, initialBalance: 0, color: defaultType === 'credito' ? '#5B21B6' : '#4F46E5' }
  drawerOpen.value = true
}

function closeDrawer() {
  drawerOpen.value = false
  data.editingAccountId = null
}

function handleSubmit() {
  data.saveAccount({ ...form.value }).then(ok => { if (ok) closeDrawer() })
}

function editAccount(acc) {
  data.editingAccountId = acc.id
  form.value = {
    name: acc.name,
    type: acc.type || 'corrente',
    initialBalance: acc.initialBalance || 0,
    color: acc.color || '#4F46E5',
  }
  drawerOpen.value = true
}

async function confirmDeleteAccount(acc) {
  const ok = await confirm({
    title: 'Excluir conta',
    message: `Excluir a conta "${acc.name}"?`,
    confirmLabel: 'Excluir',
    tone: 'danger',
  })
  if (!ok) return
  data.deleteAccount(acc.id)
}

async function unlinkAccountSource(acc) {
  const source = accountCsvSource(acc.id)
  if (!source) return
  const ok = await confirm({
    title: 'Desvincular origem CSV',
    message: `Remover o vínculo "${source.label}" da conta "${acc.name}"?`,
    confirmLabel: 'Desvincular',
    tone: 'danger',
  })
  if (!ok) return
  data.clearAccountCsvSource(acc.id)
  app.showMessage(`Origem CSV desvinculada da conta "${acc.name}".`, 'success')
}
</script>

<style scoped>
.v2-accounts-page {
  display: flex;
  flex-direction: column;
  gap: 1.15rem;
}
.v2-section-kicker {
  font-size: 0.72rem;
  font-weight: 800;
  letter-spacing: 0.07em;
  color: var(--v2-text-3);
}
.v2-bank-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(275px, 1fr));
  gap: 1rem;
}
.v2-bank-card {
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
}
.v2-bank-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.v2-bank-icon {
  width: 38px;
  height: 38px;
  border-radius: 10px;
  display: grid;
  place-items: center;
}
.v2-bank-name {
  margin: 0.15rem 0 0;
  font-size: 1rem;
  font-weight: 800;
  color: var(--v2-text);
}
.v2-bank-balance {
  font-size: 1.45rem;
  font-weight: 800;
  color: var(--v2-text);
}
.v2-bank-csv {
  margin: 0;
  display: flex;
  align-items: center;
  gap: 0.35rem;
  font-size: 0.76rem;
  color: var(--v2-text-3);
}
.v2-bank-actions {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  margin-top: 0.35rem;
  flex-wrap: wrap;
}

.v2-cc-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(310px, 1fr));
  gap: 1rem;
}
.v2-cc-card {
  border-radius: 18px;
  padding: 1.35rem;
  color: #FFFFFF;
  display: flex;
  flex-direction: column;
  gap: 1.1rem;
  box-shadow: var(--v2-shadow-md);
}
.v2-cc-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.v2-cc-name { font-size: 1.02rem; font-weight: 800; }
.v2-cc-mid { display: flex; flex-direction: column; gap: 0.25rem; }
.v2-cc-label { font-size: 0.68rem; letter-spacing: 0.08em; opacity: 0.72; font-weight: 700; }
.v2-cc-balance { font-size: 1.6rem; font-weight: 800; }
.v2-cc-meta { font-size: 0.76rem; opacity: 0.78; }
.v2-cc-actions {
  display: flex;
  gap: 0.45rem;
  flex-wrap: wrap;
}
.v2-cc-btn {
  border: 1px solid rgba(255, 255, 255, 0.22);
  background: rgba(255, 255, 255, 0.12);
  color: #fff;
  border-radius: 8px;
  padding: 0.32rem 0.65rem;
  font-size: 0.76rem;
  font-weight: 600;
  cursor: pointer;
}
.v2-cc-btn:hover { background: rgba(255, 255, 255, 0.22); }
.v2-cc-btn.danger:hover { background: rgba(239, 68, 68, 0.85); border-color: transparent; }

.v2-empty-accounts {
  text-align: center;
  padding: 2.5rem 1.25rem;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.5rem;
}
.v2-empty-accounts h3 { margin: 0; font-size: 1rem; color: var(--v2-text); }
.v2-empty-accounts p { margin: 0 0 0.5rem; font-size: 0.85rem; color: var(--v2-text-3); max-width: 420px; }

.v2-field { display: flex; flex-direction: column; gap: 0.3rem; }
.v2-field > span { font-size: 0.78rem; font-weight: 700; color: var(--v2-text-2); }
</style>
