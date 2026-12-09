<script setup>
import { ref, provide, onMounted, onUnmounted, computed, nextTick } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '../stores/auth.js'
import { useDataStore } from '../stores/data.js'
import { useAppStore } from '../stores/app.js'
import { useConfirm } from '../composables/useConfirm.js'
import { formatCurrency } from '../helpers.js'
import AppSidebar from '../components/layout/AppSidebar.vue'
import AppTopbar from '../components/layout/AppTopbar.vue'
import AssistantWidget from '../components/AssistantWidget.vue'
import InboxClassifyModal from '../components/InboxClassifyModal.vue'
import OnboardingWizard from '../components/OnboardingWizard.vue'
import AppIcon from '../components/AppIcon.vue'
import LandingView from '../views/LandingView.vue'
import { App as CapApp } from '@capacitor/app'
import {
  isNativeAndroid,
  requestPostNotificationsPermission,
  rebindNativeNotificationListener,
  flushPendingNativeNotifications,
  scanActiveNativeNotifications,
} from '../services/nativeNotifications.js'

const showMoreSheet = ref(false)
const showOnboarding = ref(false)
const moreNavItems = [
  { name: 'accounts', label: 'Contas e Cartões', icon: 'card' },
  { name: 'goals', label: 'Metas', icon: 'target' },
  { name: 'investments', label: 'Investimentos', icon: 'trend' },
  { name: 'installments', label: 'Parcelas', icon: 'calendar' },
  { name: 'projection', label: 'Projeção', icon: 'chart' },
  { name: 'reports', label: 'Relatórios', icon: 'file' },
  { name: 'settings', label: 'Configurações', icon: 'settings' },
]

function openAssistant() {
  showMoreSheet.value = false
  window.dispatchEvent(new CustomEvent('gofund-toggle-assistant'))
}

function goNewTransaction() {
  showMoreSheet.value = false
  app.requestNewTransaction()
  if (route.name !== 'transactions') {
    router.push({ name: 'transactions' })
  }
}

function navigateMobile(name) {
  showMoreSheet.value = false
  router.push({ name })
}

const auth = useAuthStore()
const data = useDataStore()
const app = useAppStore()
const router = useRouter()
const route = useRoute()
const { visible: confirmVisible, title: confirmTitle, message: confirmMessage, tone: confirmTone, confirmLabel, confirm: showConfirm, accept: confirmAccept, cancel: confirmCancel } = useConfirm()
provide('confirm', showConfirm)
provide('triggerCsvImport', () => triggerCsvImport())

const csvInput = ref(null)
const showCsvImport = ref(false)
const csvPreview = ref(null)
const csvImporting = ref(false)
const csvAccountId = ref('')
const showGlobalLoader = ref(true)
const bootstrapError = ref('')
let isPageUnloading = false
const showDropZone = ref(false)
const showExportMenu = ref(false)
let dragCounter = 0

// CSV Account Dialog (Step 1 — before preview)
const showCsvAccountDialog = ref(false)
const csvAccountSelect = ref('__new__')
const csvNewAccountName = ref('')
const csvNewAccountType = ref('corrente')
const csvNewAccountBalance = ref(0)
const csvNewAccountColor = ref('#5e7fff')
const csvEarliestDate = ref('')
const csvPendingFile = ref(null)
const csvSuggestedAccount = ref(null)
const csvImportNotice = ref(null)
const csvImportJob = ref(null)
const csvLastImportBatch = ref('')
const csvKnownCurrentBalance = ref('')

const csvFormattedEarliestDate = computed(() => {
  if (!csvEarliestDate.value) return 'o extrato'
  const [y, m, d] = csvEarliestDate.value.split('-')
  return `${d}/${m}/${y}`
})
const csvLatestImportDate = computed(() => {
  const items = csvPendingFile.value?.parsed?.items || []
  let latest = ''
  for (const item of items) {
    if (!item?.date || item.date.length !== 10) continue
    if (!latest || item.date > latest) latest = item.date
  }
  return latest
})

const csvSelectedAccountInfo = computed(() => {
  if (!csvAccountSelect.value || csvAccountSelect.value === '__new__' || csvAccountSelect.value === '') return null
  return data.accounts.find(a => a.id === csvAccountSelect.value)
})

const sortedAccounts = computed(() => data.accounts.slice().sort((a, b) => a.name.localeCompare(b.name, 'pt-BR')))
const csvPendingFilesSummary = computed(() => csvPendingFile.value?.fileSummaries || [])
const csvPendingSourceSummary = computed(() => csvPendingFile.value?.sourceSummary || { items: [], mixedKnown: false })
const csvSelectedAccountId = computed(() => (
  csvAccountSelect.value && csvAccountSelect.value !== '__new__' ? csvAccountSelect.value : ''
))
const csvSelectedAccountSource = computed(() => (
  csvSelectedAccountId.value ? data.getAccountCsvSource(csvSelectedAccountId.value) : null
))
const csvBatchGlobalValidation = computed(() => data.validateCsvBatchForAccount(csvPendingFile.value, ''))
const csvBatchSelectedValidation = computed(() => data.validateCsvBatchForAccount(csvPendingFile.value, csvSelectedAccountId.value))
const csvImportProgress = computed(() => {
  const result = csvImportJob.value?.result
  if (!result) return null
  const total = Number(result.total || 0)
  const processed = Number(result.imported || 0) + Number(result.duplicates || 0) + Number(result.invalid || 0) + Number(result.failed || 0)
  const pct = total > 0 ? Math.min(100, Math.round((processed / total) * 100)) : 0
  return { total, processed, pct }
})
const csvImportFilesProgress = computed(() => csvImportJob.value?.files || [])

function clearCsvImportNotice() {
  csvImportNotice.value = null
}

function setCsvImportNotice(tone, text) {
  csvImportNotice.value = { tone, text }
}

