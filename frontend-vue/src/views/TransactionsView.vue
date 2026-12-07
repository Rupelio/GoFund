<template>
  <div class="v2-tx-page">
    <!-- Filter & Search Bar -->
    <section class="v2-card v2-tx-toolbar">
      <div class="v2-tx-toolbar-top">
        <div class="v2-search-box">
          <AppIcon name="search" :size="16" class="v2-search-ic" />
          <input
            v-model="data.searchQuery"
            class="v2-search-input"
            type="search"
            placeholder="Buscar por descrição, categoria ou método... (/)"
            aria-label="Buscar movimentações"
          />
        </div>
        <button class="v2-btn primary" type="button" @click="openNewDrawer">
          <AppIcon name="plus" :size="16" />
          <span>Novo Lançamento</span>
        </button>
      </div>

      <div class="v2-tx-pills-row">
        <div class="v2-pill-scroll" role="group" aria-label="Filtros rápidos">
          <button type="button" class="v2-filter-pill" :class="{ active: activeQuickPill === 'all' }" @click="applyQuickPill('all')">
            Todos ({{ monthlyTotalCount }})
          </button>
          <button type="button" class="v2-filter-pill" :class="{ active: activeQuickPill === 'receita' }" @click="applyQuickPill('receita')">
            Entradas
          </button>
          <button type="button" class="v2-filter-pill" :class="{ active: activeQuickPill === 'despesa' }" @click="applyQuickPill('despesa')">
            Saídas
          </button>
          <button type="button" class="v2-filter-pill" :class="{ active: activeQuickPill === 'credito' }" @click="applyQuickPill('credito')">
            Cartão de Crédito
          </button>
          <button type="button" class="v2-filter-pill" :class="{ active: activeQuickPill === 'installments' }" @click="applyQuickPill('installments')">
            Parcelados
          </button>
          <button type="button" class="v2-filter-pill" :class="{ active: activeQuickPill === 'investimento' }" @click="applyQuickPill('investimento')">
            Investimentos
          </button>
          <button type="button" class="v2-filter-pill" :class="{ active: activeQuickPill === 'transferencia' }" @click="applyQuickPill('transferencia')">
            Transferências
          </button>
        </div>

        <div class="v2-tx-selects">
          <select v-model="data.filterCategory" aria-label="Filtrar por categoria">
            <option value="todas">Todas categorias</option>
            <option v-for="cat in data.allCategoryNames" :key="cat" :value="cat">{{ cat }}</option>
          </select>
          <select v-model="data.filterMethod" aria-label="Filtrar por método">
            <option value="todos">Todos métodos</option>
            <option value="pix">PIX</option>
            <option value="debito">Débito</option>
            <option value="credito">Crédito</option>
            <option value="dinheiro">Dinheiro</option>
            <option value="boleto">Boleto</option>
            <option value="transferencia">Transferência</option>
            <option value="outros">Outros</option>
          </select>
        </div>
      </div>
    </section>

    <!-- Filtered Summary KPI Strip -->
    <section class="v2-kpi-grid">
      <article class="v2-kpi-card">
        <span class="v2-kpi-label">Entradas Filtradas</span>
        <strong class="v2-kpi-val v2-tone-green">+ {{ formatCurrency(filteredTotals.income) }}</strong>
      </article>
      <article class="v2-kpi-card">
        <span class="v2-kpi-label">Saídas Filtradas</span>
        <strong class="v2-kpi-val v2-tone-red">- {{ formatCurrency(filteredTotals.expense) }}</strong>
      </article>
      <article class="v2-kpi-card">
        <span class="v2-kpi-label">Investimentos</span>
        <strong class="v2-kpi-val v2-tone-primary">{{ formatCurrency(filteredTotals.investment) }}</strong>
      </article>
      <article class="v2-kpi-card">
        <span class="v2-kpi-label">Lançamentos</span>
        <strong class="v2-kpi-val">{{ data.filteredTransactions.length }}</strong>
        <span class="v2-kpi-sub">Página {{ data.tablePage }} de {{ totalPages }}</span>
      </article>
    </section>

    <!-- Daily Grouped Statement Card -->
    <section class="v2-card">
      <div v-if="groupedPageTransactions.length" class="v2-days-stack">
        <div v-for="group in groupedPageTransactions" :key="group.date" class="v2-day-group">
          <div class="v2-day-header">
            <span>{{ group.label }}</span>
            <span class="v2-mono">{{ group.items.length }} {{ group.items.length === 1 ? 'lançamento' : 'lançamentos' }}</span>
          </div>

          <div
            v-for="t in group.items"
            :key="t.id + (t.isVirtual ? '-v' : '')"
            class="v2-tx-row"
            :class="{ 'is-credit': t.method === 'credito' }"
          >
            <div class="v2-tx-icon" :class="t.type">
              <AppIcon :name="getCategoryIconName(t.category)" :size="17" />
            </div>

            <div class="v2-tx-main">
              <p class="v2-tx-title">{{ t.description }}</p>
              <div class="v2-tx-meta">
                <span>{{ getMethodLabel(t.method) }}</span>
                <span>•</span>
                <span>{{ t.category }}</span>
                <span v-if="accountName(t.accountId)">• {{ accountName(t.accountId) }}</span>
                <span v-if="t.method === 'credito'" class="v2-badge primary">Próx. fatura</span>
                <span v-if="t.recurrence === 'monthly'" class="v2-badge">Mensal</span>
                <span v-if="t.installments > 1" class="v2-badge">{{ t.installmentNumber || 1 }}/{{ t.installments }}</span>
              </div>
            </div>

            <div class="v2-tx-right">
              <span class="v2-tx-amount" :class="valueTone(t)">
                {{ valueSign(t) }} {{ formatCurrency(t.amount) }}
              </span>
              <div class="v2-tx-actions">
                <button
                  v-if="t.isVirtual"
                  class="v2-btn sm"
                  type="button"
                  @click="editTransaction({ ...t, id: t.originalId || t.id })"
                >
                  Ver original
                </button>
                <template v-else>
                  <button class="v2-icon-btn" type="button" title="Editar" aria-label="Editar lançamento" @click="editTransaction(t)">
                    <AppIcon name="edit" :size="15" />
                  </button>
                  <button class="v2-icon-btn" type="button" title="Excluir" aria-label="Excluir lançamento" @click="confirmDelete(t)">
                    <AppIcon name="trash" :size="15" />
                  </button>
                </template>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Empty State -->
      <div v-else class="v2-empty-state">
        <AppIcon name="arrows" :size="28" style="color:var(--v2-text-3)" />
        <h3>Nenhuma movimentação encontrada</h3>
        <p>Crie um lançamento no botão acima, pressione <kbd>N</kbd> ou importe um extrato CSV.</p>
        <button class="v2-btn primary sm" type="button" @click="openNewDrawer">
          <AppIcon name="plus" :size="14" />
          <span>Criar primeiro lançamento</span>
        </button>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="v2-pagination">
        <button class="v2-btn sm" type="button" :disabled="data.tablePage <= 1" @click="data.tablePage--">
          <AppIcon name="chevronLeft" :size="14" />
        </button>
        <template v-if="pagStart > 1">
          <button class="v2-btn sm" type="button" @click="data.tablePage = 1">1</button>
          <span class="v2-pag-dots">...</span>
        </template>
        <button
          v-for="p in pagRange"
          :key="p"
          class="v2-btn sm"
          :class="{ primary: p === data.tablePage }"
          type="button"
          @click="data.tablePage = p"
        >
          {{ p }}
        </button>
        <template v-if="pagEnd < totalPages">
          <span class="v2-pag-dots">...</span>
          <button class="v2-btn sm" type="button" @click="data.tablePage = totalPages">{{ totalPages }}</button>
        </template>
        <button class="v2-btn sm" type="button" :disabled="data.tablePage >= totalPages" @click="data.tablePage++">
          <AppIcon name="chevronRight" :size="14" />
        </button>
      </div>
    </section>

    <!-- Slide-Over Drawer: Novo / Editar Lançamento -->
    <Teleport to="body">
      <div v-if="drawerOpen" class="v2-drawer-backdrop" @click.self="closeDrawer">
      <section class="v2-drawer" role="dialog" aria-modal="true" :aria-label="editingId ? 'Editar Lançamento' : 'Novo Lançamento'">
        <header class="v2-drawer-head">
          <h3>{{ editingId ? 'Editar Lançamento' : 'Novo Lançamento' }}</h3>
          <button class="v2-icon-btn" type="button" aria-label="Fechar" @click="closeDrawer">
            <AppIcon name="x" :size="16" />
          </button>
        </header>

        <form id="tx-drawer-form" class="v2-drawer-body" @submit.prevent="handleSubmit">
          <!-- Type Segmented Control -->
          <div class="v2-type-seg" role="group" aria-label="Tipo de lançamento">
            <button type="button" :class="{ 'is-active': form.type === 'despesa', red: form.type === 'despesa' }" @click="form.type = 'despesa'">Despesa</button>
            <button type="button" :class="{ 'is-active': form.type === 'receita', green: form.type === 'receita' }" @click="form.type = 'receita'">Receita</button>
            <button type="button" :class="{ 'is-active': form.type === 'investimento', primary: form.type === 'investimento' }" @click="form.type = 'investimento'">Invest.</button>
            <button type="button" :class="{ 'is-active': form.type === 'transferencia' }" @click="form.type = 'transferencia'">Transf.</button>
          </div>

          <label class="v2-field">
            <span>Descrição</span>
            <input ref="descriptionInput" v-model="form.description" type="text" placeholder="Ex: Supermercado, Salário..." maxlength="80" required />
          </label>

          <div class="v2-field-row">
            <label class="v2-field">
              <span>{{ recurrenceMode === 'installments' ? 'Valor da parcela (R$)' : 'Valor (R$)' }}</span>
              <input v-model.number="form.amount" type="number" min="0.01" step="0.01" placeholder="0,00" required />
            </label>
            <label class="v2-field">
              <span>Data</span>
              <input v-model="form.date" type="date" required />
            </label>
          </div>

          <label class="v2-field">
            <span>Categoria</span>
            <div style="display:flex;gap:0.45rem">
              <select v-model="form.category" required style="flex:1">
                <option v-for="cat in categoryOptions" :key="cat" :value="cat">{{ cat }}</option>
              </select>
              <button class="v2-icon-btn" type="button" title="Nova categoria" @click="showQuickCategory = true">
                <AppIcon name="plus" :size="16" />
              </button>
            </div>
          </label>

          <div class="v2-field-row">
            <label class="v2-field">
              <span>Método</span>
              <select v-model="form.method" required>
                <option value="pix">PIX</option>
                <option value="debito">Débito</option>
                <option value="credito">Crédito</option>
                <option value="boleto">Boleto</option>
                <option value="dinheiro">Dinheiro</option>
                <option value="transferencia">Transferência</option>
                <option value="outros">Outros</option>
              </select>
            </label>
            <label class="v2-field">
              <span>Conta / Cartão</span>
              <select v-model="form.accountId">
                <option value="">Sem conta</option>
                <option v-for="acc in data.accounts" :key="acc.id" :value="acc.id">{{ acc.name }}</option>
              </select>
            </label>
          </div>

          <template v-if="showTransferFields">
            <div class="v2-field-row">
              <label class="v2-field">
                <span>Direção</span>
                <select v-model="form.transferDirection">
                  <option value="">Não informado</option>
                  <option value="out">Saída</option>
                  <option value="in">Entrada</option>
                </select>
              </label>
              <label class="v2-field">
                <span>Contraparte</span>
                <input v-model="form.transferCounterparty" type="text" maxlength="120" placeholder="Ex: Nubank / Banco Inter" />
              </label>
            </div>
            <div class="v2-field-row">
              <label class="v2-field">
                <span>Conta origem</span>
                <select v-model="form.transferFromAccountId">
                  <option value="">Não vincular</option>
                  <option v-for="acc in data.accounts" :key="`from-${acc.id}`" :value="acc.id">{{ acc.name }}</option>
                </select>
              </label>
              <label class="v2-field">
                <span>Conta destino</span>
                <select v-model="form.transferToAccountId">
                  <option value="">Não vincular</option>
                  <option v-for="acc in data.accounts" :key="`to-${acc.id}`" :value="acc.id">{{ acc.name }}</option>
                </select>
              </label>
            </div>
          </template>

          <div class="v2-field-row">
            <label class="v2-field">
              <span>Frequência</span>
              <select v-model="recurrenceMode">
                <option value="none">Única</option>
                <option value="monthly">Recorrente Mensal</option>
                <option value="installments">Parcelado</option>
              </select>
            </label>
            <label v-if="recurrenceMode === 'installments'" class="v2-field">
              <span>Nº de Parcelas</span>
              <input v-model.number="form.installments" type="number" min="2" max="48" placeholder="12" />
            </label>
            <label v-if="recurrenceMode === 'monthly'" class="v2-field">
              <span>Data Fim (opcional)</span>
              <input v-model="form.recurrenceEnd" type="date" />
            </label>
          </div>

          <div v-if="recurrenceMode === 'installments' && form.amount > 0 && form.installments > 1" class="v2-installment-preview">
            Total da compra: <strong>{{ form.installments }}x de {{ formatCurrency(form.amount) }}</strong> =
            <strong class="v2-mono">{{ formatCurrency(form.amount * form.installments) }}</strong>
          </div>
        </form>

        <footer class="v2-drawer-foot">
          <button class="v2-btn" type="button" @click="closeDrawer">Cancelar</button>
          <button class="v2-btn primary" type="submit" form="tx-drawer-form">
            <AppIcon name="check" :size="15" />
            <span>{{ editingId ? 'Atualizar Lançamento' : 'Salvar Lançamento' }}</span>
          </button>
        </footer>
      </section>
      </div>
    </Teleport>

    <!-- Quick Category Dialog -->
    <Teleport to="body">
      <div v-if="showQuickCategory" class="dialog-backdrop" style="z-index:2100" @click.self="showQuickCategory = false">
      <section class="dialog-card" role="dialog" aria-modal="true">
        <header class="dialog-header">
          <h3>Nova Categoria</h3>
          <button class="dialog-close-btn" type="button" @click="showQuickCategory = false">&times;</button>
        </header>
        <div class="dialog-body">
          <form class="form-stack" @submit.prevent="createQuickCategory">
            <label class="v2-field">
              <span>Nome da categoria</span>
              <input v-model="quickCategoryName" type="text" maxlength="40" placeholder="Ex: Assinaturas" required />
            </label>
            <div class="row-actions" style="margin-top:0.5rem">
              <button class="v2-btn primary" type="submit">Criar Categoria</button>
            </div>
          </form>
        </div>
      </section>
      </div>
    </Teleport>

    <!-- Confirm Delete Dialog -->
    <Teleport to="body">
      <div v-if="confirmDeleteItem" class="dialog-backdrop" style="z-index:2100" @click.self="confirmDeleteItem = null">
      <section class="dialog-card" role="dialog" aria-modal="true">
        <header class="dialog-header">
          <h3>Confirmar exclusão</h3>
          <button class="dialog-close-btn" type="button" @click="confirmDeleteItem = null">&times;</button>
        </header>
        <div class="dialog-body">
          <p>Deseja excluir "<strong>{{ confirmDeleteItem.description }}</strong>" ({{ formatCurrency(confirmDeleteItem.amount) }})?</p>
        </div>
        <footer class="dialog-footer">
          <button class="v2-btn" type="button" @click="confirmDeleteItem = null">Cancelar</button>
          <button class="v2-btn danger" type="button" @click="doDelete">Excluir</button>
        </footer>
      </section>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, nextTick } from 'vue'
