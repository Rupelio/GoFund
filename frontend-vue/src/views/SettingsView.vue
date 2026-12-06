<template>
  <div>
    <section class="panel-grid">
      <!-- Password Change — exact legacy HTML (line 243-245) -->
      <article class="panel"><header class="panel-head"><h2>Segurança</h2></header>
        <form class="form-stack" @submit.prevent="handleChangePassword">
          <label>Senha Atual<input v-model="pw.current" type="password" required minlength="8" autocomplete="current-password"/></label>
          <label>Nova Senha<input v-model="pw.newPw" type="password" required minlength="8" autocomplete="new-password"/></label>
          <label>Confirmar<input v-model="pw.confirm" type="password" required minlength="8" autocomplete="new-password"/></label>
          <div class="row-actions"><button class="btn primary" type="submit">Alterar Senha</button></div>
        </form>
      </article>

      <!-- Categories — exact legacy HTML (line 246-249) + renderCategories() output -->
      <article class="panel"><header class="panel-head"><h2>KPIs</h2></header>
        <div class="kpi-tools">
          <div class="info-banner kpi-info">
            <p><strong><i class="fa-solid fa-chart-line"></i> Impacto das transferências nos KPIs</strong></p>
            <p>Desligado: modo CSV real (entrada/saída exatamente como no extrato).</p>
            <p>Ligado: transferências internas pareadas deixam de inflar receita/despesa.</p>
          </div>
          <label class="banner-dont-show kpi-toggle">
            <input v-model="neutralizeInternalTransfersInKpis" type="checkbox" />
            <span>Neutralizar transferências internas entre contas próprias nos KPIs</span>
          </label>
          <div class="row-actions">
            <button class="btn ghost tiny" type="button" :disabled="pairingTransfers" @click="handlePairOldTransfers">
              <i class="fa-solid fa-shuffle"></i>
              {{ pairingTransfers ? 'Pareando...' : 'Parear transferências antigas' }}
            </button>
          </div>
        </div>
      </article>

      <article class="panel"><header class="panel-head"><h2>Categorias</h2></header>
        <form class="form-stack" @submit.prevent="handleCategorySubmit">
          <div class="row-2">
            <label>Nome<input v-model="catForm.name" type="text" placeholder="Ex: Alimentação" maxlength="40" required/></label>
            <label>Tipo
              <select v-model="catForm.type" required>
                <option value="todas">Todas</option>
                <option value="receita">Receita</option>
                <option value="despesa">Despesa</option>
                <option value="investimento">Investimento</option>
              </select>
            </label>
          </div>
          <label>Ícone<input v-model="catForm.icon" type="text" placeholder="📁" maxlength="4"/></label>
          <div class="row-actions">
            <button class="btn primary" type="submit">{{ editingCatId ? 'Atualizar' : 'Criar Categoria' }}</button>
            <button v-if="editingCatId" class="btn ghost" type="button" @click="cancelCatEdit">Cancelar</button>
          </div>
        </form>
        <div class="stack-list" style="margin-top:1.25rem">
          <!-- Empty state — exact legacy (line 1546) -->
          <template v-if="!allCategories.length">
            <div class="info-banner">
              <p><strong><i class="fa-solid fa-tags"></i> Categorias Personalizadas</strong></p>
              <p>Crie categorias personalizadas para organizar suas movimentações. O sistema já possui categorias padrão, mas você pode adicionar as suas.</p>
            </div>
            <p class="empty-state">Nenhuma categoria personalizada. Use o formulário acima para criar novas categorias.</p>
          </template>
          <!-- Categories grid — exact legacy renderCategories() output (lines 1550-1566) -->
          <div v-else class="categories-grid">
            <div v-for="c in allCategories" :key="c.name" class="category-chip" :class="{ 'cat-readonly': !c.isCustom }">
              <span class="cat-icon">{{ c.icon || '' }}</span>
              <div class="cat-info">
                <div class="cat-name">{{ c.name }}</div>
                <div class="cat-type">{{ typeLabels[c.type] || c.type }}</div>
              </div>
              <div v-if="c.isCustom" class="cat-actions">
                <button class="mini-btn" type="button" @click="editCategory(c)">Editar</button>
                <button class="mini-btn" type="button" @click="deleteCategory(c)">Excluir</button>
              </div>
            </div>
          </div>
        </div>
      </article>

      <!-- App Mobile (PWA) -->
      <article id="instalar-app" class="panel">
        <header class="panel-head"><h2>Aplicativo no Celular (PWA)</h2></header>
        <div class="kpi-tools">
          <div class="info-banner kpi-info">
            <p><strong><i class="fa-solid fa-mobile-screen-button"></i> Instale o GoFund na tela inicial do celular</strong></p>
            <p v-if="isStandalone">Você já está usando o GoFund em modo aplicativo instalado.</p>
            <template v-else>
              <p><strong>No Android (Chrome):</strong> clique no botão abaixo ou abra o menu <strong>⋮</strong> do navegador e toque em <strong>"Instalar aplicativo"</strong> / <strong>"Adicionar à tela inicial"</strong>.</p>
              <p><strong>No iPhone (Safari):</strong> abra o site no Safari, toque em <strong>Compartilhar</strong> (<i class="fa-solid fa-arrow-up-from-bracket"></i>) na barra inferior e escolha <strong>"Adicionar à Tela de Início"</strong>.</p>
            </template>
          </div>
          <div v-if="!isStandalone" class="row-actions">
            <button
              v-if="canPromptInstall"
              class="btn primary tiny"
              type="button"
              @click="handlePwaInstall"
            >
              <i class="fa-solid fa-download"></i> Instalar App Agora
            </button>
            <span v-else class="pwa-hint-text">
              Abra o site no Chrome (Android) ou Safari (iPhone) pelo endereço HTTPS para instalar na tela inicial.
            </span>
          </div>
        </div>
      </article>

      <!-- Shortcuts — exact legacy HTML (line 250-252) -->
      <article class="panel"><header class="panel-head"><h2>Atalhos</h2></header>
        <div class="shortcut-list">
          <div class="shortcut-row"><kbd>N</kbd><span>Nova transação</span></div>
          <div class="shortcut-row"><kbd>G</kbd><span>Abrir/fechar Assistente IA</span></div>
          <div class="shortcut-row"><kbd>←</kbd><span>Mês anterior</span></div>
          <div class="shortcut-row"><kbd>→</kbd><span>Próximo mês</span></div>
          <div class="shortcut-row"><kbd>/</kbd><span>Buscar</span></div>
          <div class="shortcut-row"><kbd>Esc</kbd><span>Cancelar</span></div>
          <div class="shortcut-row"><kbd>1–0</kbd><span>Navegar páginas</span></div>
        </div>
      </article>

      <!-- Danger Zone (moved out of global topbar to prevent accidental taps on mobile) -->
      <article class="panel danger-zone-panel">
        <header class="panel-head"><h2>Zona de Perigo</h2></header>
        <div class="kpi-tools">
          <div class="info-banner kpi-info">
            <p><strong><i class="fa-solid fa-triangle-exclamation" style="color:var(--danger)"></i> Apagar todas as movimentações</strong></p>
            <p>Remove permanentemente todas as {{ data.transactions.length }} movimentação(ões) cadastradas na sua conta. Esta ação não pode ser desfeita.</p>
          </div>
          <div class="row-actions">
            <button
              class="btn ghost tiny danger-text"
              type="button"
              :disabled="!data.transactions.length"
              @click="handleDeleteAllTransactions"
            >
              <i class="fa-solid fa-trash"></i> Apagar Todas as Movimentações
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
import { usePwaInstall } from '../composables/usePwaInstall.js'
import { defaultCategoryTypes } from '../helpers.js'