function parseOptionalCsvBalance(value) {
  const raw = String(value ?? '').trim().replace(',', '.')
  if (!raw) return null
  const parsed = Number(raw)
  if (!Number.isFinite(parsed)) return null
  return Math.round((parsed + Number.EPSILON) * 100) / 100
}

async function syncAndroidNotificationsOnForeground() {
  if (!isNativeAndroid() || !auth.isAuthenticated) return
  try {
    await rebindNativeNotificationListener()
    await flushPendingNativeNotifications()
    await scanActiveNativeNotifications()
    setTimeout(() => {
      if (auth.isAuthenticated) data.fetchInbox()
    }, 1100)
  } catch {
    // Never interrupt dashboard render on native sync errors
  }
}

async function loadInitialData() {
  const hasCache = data.hydrateFromCache()
  showGlobalLoader.value = !hasCache
  bootstrapError.value = ''

  if (hasCache && isNativeAndroid()) {
    requestPostNotificationsPermission()
    syncAndroidNotificationsOnForeground()
  }

  const res = await data.bootstrap({ silent: hasCache })
  if (isPageUnloading || res?.aborted) {
    return
  }
  showGlobalLoader.value = false
  if (res?.ok) {
    data.fetchInbox()
    await data.fetchInboxSettings()
    if (isNativeAndroid()) {
      requestPostNotificationsPermission()
      syncAndroidNotificationsOnForeground()
    }
    const uid = auth.user?.id || 'default'
    const alreadyDone = localStorage.getItem(`gf_onboarding_done_${uid}`) === '1'
    if (!alreadyDone && data.accounts.length === 0 && data.transactions.length === 0) {
      showOnboarding.value = true
    }
    return
  }
  if (res?.unauthorized) {
    auth.clearAuth()
    router.push({ name: 'login' })
    return
  }
  if (hasCache) {
    app.showMessage('Sem conexão no momento — exibindo últimos dados salvos.', 'info')
    return
  }
  bootstrapError.value = res?.error || 'Não foi possível carregar seus dados. Verifique sua conexão e tente novamente.'
}

function handleBeforeUnload() {
  isPageUnloading = true
}

const isPublicLanding = computed(() => !auth.isAuthenticated && route.name === 'dashboard')

let capAppStateHandle = null

function handleVisibilityChange() {
  if (document.visibilityState === 'visible' && auth.isAuthenticated) {
    data.fetchInbox()
  }
}

function handleOpenOnboardingEvent() {
  showOnboarding.value = true
}

onMounted(async () => {
  window.addEventListener('beforeunload', handleBeforeUnload)
  window.addEventListener('gofund-open-onboarding', handleOpenOnboardingEvent)
  document.addEventListener('visibilitychange', handleVisibilityChange)
  if (isNativeAndroid()) {
    try {
      capAppStateHandle = await CapApp.addListener('appStateChange', async ({ isActive }) => {
        if (isActive && auth.isAuthenticated) {
          data.fetchInbox()
          await data.fetchInboxSettings()
          syncAndroidNotificationsOnForeground()
        }
      })
    } catch {
      // Ignore outside native shell
    }
  }
  if (!auth.isAuthenticated) {
    showGlobalLoader.value = false
    return
  }
  await loadInitialData()
})

onUnmounted(() => {
  window.removeEventListener('beforeunload', handleBeforeUnload)
  window.removeEventListener('gofund-open-onboarding', handleOpenOnboardingEvent)
  document.removeEventListener('visibilitychange', handleVisibilityChange)
  capAppStateHandle?.remove?.()
})

// ── Drag & Drop CSV ─────────────────────────────────
function handleDragEnter(e) {
  e.preventDefault()
  dragCounter++
  showDropZone.value = true
}
function handleDragOver(e) { e.preventDefault() }
function handleDragLeave(e) {
  e.preventDefault()
  dragCounter--
  if (dragCounter <= 0) { dragCounter = 0; showDropZone.value = false }
}
function isSupportedStatementFile(file) {
  const lower = String(file?.name || '').toLowerCase()
  return lower.endsWith('.csv') || lower.endsWith('.ofx') || lower.endsWith('.qfx')
}

async function handleDrop(e) {
  e.preventDefault()
  dragCounter = 0
  showDropZone.value = false
  const files = Array.from(e.dataTransfer?.files || []).filter(isSupportedStatementFile)
  if (!files.length) {
    app.showMessage('Arraste um ou mais arquivos .ofx ou .csv para importar.', 'error')
    return
  }
  startCsvImportBatch(files)
}

// ── Keyboard Shortcuts (exact legacy behavior) ──────────
function handleKeydown(e) {
  // Skip if user is typing in a form element
  const tag = (e.target?.tagName || '').toLowerCase()
  if (['input', 'select', 'textarea'].includes(tag)) {
    if (e.key === 'Escape') e.target.blur()
    return
  }

  const pageMap = {
    '1': 'dashboard', '2': 'transactions', '3': 'accounts',
    '4': 'budgets', '5': 'goals', '6': 'investments',
    '7': 'projection', '8': 'reports', '9': 'installments',
    '0': 'settings',
  }

  if (pageMap[e.key]) {
    e.preventDefault()
    router.push({ name: pageMap[e.key] })
    return
  }

  if (e.key === 'ArrowLeft') { e.preventDefault(); app.prevMonth(); return }
  if (e.key === 'ArrowRight') { e.preventDefault(); app.nextMonth(); return }
  if (e.key === '/') {
    e.preventDefault()
    const searchEl = document.querySelector('.table-tools input[type="search"]')
    if (searchEl) searchEl.focus()
    return
  }
  if (e.key === 'n' || e.key === 'N') {
    e.preventDefault()
    goNewTransaction()
    return
  }
  if (e.key === 'g' || e.key === 'G') {
    e.preventDefault()
    window.dispatchEvent(new CustomEvent('gofund-toggle-assistant'))
    return
  }
}