import { useDataStore } from '../stores/data.js'
import { useAppStore } from '../stores/app.js'
import AppIcon from '../components/AppIcon.vue'
import { getCategoryIconName } from '../utils/categoryIcons.js'
import {
  formatCurrency, getMethodLabel, getTodayDate,
  normalizeCategory, defaultCategoryTypes, normalizeString, normalizeTransferDirection,
  isInitialBalanceTransaction,
} from '../helpers.js'

const data = useDataStore()
const app = useAppStore()

const drawerOpen = ref(false)
const descriptionInput = ref(null)
const showQuickCategory = ref(false)
const quickCategoryName = ref('')
const confirmDeleteItem = ref(null)

const form = ref({
  description: '', amount: null, date: getTodayDate(), category: '',
  type: 'despesa', method: 'pix', accountId: '', installments: null, recurrenceEnd: '',
  transferDirection: '', transferCounterparty: '', transferFromAccountId: '', transferToAccountId: '',
})

const recurrenceMode = ref('none')
const editingId = computed(() => data.editingTransactionId)

const monthlyTotalCount = computed(() => data.monthlyTransactions(app.currentMonth).length)

const activeQuickPill = computed(() => {
  if (data.filterMethod === 'credito' && data.filterType === 'todos' && data.filterRecurrence === 'todos') return 'credito'
  if (data.filterRecurrence === 'installments' && data.filterType === 'todos' && data.filterMethod === 'todos') return 'installments'
  if (data.filterMethod === 'todos' && data.filterRecurrence === 'todos') {
    return data.filterType === 'todos' ? 'all' : data.filterType
  }
  return ''
})