const data = useDataStore()
const app = useAppStore()
const confirm = inject('confirm')
const { canPromptInstall, isStandalone, installPwa } = usePwaInstall()

async function handlePwaInstall() {
  const res = await installPwa()
  if (res === 'installed') {
    app.showMessage('GoFund instalado com sucesso!', 'success')
  }
}

const typeLabels = { receita: 'Receita', despesa: 'Despesa', investimento: 'Investimento', todas: 'Todas' }

const neutralizeInternalTransfersInKpis = computed({
  get: () => app.neutralizeInternalTransfersInKpis,
  set: value => app.setNeutralizeInternalTransfersInKpis(value),
})
const pairingTransfers = ref(false)

async function handlePairOldTransfers() {
  if (pairingTransfers.value) return
  const ok = await confirm({
    title: 'Parear transferencias antigas',
    message: 'Deseja tentar parear transferencias antigas entre contas proprias agora?',
    confirmLabel: 'Parear',
    tone: 'info',
  })
  if (!ok) return

  pairingTransfers.value = true
  try {
    await data.refreshSnapshot()
    const result = await data.autoPairInternalTransfers({ silent: true })
    const paired = Number(result?.paired || 0)
    const updated = Number(result?.updated || 0)
    const failed = Number(result?.failed || 0)
    let msg = paired > 0
      ? `${paired} transferencia(s) interna(s) identificada(s).`
      : 'Nenhum novo par de transferencia interna encontrado.'
    if (updated > 0) msg += ` ${updated} registro(s) atualizado(s).`
    if (failed > 0) msg += ` ${failed} falha(s) ao atualizar.`
    app.showMessage(msg, failed > 0 ? 'info' : (updated > 0 ? 'success' : 'info'))
  } catch (e) {
    app.showMessage(`Falha ao parear transferencias antigas. (${e.message || ''})`, 'error')
  } finally {
    pairingTransfers.value = false
  }
}