onMounted(() => document.addEventListener('keydown', handleKeydown))
onUnmounted(() => document.removeEventListener('keydown', handleKeydown))

// Close export menu on outside click
function handleDocClick(e) {
  if (showExportMenu.value && !e.target.closest('.export-dropdown') && !e.target.closest('[data-export-toggle]')) {
    showExportMenu.value = false
  }
}
onMounted(() => document.addEventListener('click', handleDocClick, true))
onUnmounted(() => document.removeEventListener('click', handleDocClick, true))

// ── CSV Import (two-step: account dialog → preview) ────
function triggerCsvImport() {
  csvInput.value?.click()
}

function handleCsvFile(e) {
  const files = Array.from(e.target?.files || []).filter(isSupportedStatementFile)
  if (!files.length) return
  startCsvImportBatch(files)
  e.target.value = ''
}

async function startCsvImportBatch(files) {
  try {
    clearCsvImportNotice()
    csvImportJob.value = null
    csvKnownCurrentBalance.value = ''
    // Read and parse OFX/CSV files without account ID yet
    const result = await data.importCsvBatchCore(files, undefined)
    csvPendingFile.value = result
    csvSuggestedAccount.value = data.suggestAccountForBatch(result)
    const ofxBalance = result?.fileSummaries?.find(f => Number.isFinite(f?.knownBalance))?.knownBalance
    if (Number.isFinite(ofxBalance)) {
      csvKnownCurrentBalance.value = String(ofxBalance)
    }
    // Find earliest date for the account dialog label
    const items = result.parsed?.items || []
    csvEarliestDate.value = items.length ? items.reduce((min, t) => t.date < min ? t.date : min, items[0].date) : ''
    // Reset account dialog state
    csvAccountSelect.value = csvSuggestedAccount.value?.accountId || '__new__'
    csvNewAccountName.value = ''
    csvNewAccountType.value = 'corrente'
    csvNewAccountBalance.value = 0
    csvNewAccountColor.value = '#5e7fff'
    csvAccountId.value = csvSuggestedAccount.value?.accountId || ''
    // Show Step 1: account dialog
    showCsvAccountDialog.value = true
  } catch (err) {
    app.showMessage(err.message || 'Falha ao processar CSV.', 'error')
  }
}

function useSuggestedAccount() {
  if (!csvSuggestedAccount.value?.accountId) return
  csvAccountSelect.value = csvSuggestedAccount.value.accountId
}

function applyAccountIdToPreview(preview) {
  if (!preview) return preview
  if (!csvAccountId.value) return preview
  preview.toImport.forEach(t => { t.accountId = csvAccountId.value })
  if (preview.toUpgrade) preview.toUpgrade.forEach(u => {
    if (u?.incoming) u.incoming.accountId = csvAccountId.value
  })
  return preview
}

function unlinkSelectedAccountSource() {
  if (!csvSelectedAccountId.value) return
  data.clearAccountCsvSource(csvSelectedAccountId.value)
  app.showMessage('Vinculo de origem removido para a conta selecionada.', 'success')
}

async function csvAccountContinue() {
  const batchValidation = data.validateCsvBatchForAccount(csvPendingFile.value, '')
  if (!batchValidation.ok) {
    app.showMessage(batchValidation.errors?.[0] || 'Nao foi possivel validar o lote selecionado.', 'error')
    return
  }

  const val = csvAccountSelect.value
  if (!val) {
    csvKnownCurrentBalance.value = ''
  }
  const parsedKnownBalance = parseOptionalCsvBalance(csvKnownCurrentBalance.value)
  if (String(csvKnownCurrentBalance.value ?? '').trim() !== '' && parsedKnownBalance === null) {
    app.showMessage('Informe um saldo atual valido para conciliacao automatica.', 'error')
    return
  }
  if (val === '__new__') {
    if (!csvNewAccountName.value.trim()) return
    try {
      const created = await data.saveAccountDirect({
        name: csvNewAccountName.value.trim(),
        type: csvNewAccountType.value,
        initialBalance: Number(csvNewAccountBalance.value) || 0,
        color: csvNewAccountColor.value || '#5e7fff',
      })
      if (created) csvAccountId.value = created.id
    } catch (err) {
      app.showMessage('Falha ao criar conta: ' + (err.message || ''), 'error')
      return
    }
  } else if (val) {
    csvAccountId.value = val
  } else {
    csvAccountId.value = ''
  }

  const validation = data.validateCsvBatchForAccount(csvPendingFile.value, csvAccountId.value || '')
  if (!validation.ok) {
    if (csvSuggestedAccount.value?.accountId && csvAccountSelect.value !== csvSuggestedAccount.value.accountId) {
      csvAccountSelect.value = csvSuggestedAccount.value.accountId
      app.showMessage(`Conta sugerida "${csvSuggestedAccount.value.accountName}" selecionada automaticamente.`, 'info')
      return
    }
    app.showMessage(validation.errors?.[0] || 'Nao foi possivel validar o lote selecionado.', 'error')
    return
  }
  if (validation.shouldBindSource && csvAccountId.value && validation.sourceToBind) {
    data.setAccountCsvSource(csvAccountId.value, validation.sourceToBind)
  }
  if (validation.infos?.length) {
    app.showMessage(validation.infos[0], 'info')
  }

  showCsvAccountDialog.value = false
  // Re-process with accountId attached
  if (csvPendingFile.value) {
    const preview = csvPendingFile.value.preview
    csvPreview.value = applyAccountIdToPreview(preview)
    showCsvImport.value = true
  }
}