function applyQuickPill(pill) {
  data.tablePage = 1
  if (pill === 'all') {
    data.filterType = 'todos'
    data.filterMethod = 'todos'
    data.filterRecurrence = 'todos'
  } else if (pill === 'credito') {
    data.filterType = 'todos'
    data.filterMethod = 'credito'
    data.filterRecurrence = 'todos'
  } else if (pill === 'installments') {
    data.filterType = 'todos'
    data.filterMethod = 'todos'
    data.filterRecurrence = 'installments'
  } else {
    data.filterType = pill
    data.filterMethod = 'todos'
    data.filterRecurrence = 'todos'
  }
}

const categoryOptions = computed(() => {
  const cats = new Set(data.allCategoryNames)
  if (form.value.category && !cats.has(form.value.category)) cats.add(form.value.category)
  return [...cats].sort((a, b) => a.localeCompare(b, 'pt-BR'))
})

const totalPages = computed(() => Math.max(1, Math.ceil(data.filteredTransactions.length / data.tablePageSize)))
const showTransferFields = computed(() => {
  const category = normalizeString(form.value.category).toLowerCase()
  return form.value.type === 'transferencia' || category === 'transferência' || category === 'transferencia'
})

const paginatedTransactions = computed(() => {
  const start = (data.tablePage - 1) * data.tablePageSize
  return data.filteredTransactions.slice(start, start + data.tablePageSize)
})