async function handleDeleteAllTransactions() {
  if (!data.transactions.length) return
  const ok = await confirm({
    title: 'Apagar todas as movimentações?',
    message: `Você tem ${data.transactions.length} movimentação(ões). Essa ação é irreversível.`,
    confirmLabel: 'Continuar',
    tone: 'danger',
  })
  if (!ok) return
  const ok2 = await confirm({
    title: 'Última confirmação',
    message: 'Deseja realmente excluir TODAS as movimentações? Esta ação não pode ser desfeita.',
    confirmLabel: 'Apagar tudo',
    tone: 'danger',
  })
  if (ok2) await data.deleteAllTransactions()
}

// Password change
const pw = ref({ current: '', newPw: '', confirm: '' })
function handleChangePassword() {
  if (!pw.value.current) {
    app.showMessage('Informe a senha atual.', 'error')
    return
  }
  if (pw.value.newPw.length < 8) {
    app.showMessage('Nova senha deve ter no mínimo 8 caracteres.', 'error')
    return
  }
  if (pw.value.newPw !== pw.value.confirm) {
    app.showMessage('As senhas não conferem.', 'error')
    return
  }
  if (!/[a-zA-Z]/.test(pw.value.newPw) || !/\d/.test(pw.value.newPw)) {
    app.showMessage('Nova senha deve conter letras e números.', 'error')
    return
  }
  data.changePassword(pw.value.current, pw.value.newPw).then(ok => {
    if (ok) pw.value = { current: '', newPw: '', confirm: '' }
  })
}

const defaultCategoryIcons = {
  alimentação: '🍔', transporte: '🚗', moradia: '🏠', saúde: '💊', educação: '📚',
  lazer: '🎯', compras: '🛍️', 'compras online': '📦', supermercado: '🛒',
  assinaturas: '🔁', contas: '🧾', impostos: '🏛️', vestuário: '👕', pet: '🐾',
  internet: '🌐', seguros: '🛡️', fatura: '💳', salário: '💼', transferência: '⇄',
  investimento: '📈', investimentos: '📈', ações: '📈', acoes: '📈', fiis: '🏢',
  'renda fixa': '🏦', cripto: '🪙', outros: '📁',
}

// Category CRUD — exact legacy renderCategories() merge logic (lines 1528-1543)
const allCategories = computed(() => {
  const catMap = new Map()
  data.categories.forEach(c => {
    catMap.set(c.name.toLowerCase(), { ...c, isCustom: true })
  })
  const usedCats = new Set(data.transactions.map(t => t.category).filter(Boolean))
  usedCats.forEach(name => {
    const key = name.toLowerCase()
    if (!catMap.has(key)) {
      catMap.set(key, {
        id: null,
        name: key === 'acoes' ? 'Ações' : name,
        type: defaultCategoryTypes[key] || 'todas',
        icon: defaultCategoryIcons[key] || '🏷️',
        isCustom: false,
      })
    }
  })
  return [...catMap.values()].sort((a, b) => a.name.localeCompare(b.name, 'pt-BR'))
})

const catForm = ref({ name: '', type: 'todas', icon: '📁' })
const editingCatId = computed(() => data.editingCategoryId)

function handleCategorySubmit() {
  data.saveCategory({ name: catForm.value.name, type: catForm.value.type, icon: catForm.value.icon }).then(ok => {
    if (ok) resetCatForm()
  })
}
function resetCatForm() { catForm.value = { name: '', type: 'todas', icon: '📁' }; data.editingCategoryId = null }
function editCategory(c) {
  data.editingCategoryId = c.id
  catForm.value = { name: c.name, type: c.type || 'todas', icon: c.icon || '📁' }
}
function cancelCatEdit() { resetCatForm() }
async function deleteCategory(c) {
  const ok = await confirm({
    title: 'Excluir categoria',
    message: `Excluir a categoria "${c.name}"?`,
    confirmLabel: 'Excluir',
    tone: 'danger'
  })
  if (!ok) return
  data.deleteCategory(c.id)
}
</script>

<style scoped>
.kpi-tools {
  display: grid;
  gap: 0.85rem;
}

.kpi-toggle {
  margin-top: 0.15rem;
  font-size: 0.9rem;
  color: var(--text-secondary);
}

.kpi-info p + p {
  margin-top: 0.35rem;
}

.kpi-tools .row-actions {
  padding-top: 0;
}

.pwa-hint-text {
  font-size: 0.82rem;
  color: var(--text-secondary);
}
</style>