function csvAccountCancel() {
  showCsvAccountDialog.value = false
  csvPendingFile.value = null
  csvSuggestedAccount.value = null
  csvImportJob.value = null
  csvKnownCurrentBalance.value = ''
  clearCsvImportNotice()
}

async function recomputeCsvPreviewFromParsed() {
  if (!csvPendingFile.value?.parsed?.items?.length) return
  await data.refreshSnapshot()
  const existing = data.buildExistingFingerprints()
  const preview = data.buildImportPreview(csvPendingFile.value.parsed.items, existing)
  csvPreview.value = applyAccountIdToPreview(preview)
}

async function confirmImport() {
  if (!csvPreview.value) return
  const parsedKnownBalance = parseOptionalCsvBalance(csvKnownCurrentBalance.value)
  if (String(csvKnownCurrentBalance.value ?? '').trim() !== '' && parsedKnownBalance === null) {
    app.showMessage('Informe um saldo atual valido para conciliacao automatica.', 'error')
    return
  }
  csvImporting.value = true
  clearCsvImportNotice()
  csvImportJob.value = null
  let shouldResetImportState = false
  try {
    const { result, upgradeResult, pairingResult, assetSyncResult, job } = await data.executeImportJob(
      csvPendingFile.value,
      csvPreview.value,
      csvAccountId.value || undefined,
      (currentJob) => { csvImportJob.value = currentJob }
    )
    let reconcileResult = null
    let reconcileError = null
    if (csvAccountId.value && parsedKnownBalance !== null) {
      try {
        reconcileResult = await data.reconcileAccountBalance(csvAccountId.value, parsedKnownBalance, {
          silent: true,
          date: csvLatestImportDate.value,
          description: 'Ajuste de saldo (importacao CSV)',
        })
      } catch (err) {
        reconcileError = err
      }
    }
    const imported = Number(result?.imported || 0)
    const duplicates = Number(result?.duplicates || 0)
    const invalid = Number(result?.invalid || 0)
    const failed = Number(result?.failed || 0)
    const upgraded = upgradeResult?.updated || 0
    const pairedTransfers = Number(pairingResult?.paired || 0)
    const createdAssets = Number(assetSyncResult?.created || 0)
    const quotedAssets = Number(assetSyncResult?.quoted || 0)
    const fixedIncomeRated = Number(assetSyncResult?.fixedIncomeRated || 0)
    let msg = imported > 0 ? `${imported} movimentacao(oes) importada(s).` : 'Nenhuma nova movimentacao foi adicionada.'
    if (upgraded > 0) msg += ` ${upgraded} atualizada(s).`
    if (pairedTransfers > 0) msg += ` ${pairedTransfers} transferencia(s) interna(s) pareada(s).`
    if (createdAssets > 0) msg += ` ${createdAssets} ativo(s) criado(s) automaticamente.`
    if (quotedAssets > 0) msg += ` ${quotedAssets} cotacao(oes) atualizada(s).`
    if (fixedIncomeRated > 0) msg += ` ${fixedIncomeRated} ativo(s) de renda fixa com taxa anual preenchida.`
    if (reconcileResult?.adjusted) msg += ` Ajuste de saldo de ${formatCurrency(Math.abs(reconcileResult.diff))} aplicado para conciliar com o saldo informado.`
    if (parsedKnownBalance !== null && reconcileResult && !reconcileResult.adjusted) msg += ' Saldo da conta ja estava conciliado com o valor informado.'
    if (duplicates > 0) msg += ` ${duplicates} duplicata(s) ignorada(s).`
    if (invalid > 0) msg += ` ${invalid} linha(s) invalida(s).`
    if (failed > 0) msg += ` ${failed} linha(s) com erro.`
    if (job?.batchId && imported > 0) csvLastImportBatch.value = job.batchId
    app.showMessage(msg, imported > 0 || upgraded > 0 ? 'success' : 'info')
    if (reconcileError) {
      app.showMessage(`Importacao concluida, mas nao foi possivel aplicar o ajuste de saldo automaticamente (${reconcileError.message || 'erro desconhecido'}).`, 'error')
    }
    setCsvImportNotice('success', msg)
    shouldResetImportState = true
  } catch (err) {
    await data.refreshSnapshot()
    await recomputeCsvPreviewFromParsed()
    const partialImported = Number(err?.partialResult?.imported || 0)
    const partialFailed = Number(err?.partialResult?.failed || 0)
    const remaining = Number(csvPreview.value?.toImport?.length || 0)
    if (remaining === 0) {
      const msg = partialImported > 0
        ? `Importacao concluida apos instabilidade de gateway. ${partialImported} movimentacao(oes) confirmada(s).`
        : 'Importacao concluida apos instabilidade de gateway.'
      app.showMessage(msg, 'success')
      setCsvImportNotice('success', msg)
      shouldResetImportState = true
      return
    }
    if (partialImported > 0 || remaining > 0 || partialFailed > 0) {
      const notice = `Importacao interrompida (${err.message || 'erro'}). Ja importadas: ${partialImported}. Pendentes: ${remaining}. Erros: ${partialFailed}. Clique em Importar novamente para concluir.`
      setCsvImportNotice('warning', notice)
      app.showMessage(notice, 'error')
    } else {
      const notice = `Erro na importacao: ${err.message}`
      setCsvImportNotice('error', notice)
      app.showMessage(notice, 'error')
    }
  } finally {
    csvImporting.value = false
    if (shouldResetImportState) {
      showCsvImport.value = false
      csvPreview.value = null
      csvPendingFile.value = null
      csvSuggestedAccount.value = null
      csvImportJob.value = null
      csvKnownCurrentBalance.value = ''
      clearCsvImportNotice()
    }
  }
}