function formatDayHeading(dateStr) {
  const today = getTodayDate()
  const [ty, tm, td] = today.split('-').map(Number)
  const yestDate = new Date(ty, tm - 1, td - 1)
  const yesterday = `${yestDate.getFullYear()}-${String(yestDate.getMonth() + 1).padStart(2, '0')}-${String(yestDate.getDate()).padStart(2, '0')}`
  const [y, m, d] = String(dateStr || '').split('-').map(Number)
  if (!y || !m || !d) return dateStr || 'SEM DATA'
  const dt = new Date(y, m - 1, d)
  const shortLabel = dt.toLocaleDateString('pt-BR', { day: '2-digit', month: 'short' }).replace('.', '').toUpperCase()
  if (dateStr === today) return `HOJE • ${shortLabel}`
  if (dateStr === yesterday) return `ONTEM • ${shortLabel}`
  return shortLabel
}

const groupedPageTransactions = computed(() => {
  const map = new Map()
  for (const t of paginatedTransactions.value) {
    const key = t.date || 'sem-data'
    if (!map.has(key)) map.set(key, { date: key, label: formatDayHeading(key), items: [] })
    map.get(key).items.push(t)
  }
  return [...map.values()]
})

const filteredTotals = computed(() => {
  const items = data.filteredTransactions
  return {
    income: items.filter(t => t.type === 'receita' && !isInitialBalanceTransaction(t)).reduce((s, t) => s + t.amount, 0),
    expense: items.filter(t => t.type === 'despesa').reduce((s, t) => s + t.amount, 0),
    investment: items.filter(t => t.type === 'investimento').reduce((s, t) => s + t.amount, 0),
  }
})

function accountName(id) {
  if (!id) return ''
  return data.accounts.find(a => a.id === id)?.name || ''
}

function valueTone(t) {
  if (t.type === 'receita') return 'v2-tone-green'
  if (t.type === 'despesa') return 'v2-tone-red'
  if (t.type === 'investimento') return 'v2-tone-primary'
  return ''
}
function valueSign(t) { return t.type === 'receita' ? '+' : '-' }

const maxPagBtns = 7
const pagStart = computed(() => {
  let s = Math.max(1, data.tablePage - Math.floor(maxPagBtns / 2))
  const e = Math.min(totalPages.value, s + maxPagBtns - 1)
  if (e - s + 1 < maxPagBtns) s = Math.max(1, e - maxPagBtns + 1)
  return s
})
const pagEnd = computed(() => Math.min(totalPages.value, pagStart.value + maxPagBtns - 1))
const pagRange = computed(() => {
  const r = []
  for (let i = pagStart.value; i <= pagEnd.value; i++) r.push(i)
  return r
})

function getDefaultCategory() {
  const opts = categoryOptions.value
  if (!opts.length) return ''
  const preferred = opts.find(c => c.toLowerCase() === 'alimentação')
  if (preferred) return preferred
  return opts.find(c => defaultCategoryTypes[c.toLowerCase()] === 'despesa') || opts[0]
}