async function undoLastImportBatch() {
  if (!csvLastImportBatch.value) return
  const ok = await showConfirm({
    title: 'Desfazer ultimo lote importado?',
    message: 'Essa acao removera todas as movimentacoes importadas no ultimo lote.',
    tone: 'danger',
  })
  if (!ok) return

  try {
    const result = await data.undoImportBatch(csvLastImportBatch.value)
    const deleted = Number(result?.deleted || 0)
    app.showMessage(`${deleted} movimentacao(oes) removida(s) do lote.`, 'success')
    csvLastImportBatch.value = ''
  } catch (err) {
    app.showMessage(`Falha ao desfazer lote. (${err.message || ''})`, 'error')
  }
}
</script>

<template>
  <!-- Public Landing Page at "/" when visitor is not authenticated -->
  <LandingView v-if="isPublicLanding" />

  <!-- Global Loader (first load without local cache) -->
  <div v-else-if="showGlobalLoader" class="v2-global-loader" role="status" aria-live="polite">
    <div class="v2-loader-card">
      <div class="v2-loader-brand" aria-hidden="true">G</div>
      <div class="v2-loader-spinner" aria-hidden="true"></div>
      <div class="v2-loader-copy">
        <p class="v2-loader-title">Carregando seus dados</p>
        <p class="v2-loader-sub">Sincronizando contas, metas e lançamentos...</p>
      </div>
    </div>
  </div>

  <!-- Transient Bootstrap Error (keeps session intact) -->
  <div v-else-if="bootstrapError" class="v2-global-loader" role="alert">
    <div class="v2-loader-card">
      <div class="v2-loader-brand" aria-hidden="true">G</div>
      <div class="v2-loader-copy">
        <p class="v2-loader-title">Falha temporária de conexão</p>
        <p class="v2-loader-sub">{{ bootstrapError }} Sua sessão continua ativa.</p>
      </div>
      <button class="v2-btn primary sm" type="button" @click="loadInitialData">Tentar novamente</button>
    </div>
  </div>

  <template v-else>
    <div class="app-bg"></div>
    <main class="dashboard-shell" @dragenter="handleDragEnter" @dragover="handleDragOver" @dragleave="handleDragLeave" @drop="handleDrop">
      <button class="sidebar-toggle" type="button" aria-label="Menu" @click="app.toggleSidebar">&#9776;</button>
      <div class="sidebar-overlay" :class="{ 'is-open': app.sidebarOpen }" @click="app.closeSidebar"></div>
      <AppSidebar />
      <div class="content v2-content">
        <AppTopbar>
          <template #actions>
            <div class="v2-topbar-actions">
              <button class="v2-btn" type="button" @click="triggerCsvImport">
                <AppIcon name="upload" :size="15" />
                <span class="v2-topbar-lbl-full">Importar Extrato</span>
                <span class="v2-topbar-lbl-short">Importar</span>
              </button>
              <div style="position:relative;display:inline-block">
                <button class="v2-btn" type="button" data-export-toggle @click="showExportMenu = !showExportMenu">
                  <AppIcon name="download" :size="15" />
                  <span>Exportar</span>
                  <AppIcon name="chevronDown" :size="14" />
                </button>
                <div
                  v-if="showExportMenu"
                  class="export-dropdown"
                  style="position:absolute;top:calc(100% + 6px);right:0;z-index:70;min-width:236px;background:var(--v2-surface);border:1px solid var(--v2-border);border-radius:12px;box-shadow:var(--v2-shadow-md);padding:0.35rem;display:flex;flex-direction:column;gap:2px"
                  @click="showExportMenu = false"
                >
                  <button type="button" class="v2-nav-item" style="border:0;background:transparent;width:100%;cursor:pointer;text-align:left;white-space:nowrap" @click="data.exportCsv('month')">
                    <AppIcon name="calendar" :size="15" />
                    <span>CSV do mês atual</span>
                  </button>
                  <button type="button" class="v2-nav-item" style="border:0;background:transparent;width:100%;cursor:pointer;text-align:left;white-space:nowrap" @click="data.exportCsv('all')">
                    <AppIcon name="file" :size="15" />
                    <span>CSV de todos os meses</span>
                  </button>
                  <button type="button" class="v2-nav-item" style="border:0;background:transparent;width:100%;cursor:pointer;text-align:left;white-space:nowrap" @click="data.sendMonthlySummary">
                    <AppIcon name="mail" :size="15" />
                    <span>Enviar resumo por email</span>
                  </button>
                </div>
              </div>
              <button class="v2-btn soft-primary" type="button" title="Assistente Financeiro IA (G)" @click="openAssistant">
                <AppIcon name="sparkles" :size="15" />
                <span class="v2-topbar-lbl-full">Assistente IA</span>
                <span class="v2-topbar-lbl-short">IA</span>
              </button>
            </div>
            <button v-if="csvLastImportBatch" class="v2-btn danger" type="button" @click="undoLastImportBatch">
              <AppIcon name="refresh" :size="15" />
              <span>Desfazer Lote</span>
            </button>
            <input ref="csvInput" type="file" accept=".csv,.ofx,.qfx" multiple hidden @change="handleCsvFile" />
          </template>
        </AppTopbar>
        <RouterView />
      </div>
    </main>

    <!-- Mobile Bottom Tab Bar (<= 900px) -->
    <nav class="v2-bottom-nav" aria-label="Navegação mobile">
      <button type="button" class="v2-bnav-btn" :class="{ 'is-active': route.name === 'dashboard' }" @click="navigateMobile('dashboard')">
        <AppIcon name="home" :size="20" />
        <span>Início</span>
      </button>
      <button type="button" class="v2-bnav-btn" :class="{ 'is-active': route.name === 'transactions' }" @click="navigateMobile('transactions')">
        <AppIcon name="arrows" :size="20" />
        <span>Extrato</span>
      </button>
      <button type="button" class="v2-bnav-fab" aria-label="Novo Lançamento" @click="goNewTransaction">
        <AppIcon name="plus" :size="22" :stroke-width="2.4" />
      </button>
      <button type="button" class="v2-bnav-btn" :class="{ 'is-active': route.name === 'budgets' }" @click="navigateMobile('budgets')">
        <AppIcon name="pie" :size="20" />
        <span>Limites</span>
      </button>
      <button type="button" class="v2-bnav-btn" :class="{ 'is-active': showMoreSheet || moreNavItems.some(i => i.name === route.name) }" @click="showMoreSheet = true">
        <AppIcon name="more" :size="20" />
        <span>Mais</span>
      </button>
    </nav>

    <!-- Mobile "Mais" Sheet -->
    <div v-if="showMoreSheet" class="v2-more-backdrop" @click.self="showMoreSheet = false">
      <section class="v2-more-sheet" role="dialog" aria-modal="true" aria-label="Mais opções">
        <div class="v2-sheet-handle"></div>
        <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:0.85rem">
          <strong style="font-size:0.98rem;color:var(--v2-text)">Navegação Completa</strong>
          <button class="v2-icon-btn" type="button" aria-label="Fechar" @click="showMoreSheet = false">
            <AppIcon name="x" :size="16" />
          </button>
        </div>
        <div class="v2-more-grid">
          <button
            v-for="item in moreNavItems"
            :key="item.name"
            type="button"
            class="v2-more-item"
            :class="{ 'is-active': route.name === item.name }"
            @click="navigateMobile(item.name)"
          >
            <AppIcon :name="item.icon" :size="18" />
            <span>{{ item.label }}</span>
          </button>
          <button type="button" class="v2-more-item" @click="openAssistant">
            <AppIcon name="sparkles" :size="18" />
            <span>Assistente IA</span>
          </button>
        </div>
        <div style="display:flex;gap:0.6rem;margin-top:0.9rem;padding-top:0.85rem;border-top:1px solid var(--v2-border)">
          <button type="button" class="v2-btn" style="flex:1" @click="app.toggleTheme">
            <AppIcon :name="app.theme === 'dark' ? 'sun' : 'moon'" :size="15" />
            <span>{{ app.theme === 'dark' ? 'Modo Claro' : 'Modo Escuro' }}</span>
          </button>
          <button type="button" class="v2-btn danger" @click="auth.logout(); router.push({ name: 'login' })">
            <AppIcon name="logout" :size="15" />
            <span>Sair</span>
          </button>
        </div>
      </section>
    </div>

    <!-- Floating AI Chatbot Widget (available across all pages) -->
    <AssistantWidget />

    <!-- Global Bank Notification Quick-Classification Sheet -->
    <InboxClassifyModal />

    <!-- 60-Second Guided Onboarding Wizard -->
    <OnboardingWizard
      :open="showOnboarding"
      @close="showOnboarding = false"
      @trigger-import="triggerCsvImport"
    />

    <!-- Drop Zone Overlay -->
    <div v-if="showDropZone" class="dialog-backdrop" style="display:flex;align-items:center;justify-content:center;pointer-events:none">
      <div style="background:var(--surface-alt);border:3px dashed var(--primary);border-radius:16px;padding:3rem 4rem;text-align:center">
        <i class="fa-solid fa-file-csv" style="font-size:3rem;color:var(--primary);margin-bottom:1rem;display:block"></i>
        <p style="font-size:1.2rem;color:var(--text)">Solte arquivos .OFX ou .CSV do seu banco aqui para importar</p>
      </div>
    </div>

    <!-- CSV Step 1: Account Dialog -->
    <div v-if="showCsvAccountDialog" class="dialog-backdrop csv-dialog-backdrop" @click.self="csvAccountCancel">
      <section class="dialog-card csv-dialog csv-account-dialog" role="dialog" aria-modal="true">
        <header class="dialog-header">
          <h3>Vincular a uma conta</h3>
          <button class="dialog-close-btn" type="button" @click="csvAccountCancel">&times;</button>
        </header>
        <div class="dialog-body csv-dialog-body">
          <p style="margin:0;font-size:0.88rem;color:var(--text-secondary)">Selecione ou crie uma conta para vincular as transações do extrato. Isso garante que o saldo da conta seja calculado corretamente.</p>
          <div v-if="csvPendingFilesSummary.length" style="padding:0.6rem 0.75rem;border-radius:8px;background:var(--bg-card, var(--surface-alt));border:1px solid var(--border);display:flex;flex-direction:column;gap:0.4rem">
            <p style="margin:0;font-size:0.85rem;font-weight:600;display:flex;align-items:center;gap:0.45rem">
              <i class="fa-solid fa-file-csv" aria-hidden="true"></i>
              {{ csvPendingFilesSummary.length }} arquivo(s) no lote
            </p>
            <p v-if="csvPendingSourceSummary.mixedKnown" style="margin:0;font-size:0.82rem;color:var(--danger)">
              Origens diferentes detectadas. Esse lote nao podera ser importado em uma unica conta.
            </p>
            <div v-for="item in csvPendingFilesSummary" :key="item.fileName" class="csv-file-summary-row">
              <span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap">{{ item.fileName }}</span>
              <span>{{ item.source?.label || 'Origem nao identificada' }} - {{ item.itemCount }}</span>
            </div>
          </div>
          <div v-if="csvSuggestedAccount" style="padding:0.55rem 0.7rem;border-radius:8px;border:1px solid var(--border);background:var(--bg-card, var(--surface-alt));display:flex;align-items:center;justify-content:space-between;gap:0.75rem">
            <p style="margin:0;font-size:0.82rem;color:var(--text-secondary)">
              <i class="fa-solid fa-circle-info" aria-hidden="true"></i>
              Conta sugerida para este lote: <strong>{{ csvSuggestedAccount.accountName }}</strong>
            </p>
            <button v-if="csvAccountSelect !== csvSuggestedAccount.accountId" class="btn ghost tiny" type="button" @click="useSuggestedAccount">Usar sugestao</button>
          </div>
          <div v-if="!csvBatchGlobalValidation.ok" style="padding:0.55rem 0.7rem;border-radius:8px;border:1px solid var(--danger);background:rgba(220,53,69,0.08);color:var(--danger);font-size:0.82rem">
            <p style="margin:0;display:flex;align-items:center;gap:0.4rem">
              <i class="fa-solid fa-triangle-exclamation" aria-hidden="true"></i>
              {{ csvBatchGlobalValidation.errors?.[0] || 'Lote invalido para importacao unica.' }}
            </p>
          </div>
          <label style="font-weight:600;font-size:0.85rem">Conta
            <select v-model="csvAccountSelect" style="margin-top:0.25rem;width:100%">
              <option value="__new__">+ Criar nova conta</option>
              <option v-for="acc in sortedAccounts" :key="acc.id" :value="acc.id">{{ acc.name }} ({{ acc.type }})</option>
              <option value="">Não vincular a nenhuma conta</option>
            </select>
          </label>
          <div v-if="csvSelectedAccountSource" style="padding:0.55rem 0.7rem;border-radius:8px;border:1px solid var(--border);background:var(--bg-card, var(--surface-alt));display:flex;align-items:center;justify-content:space-between;gap:0.75rem">
            <p style="margin:0;font-size:0.82rem;color:var(--text-secondary)">
              <i class="fa-solid fa-link" aria-hidden="true"></i>
              Origem vinculada: <strong>{{ csvSelectedAccountSource.label }}</strong>
            </p>
            <button class="btn ghost tiny" type="button" @click="unlinkSelectedAccountSource">
              <i class="fa-solid fa-link-slash" aria-hidden="true"></i> Desvincular
            </button>
          </div>
          <div v-if="csvSelectedAccountId && !csvBatchSelectedValidation.ok" style="padding:0.55rem 0.7rem;border-radius:8px;border:1px solid var(--danger);background:rgba(220,53,69,0.08);color:var(--danger);font-size:0.82rem;display:flex;flex-direction:column;gap:0.45rem">
            <p style="margin:0;display:flex;align-items:center;gap:0.4rem">
              <i class="fa-solid fa-triangle-exclamation" aria-hidden="true"></i>
              {{ csvBatchSelectedValidation.errors?.[0] || 'Conta selecionada incompativel com o lote.' }}
            </p>
            <div v-if="csvSuggestedAccount && csvAccountSelect !== csvSuggestedAccount.accountId">
              <button class="btn ghost tiny" type="button" @click="useSuggestedAccount">
                <i class="fa-solid fa-rotate-right" aria-hidden="true"></i> Trocar para conta sugerida
              </button>
            </div>
          </div>
          <!-- New account fields -->
          <div v-if="csvAccountSelect === '__new__'" class="csv-new-account-box">
            <div class="csv-new-account-grid">
              <label style="font-size:0.85rem">Nome
                <input v-model="csvNewAccountName" type="text" placeholder="Ex: Nubank" maxlength="40" style="width:100%;margin-top:0.15rem" />
              </label>
              <label style="font-size:0.85rem">Tipo
                <select v-model="csvNewAccountType" style="width:100%;margin-top:0.15rem">
                  <option value="corrente">Corrente</option>
                  <option value="poupanca">Poupança</option>
                  <option value="carteira">Carteira</option>
                  <option value="investimento">Investimento</option>
                  <option value="credito">Cartão de Crédito</option>
                </select>
              </label>
            </div>
            <div class="csv-balance-grid">
              <label style="font-size:0.85rem">Saldo anterior a {{ csvFormattedEarliestDate }}
              <input v-model.number="csvNewAccountBalance" type="number" min="0" step="0.01" style="width:100%;margin-top:0.15rem" />
              <small style="color:var(--text-secondary);font-weight:400;display:block;margin-top:0.2rem">Quanto você tinha na conta <strong>antes</strong> da primeira transação do extrato. Deixe 0 se o extrato cobre todo o histórico.</small>
              </label>
              <label style="font-size:0.85rem">Saldo atual da conta (opcional)
              <input v-model="csvKnownCurrentBalance" type="number" step="0.01" placeholder="Ex: 1520.75" style="width:100%;margin-top:0.15rem" />
              <small style="color:var(--text-secondary);font-weight:400;display:block;margin-top:0.2rem">Se informado, o sistema aplica um ajuste automatico ao final da importacao para deixar o saldo real da conta igual ao valor informado.</small>
              </label>
            </div>
            <label style="font-size:0.85rem">Cor
              <input v-model="csvNewAccountColor" type="color" style="margin-top:0.15rem" />
            </label>
          </div>
          <div v-if="csvAccountSelect && csvAccountSelect !== '__new__'" class="csv-known-balance-box">
            <label style="font-size:0.85rem">Saldo atual da conta selecionada (opcional)
              <input v-model="csvKnownCurrentBalance" type="number" step="0.01" placeholder="Ex: 1520.75" style="width:100%;margin-top:0.15rem" />
              <small style="color:var(--text-secondary);font-weight:400;display:block;margin-top:0.2rem">Se informado, o sistema aplica um ajuste automatico ao final da importacao para deixar o saldo real da conta igual ao valor informado.</small>
            </label>
          </div>
          <!-- Existing account warning -->
          <div v-if="csvSelectedAccountInfo && (csvSelectedAccountInfo.initialBalance || 0) > 0" style="padding:0.5rem 0.75rem;border-radius:8px;background:var(--bg-card, var(--surface-alt));border:1px solid var(--border);font-size:0.85rem">
            <i class="fa-solid fa-triangle-exclamation"></i> Esta conta tem saldo inicial de <strong>{{ formatCurrency(csvSelectedAccountInfo.initialBalance) }}</strong>. Se o extrato já contém todo o histórico, considere zerar o saldo inicial na seção de Contas para evitar duplicidade.
          </div>
        </div>
        <footer class="dialog-footer">
          <button class="btn ghost tiny" type="button" @click="csvAccountCancel">Cancelar</button>
          <button class="btn primary tiny" type="button" @click="csvAccountContinue">Continuar</button>
        </footer>
      </section>
    </div>

    <!-- CSV Step 2: Import Preview Dialog -->
    <div v-if="showCsvImport && csvPreview" class="dialog-backdrop csv-dialog-backdrop" @click.self="showCsvImport = false">
      <section class="dialog-card csv-dialog csv-import-dialog" role="dialog">
        <header class="dialog-header">
          <h3>Confirmar importação de extrato</h3>
          <button class="dialog-close-btn" type="button" @click="showCsvImport = false">&times;</button>
        </header>
        <div class="dialog-body csv-dialog-body">
          <div
            v-if="csvImportNotice?.text"
            :style="{
              padding: '0.55rem 0.7rem',
              borderRadius: '8px',
              border: `1px solid ${csvImportNotice.tone === 'success' ? 'var(--success)' : (csvImportNotice.tone === 'warning' ? 'var(--warning)' : 'var(--danger)')}`,
              background: csvImportNotice.tone === 'success' ? 'rgba(25,135,84,0.08)' : (csvImportNotice.tone === 'warning' ? 'rgba(255,193,7,0.12)' : 'rgba(220,53,69,0.08)'),
              color: csvImportNotice.tone === 'success' ? 'var(--success)' : (csvImportNotice.tone === 'warning' ? 'var(--warning)' : 'var(--danger)'),
              fontSize: '0.82rem',
              marginBottom: '0.6rem',
            }"
          >
            <p style="margin:0;display:flex;align-items:center;gap:0.4rem">
              <i class="fa-solid fa-triangle-exclamation" aria-hidden="true"></i>
              {{ csvImportNotice.text }}
            </p>
          </div>
          <p v-if="csvPendingFilesSummary.length > 1"><strong>{{ csvPendingFilesSummary.length }}</strong> arquivos no lote.</p>
          <p v-if="csvAccountId"><strong>Conta:</strong> {{ (data.accounts.find(a => a.id === csvAccountId) || {}).name }}</p>
          <div v-if="csvImportProgress" style="padding:0.55rem 0.7rem;border-radius:8px;border:1px solid var(--border);background:var(--bg-card, var(--surface-alt));margin-bottom:0.6rem">
            <p style="margin:0 0 0.35rem 0;font-size:0.82rem;color:var(--text-secondary)">
              Status: <strong>{{ csvImportJob?.status || 'running' }}</strong> - {{ csvImportProgress.processed }}/{{ csvImportProgress.total }} ({{ csvImportProgress.pct }}%)
            </p>
            <div style="height:6px;border-radius:99px;background:var(--surface-alt);overflow:hidden">
              <div :style="{ width: `${csvImportProgress.pct}%`, height: '100%', background: 'var(--primary)' }"></div>
            </div>
            <div v-if="csvImportFilesProgress.length" style="margin-top:0.45rem;display:flex;flex-direction:column;gap:0.25rem">
              <div v-for="file in csvImportFilesProgress" :key="file.name" class="csv-file-summary-row">
                <span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap">{{ file.name }}</span>
                <span>{{ file.processed || 0 }}/{{ file.total || 0 }}</span>
              </div>
            </div>
          </div>
          <p><strong>{{ csvPreview.toImport.length }}</strong> novas movimentações para importar.</p>
          <p v-if="csvPreview.duplicatesExisting"><strong>{{ csvPreview.duplicatesExisting }}</strong> duplicatas encontradas (serão ignoradas).</p>
          <p v-if="!csvPreview.toImport.length && csvPreview.duplicatesExisting" style="color:var(--text-secondary)">
            Este arquivo já foi importado antes. Ao confirmar, nada novo será adicionado.
          </p>
          <p v-if="csvPreview.toUpgrade && csvPreview.toUpgrade.length"><strong>{{ csvPreview.toUpgrade.length }}</strong> a atualizar (parcelamento/recorrência).</p>
          <p v-if="csvPreview.invalid"><strong>{{ csvPreview.invalid }}</strong> inválidas.</p>
        </div>
        <footer class="dialog-footer">
          <button class="btn ghost tiny" @click="showCsvImport = false">Cancelar</button>
          <button class="btn primary tiny" :disabled="csvImporting" @click="confirmImport">
            {{ csvImporting ? 'Processando...' : 'Importar' }}
          </button>
        </footer>
      </section>
    </div>

    <!-- Global Confirm Dialog (exact legacy #confirmModal) -->
    <div v-if="confirmVisible" class="dialog-backdrop" aria-hidden="false" @click.self="confirmCancel">
      <section class="dialog-card" role="dialog" aria-modal="true">
        <header class="dialog-header">
          <h3>{{ confirmTitle }}</h3>
          <button class="dialog-close-btn" type="button" aria-label="Fechar" @click="confirmCancel">&times;</button>
        </header>
        <div class="dialog-body">
          <p style="white-space: pre-line;">{{ confirmMessage }}</p>
        </div>
        <footer class="dialog-footer">
          <button class="v2-btn sm" type="button" @click="confirmCancel">Cancelar</button>
          <button
            class="v2-btn sm"
            :class="confirmTone === 'danger' ? 'danger-solid' : 'primary'"
            type="button"
            @click="confirmAccept"
          >{{ confirmLabel || 'Confirmar' }}</button>
        </footer>
      </section>
    </div>
  </template>
</template>