function resetForm() {
  form.value = {
    description: '', amount: null, date: getTodayDate(), category: getDefaultCategory(), type: 'despesa', method: 'pix', accountId: '',
    installments: null, recurrenceEnd: '', transferDirection: '', transferCounterparty: '', transferFromAccountId: '', transferToAccountId: '',
  }
  recurrenceMode.value = 'none'
  data.editingTransactionId = null
}

function openNewDrawer() {
  resetForm()
  drawerOpen.value = true
  nextTick(() => descriptionInput.value?.focus())
}

function closeDrawer() {
  drawerOpen.value = false
  resetForm()
}

function handleSubmit() {
  const direction = normalizeTransferDirection(form.value.transferDirection)
  const payload = {
    description: form.value.description, amount: form.value.amount, date: form.value.date,
    category: normalizeCategory(form.value.category), type: form.value.type, method: form.value.method,
    accountId: form.value.accountId || undefined,
    recurrence: recurrenceMode.value === 'installments' ? 'none' : recurrenceMode.value,
    recurrenceEnd: recurrenceMode.value === 'monthly' ? form.value.recurrenceEnd : '',
    installments: recurrenceMode.value === 'installments' ? (form.value.installments || 0) : 0,
  }
  if (showTransferFields.value) {
    payload.transferDirection = direction || undefined
    payload.transferCounterparty = normalizeString(form.value.transferCounterparty) || undefined
    payload.transferFromAccountId = normalizeString(form.value.transferFromAccountId) || undefined
    payload.transferToAccountId = normalizeString(form.value.transferToAccountId) || undefined
    if (!payload.transferFromAccountId && !payload.transferToAccountId && payload.accountId) {
      if (direction === 'out') payload.transferFromAccountId = payload.accountId
      if (direction === 'in') payload.transferToAccountId = payload.accountId
    }
  }
  data.saveTransaction(payload).then(ok => {
    if (ok) closeDrawer()
  })
}

function editTransaction(t) {
  data.editingTransactionId = t.id
  form.value = {
    description: t.description, amount: t.amount, date: t.date, category: t.category, type: t.type, method: t.method,
    accountId: t.accountId || '', installments: t.installments || null, recurrenceEnd: t.recurrenceEnd || '',
    transferDirection: normalizeTransferDirection(t.transferDirection) || '',
    transferCounterparty: t.transferCounterparty || '',
    transferFromAccountId: t.transferFromAccountId || '',
    transferToAccountId: t.transferToAccountId || '',
  }
  if (t.installments > 1) recurrenceMode.value = 'installments'
  else if (t.recurrence === 'monthly') recurrenceMode.value = 'monthly'
  else recurrenceMode.value = 'none'
  drawerOpen.value = true
  nextTick(() => descriptionInput.value?.focus())
}

function confirmDelete(t) { confirmDeleteItem.value = t }
function doDelete() { data.deleteTransaction(confirmDeleteItem.value.id); confirmDeleteItem.value = null }

async function createQuickCategory() {
  if (!quickCategoryName.value.trim()) return
  const cat = normalizeCategory(quickCategoryName.value)
  await data.saveCategory({ name: cat, type: 'todas', icon: getCategoryIconName(cat) })
  form.value.category = cat
  quickCategoryName.value = ''
  showQuickCategory.value = false
}

// Open drawer when global "+ Novo Lançamento" CTA or shortcut N fires
watch(() => app.newTransactionSignal, () => {
  if (app.consumeNewTransaction()) {
    openNewDrawer()
  }
})

onMounted(() => {
  if (!form.value.category && categoryOptions.value.length) form.value.category = getDefaultCategory()
  if (app.consumeNewTransaction()) {
    openNewDrawer()
  }
})

watch(categoryOptions, (opts) => {
  if (!form.value.category && opts.length) form.value.category = getDefaultCategory()
})

watch(() => form.value.category, (newCat) => {
  if (!newCat || editingId.value) return
  const catLower = newCat.toLowerCase()
  if (catLower === 'assinaturas') recurrenceMode.value = 'monthly'
  else if (recurrenceMode.value === 'monthly' && catLower !== 'assinaturas') recurrenceMode.value = 'none'
  const matchingCat = data.categories.find(c => c.name.toLowerCase() === catLower)
  if (matchingCat && matchingCat.type && matchingCat.type !== 'todas') {
    form.value.type = matchingCat.type
  } else if (defaultCategoryTypes[catLower] && defaultCategoryTypes[catLower] !== 'todas') {
    form.value.type = defaultCategoryTypes[catLower]
  }
})

watch(showTransferFields, (enabled) => {
  if (enabled) return
  form.value.transferDirection = ''
  form.value.transferCounterparty = ''
  form.value.transferFromAccountId = ''
  form.value.transferToAccountId = ''
})
</script>

<style scoped>
.v2-tx-page {
  display: flex;
  flex-direction: column;
  gap: 1.1rem;
}
.v2-tx-toolbar {
  display: flex;
  flex-direction: column;
  gap: 0.85rem;
}
.v2-tx-toolbar-top {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  flex-wrap: wrap;
}
.v2-search-box {
  position: relative;
  flex: 1;
  min-width: 220px;
}
.v2-search-ic {
  position: absolute;
  left: 0.75rem;
  top: 50%;
  transform: translateY(-50%);
  color: var(--v2-text-3);
  pointer-events: none;
}
.v2-search-box input {
  width: 100%;
  padding-left: 2.35rem !important;
}
.v2-tx-pills-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  flex-wrap: wrap;
}
.v2-pill-scroll {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  flex-wrap: wrap;
}
.v2-filter-pill {
  height: 31px;
  padding: 0 0.75rem;
  border-radius: 999px;
  border: 1px solid var(--v2-border);
  background: var(--v2-surface-2);
  color: var(--v2-text-2);
  font-family: inherit;
  font-size: 0.78rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.14s ease;
}
.v2-filter-pill:hover { border-color: var(--v2-border-strong); color: var(--v2-text); }
.v2-filter-pill.active {
  background: var(--v2-primary);
  border-color: var(--v2-primary);
  color: #fff;
}
.v2-tx-selects {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-wrap: nowrap;
}
.v2-tx-selects select {
  width: auto !important;
  min-width: 155px;
  height: 36px !important;
  font-size: 0.8rem !important;
  padding: 0.35rem 2.1rem 0.35rem 0.65rem !important;
}
@media (max-width: 640px) {
  .v2-tx-selects {
    width: 100%;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .v2-tx-selects select {
    width: 100% !important;
    min-width: 0;
  }
}
.v2-days-stack {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}
.v2-tx-row.is-credit {
  border-left: 3px solid var(--v2-primary);
}
.v2-empty-state {
  text-align: center;
  padding: 2.25rem 1rem;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.45rem;
}
.v2-empty-state h3 { margin: 0; font-size: 1rem; color: var(--v2-text); }
.v2-empty-state p { margin: 0 0 0.5rem; font-size: 0.85rem; color: var(--v2-text-3); }
.v2-pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.35rem;
  margin-top: 1.25rem;
  flex-wrap: wrap;
}
.v2-pag-dots { color: var(--v2-text-3); padding: 0 0.25rem; }

.v2-type-seg {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 4px;
  padding: 4px;
  border-radius: 11px;
  background: var(--v2-surface-2);
  border: 1px solid var(--v2-border);
}
.v2-type-seg button {
  border: 0;
  background: transparent;
  color: var(--v2-text-2);
  font-family: inherit;
  font-size: 0.8rem;
  font-weight: 700;
  height: 34px;
  border-radius: 8px;
  cursor: pointer;
}
.v2-type-seg button.is-active { background: var(--v2-text); color: var(--v2-surface); }
.v2-type-seg button.is-active.red { background: var(--v2-red); color: #fff; }
.v2-type-seg button.is-active.green { background: var(--v2-green); color: #fff; }
.v2-type-seg button.is-active.primary { background: var(--v2-primary); color: #fff; }

.v2-field {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
}
.v2-field > span {
  font-size: 0.78rem;
  font-weight: 700;
  color: var(--v2-text-2);
}
.v2-field-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.75rem;
}
.v2-installment-preview {
  padding: 0.65rem 0.85rem;
  border-radius: 10px;
  background: var(--v2-primary-soft);
  color: var(--v2-primary);
  font-size: 0.82rem;
}
</style>
