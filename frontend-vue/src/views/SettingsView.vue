<template>
  <div class="v2-settings-grid">
    <!-- Left Internal Sub-Navigation -->
    <aside class="v2-card v2-settings-nav">
      <button
        v-for="tab in sections"
        :key="tab.id"
        type="button"
        class="v2-snav-btn"
        :class="{ 'is-active': activeSection === tab.id, danger: tab.danger }"
        @click="activeSection = tab.id"
      >
        <AppIcon :name="tab.icon" :size="16" />
        <span>{{ tab.label }}</span>
      </button>
    </aside>

    <!-- Right Content Panel -->
    <section class="v2-card v2-settings-content">
      <!-- 1. Aparência & App Mobile -->
      <template v-if="activeSection === 'mobile'">
        <h2 class="v2-card-title">Notificações, Aparência e App Mobile</h2>
        <p class="v2-card-sub" style="margin-bottom:1.1rem">
          Configure a captura automática de notificações bancárias (Android/iPhone) e o tema do sistema.
        </p>

        <div class="v2-set-block">
          <div>
            <strong>Aparência do Sistema</strong>
            <p>Acompanhe automaticamente o tema do seu dispositivo ou escolha manualmente.</p>
          </div>
          <div style="display:flex;gap:0.4rem;flex-wrap:wrap">
            <button type="button" class="v2-btn sm" :class="{ primary: app.themeSource === 'system' }" @click="app.setTheme('system')">
              <AppIcon name="smartphone" :size="14" />
              <span>Sistema</span>
            </button>
            <button type="button" class="v2-btn sm" :class="{ primary: app.themeSource === 'manual' && app.theme === 'light' }" @click="app.setTheme('light')">
              <AppIcon name="sun" :size="14" />
              <span>Claro</span>
            </button>
            <button type="button" class="v2-btn sm" :class="{ primary: app.themeSource === 'manual' && app.theme === 'dark' }" @click="app.setTheme('dark')">
              <AppIcon name="moon" :size="14" />
              <span>Escuro</span>
            </button>
          </div>
        </div>

        <!-- Bank Notification Capture Whitelist -->
        <div class="v2-set-block is-col">
          <div class="v2-set-head-row">
            <div style="flex:1;min-width:200px">
              <strong>Captura Automática de Notificações Bancárias</strong>
              <p>O GoFund lê exclusivamente notificações dos bancos habilitados abaixo. Nenhuma mensagem pessoal (WhatsApp/SMS) é lida.</p>
            </div>
            <div v-if="nativeAndroid" class="v2-set-head-actions">
              <button type="button" class="v2-btn sm" :class="nativeAccessGranted ? '' : 'primary'" @click="handleNativePermission">
                <AppIcon name="shield" :size="14" />
                <span>{{ nativeAccessGranted ? 'Permissão Android Ativa' : 'Ativar no Android' }}</span>
              </button>
            </div>
          </div>

          <div v-if="nativeAndroid && nativeDiag" class="v2-diag-box">
            <div class="v2-diag-head">
              <strong>Diagnóstico do Leitor Android</strong>
              <div class="v2-diag-actions">
                <button type="button" class="v2-btn sm" @click="handleScanActiveBar">
                  <AppIcon name="bell" :size="13" />
                  <span>Ler barra agora</span>
                </button>
                <button type="button" class="v2-btn sm" @click="refreshNativeDiag(true)">
                  <AppIcon name="refresh" :size="13" />
                  <span>Reconectar</span>
                </button>
              </div>
            </div>
            <div class="v2-diag-pills">
              <span class="v2-badge" :class="nativeDiag.granted ? 'green' : 'red'">
                Permissão: {{ nativeDiag.granted ? 'Concedida' : 'Pendente' }}
              </span>
              <span class="v2-badge" :class="nativeDiag.connected ? 'green' : 'amber'">
                Serviço: {{ nativeDiag.connected ? 'Conectado' : 'Aguardando reconexão' }}
              </span>
              <span class="v2-badge" :class="nativeDiag.hasToken && nativeDiag.captureEnabled ? 'green' : 'red'">
                Sync: {{ nativeDiag.hasToken && nativeDiag.captureEnabled ? `Ativo (${nativeDiag.packageCount} bancos${nativeDiag.hasInboxToken ? ' • Token permanente' : ''})` : 'Não sincronizado' }}
              </span>
              <span v-if="nativeDiag.pendingQueue > 0" class="v2-badge amber">
                Fila pendente: {{ nativeDiag.pendingQueue }}
              </span>
            </div>
            <p v-if="nativeDiag.lastTime" class="v2-diag-line v2-mono">
              Último evento ({{ nativeDiag.lastTime }}): {{ nativeDiag.lastPkg }} • {{ nativeDiag.lastStatus }}
              <template v-if="nativeDiag.lastPreview"> — {{ nativeDiag.lastPreview }}</template>
            </p>
            <p v-else class="v2-diag-line">
              Nenhuma notificação bancária interceptada ainda desde a ativação. Em celulares Xiaomi/Samsung, defina a Bateria do GoFund como <strong>Sem restrições</strong> para o sistema não pausar o leitor em segundo plano.
            </p>
          </div>

          <div class="v2-banks-grid">
            <button
              v-for="bank in data.supportedBanks"
              :key="bank.id"
              type="button"
              class="v2-bank-toggle"
              :class="{ active: enabledBanksLocal.includes(bank.id) }"
              @click="toggleBank(bank.id)"
            >
              <div class="v2-bank-meta">
                <strong>{{ bank.name }}</strong>
                <small class="v2-mono">{{ bank.packageName }}</small>
              </div>
              <span class="v2-badge" :class="enabledBanksLocal.includes(bank.id) ? 'green' : ''">
                {{ enabledBanksLocal.includes(bank.id) ? 'Ativo' : 'Inativo' }}
              </span>
            </button>
          </div>

          <div style="display:flex;gap:0.5rem;flex-wrap:wrap">
            <button type="button" class="v2-btn primary sm" @click="saveBankWhitelist">
              <AppIcon name="check" :size="14" />
              <span>Salvar bancos habilitados</span>
            </button>
          </div>
        </div>

        <!-- iPhone Apple Pay Shortcut -->
        <div class="v2-set-block is-col" style="gap:0.65rem">
          <div style="display:flex;align-items:center;justify-content:space-between;gap:0.75rem;flex-wrap:wrap">
            <div>
              <strong>Atalho iPhone (Apple Pay / Carteira)</strong>
              <p>Envie compras do Apple Pay direto para sua Caixa de Entrada via header <code class="v2-mono">X-Inbox-Token</code>.</p>
            </div>
            <div style="display:flex;gap:0.4rem">
              <button v-if="data.inboxSettings?.inboxToken" type="button" class="v2-btn sm" @click="copyInboxToken">Copiar token</button>
              <button type="button" class="v2-btn sm" @click="data.rotateInboxToken()">Gerar novo token</button>
            </div>
          </div>
          <div v-if="data.inboxSettings?.inboxToken" class="v2-token-box v2-mono">
            POST https://gestao-api.fly.dev/api/inbox/ingest • X-Inbox-Token: {{ data.inboxSettings.inboxToken }}
          </div>
        </div>

        <div id="instalar-app" class="v2-set-block is-col">
          <div style="display:flex;align-items:center;justify-content:space-between;gap:0.75rem;flex-wrap:wrap">
            <div>
              <strong>Aplicativo no Celular &amp; Atualizações (OTA)</strong>
              <p v-if="nativeApp">Versão web instalada: <code class="v2-mono">{{ otaVersion }}</code> • Atualizações de interface chegam automaticamente sem baixar novo APK.</p>
              <p v-else-if="isStandalone">Você já está usando o GoFund em modo aplicativo instalado.</p>
              <p v-else>Instale na tela inicial agora ou use o app Android nativo (br.com.gofund.app).</p>
            </div>
            <div style="display:flex;gap:0.45rem;flex-wrap:wrap">
              <button v-if="nativeApp" class="v2-btn soft-primary sm" type="button" :disabled="checkingOta" @click="handleCheckOta">
                <AppIcon name="refresh" :size="14" />
                <span>{{ checkingOta ? 'Verificando...' : 'Verificar atualização (OTA)' }}</span>
              </button>
              <button v-if="!isStandalone && !nativeApp && canPromptInstall" class="v2-btn primary sm" type="button" @click="handlePwaInstall">
                <AppIcon name="download" :size="14" />
                <span>Instalar App Agora</span>
              </button>
              <button class="v2-btn sm" type="button" @click="reopenOnboarding">
                <AppIcon name="sparkles" :size="14" />
                <span>Assistente Inicial (60s)</span>
              </button>
            </div>
          </div>
          <div v-if="!isStandalone && !nativeApp" class="v2-install-tips">
            <p><strong>Android (Chrome):</strong> abra o menu do navegador e toque em <em>Instalar aplicativo</em>.</p>
            <p><strong>iPhone (Safari):</strong> toque em <em>Compartilhar</em> e escolha <em>Adicionar à Tela de Início</em>.</p>
          </div>
        </div>
      </template>

      <!-- 2. Categorias Personalizadas (ZERO EMOJIS - Pure Vector Icons) -->
      <template v-else-if="activeSection === 'categories'">
        <h2 class="v2-card-title">Categorias Personalizadas</h2>
        <p class="v2-card-sub" style="margin-bottom:1rem">
          Crie ou edite categorias usando ícones vetoriais limpos (sem emojis).
        </p>

        <form class="v2-cat-form" @submit.prevent="handleCategorySubmit">
          <div class="v2-cat-row">
            <label class="v2-field">
              <span>Nome</span>
              <input v-model="catForm.name" type="text" placeholder="Ex: Academia, Pet..." maxlength="40" required />
            </label>
            <label class="v2-field">
              <span>Tipo</span>
              <select v-model="catForm.type" required>
                <option value="todas">Todas</option>
                <option value="receita">Receita</option>
                <option value="despesa">Despesa</option>
                <option value="investimento">Investimento</option>
              </select>
            </label>
          </div>

          <div class="v2-field">
            <span>Ícone Vetorial</span>
            <div class="v2-icon-picker">
              <button
                v-for="opt in CATEGORY_ICON_CHOICES"
                :key="opt.id"
                type="button"
                class="v2-icon-choice"
                :class="{ active: catForm.icon === opt.id }"
                :title="opt.label"
                @click="catForm.icon = opt.id"
              >
                <AppIcon :name="opt.id" :size="16" />
              </button>
            </div>
          </div>

          <div style="display:flex;gap:0.5rem">
            <button class="v2-btn primary sm" type="submit">{{ editingCatId ? 'Atualizar Categoria' : 'Criar Categoria' }}</button>
            <button v-if="editingCatId" class="v2-btn sm" type="button" @click="cancelCatEdit">Cancelar</button>
          </div>
        </form>

        <div v-if="allCategories.length" class="v2-cats-grid">
          <div v-for="c in allCategories" :key="c.name" class="v2-cat-card">
            <span class="v2-cat-ic">
              <AppIcon :name="getCategoryIconName(c.name, c.icon)" :size="16" />
            </span>
            <div style="flex:1;min-width:0">
              <strong class="v2-cat-name">{{ c.name }}</strong>
              <span class="v2-cat-type">{{ typeLabels[c.type] || c.type }}</span>
            </div>
            <div v-if="c.isCustom" style="display:flex;gap:0.25rem">
              <button class="v2-icon-btn" type="button" title="Editar" @click="editCategory(c)">
                <AppIcon name="edit" :size="14" />
              </button>
              <button class="v2-icon-btn" type="button" title="Excluir" @click="deleteCategory(c)">
                <AppIcon name="trash" :size="14" />
              </button>
            </div>
          </div>
        </div>
      </template>

      <!-- 3. KPIs e Atalhos -->
      <template v-else-if="activeSection === 'kpis'">
        <h2 class="v2-card-title">KPIs e Atalhos de Teclado</h2>
        <p class="v2-card-sub" style="margin-bottom:1rem">
          Controle como transferências entre contas próprias afetam seus indicadores.
        </p>

        <div class="v2-set-block" style="flex-direction:column;align-items:stretch;gap:0.75rem">
          <label style="display:flex;align-items:center;gap:0.6rem;cursor:pointer;font-size:0.88rem;font-weight:600;color:var(--v2-text)">
            <input v-model="neutralizeInternalTransfersInKpis" type="checkbox" />
            <span>Neutralizar transferências internas entre contas próprias nos KPIs</span>
          </label>
          <p style="margin:0;font-size:0.8rem;color:var(--v2-text-3)">
            Quando ligado, transferências pareadas entre suas contas deixam de inflar receitas e despesas no mês.
          </p>
          <div>
            <button class="v2-btn sm" type="button" :disabled="pairingTransfers" @click="handlePairOldTransfers">
              <AppIcon name="arrows" :size="14" />
              <span>{{ pairingTransfers ? 'Pareando...' : 'Parear transferências antigas' }}</span>
            </button>
          </div>
        </div>

        <h3 style="margin:1.25rem 0 0.65rem;font-size:0.9rem;color:var(--v2-text)">Atalhos Rápidos</h3>
        <div class="v2-shortcuts">
          <div class="v2-sc-row"><kbd>N</kbd><span>Novo lançamento</span></div>
          <div class="v2-sc-row"><kbd>G</kbd><span>Abrir/fechar Assistente IA</span></div>
          <div class="v2-sc-row"><kbd>← / →</kbd><span>Mês anterior / próximo mês</span></div>
          <div class="v2-sc-row"><kbd>/</kbd><span>Buscar no extrato</span></div>
          <div class="v2-sc-row"><kbd>Esc</kbd><span>Fechar janelas</span></div>
          <div class="v2-sc-row"><kbd>1–0</kbd><span>Navegar entre páginas</span></div>
        </div>
      </template>

      <!-- 4. Conta e Segurança -->
      <template v-else-if="activeSection === 'security'">
        <h2 class="v2-card-title">Conta e Segurança</h2>
        <p class="v2-card-sub" style="margin-bottom:1rem">
          Atualize sua senha de acesso ao GoFund.
        </p>

        <form class="v2-sec-form" @submit.prevent="handleChangePassword">
          <label class="v2-field">
            <span>Senha Atual</span>
            <input v-model="pw.current" type="password" required minlength="8" autocomplete="current-password" />
          </label>
          <label class="v2-field">
            <span>Nova Senha (mín. 8 caracteres, letras e números)</span>
            <input v-model="pw.newPw" type="password" required minlength="8" autocomplete="new-password" />
          </label>
          <label class="v2-field">
            <span>Confirmar Nova Senha</span>
            <input v-model="pw.confirm" type="password" required minlength="8" autocomplete="new-password" />
          </label>
          <div>
            <button class="v2-btn primary" type="submit">Alterar Senha</button>
          </div>
        </form>
      </template>

      <!-- 5. Zona de Perigo -->
      <template v-else-if="activeSection === 'danger'">
        <h2 class="v2-card-title v2-tone-red">Zona de Perigo</h2>
        <p class="v2-card-sub" style="margin-bottom:1rem">
          Ações irreversíveis na sua base de lançamentos.
        </p>

        <div class="v2-danger-box">
          <div style="display:flex;align-items:flex-start;gap:0.65rem">
            <AppIcon name="alert" :size="20" class="v2-tone-red" />
            <div>
              <strong style="color:var(--v2-text)">Apagar todas as movimentações</strong>
              <p style="margin:0.25rem 0 0;font-size:0.83rem;color:var(--v2-text-2)">
                Remove permanentemente todas as <strong>{{ data.transactions.length }}</strong> movimentação(ões) cadastradas. Esta ação não pode ser desfeita.
              </p>
            </div>
          </div>
          <button
            class="v2-btn danger"
            type="button"
            :disabled="!data.transactions.length"
            @click="handleDeleteAllTransactions"
          >
            <AppIcon name="trash" :size="15" />
            <span>Apagar Todas as Movimentações</span>
          </button>
        </div>

        <div class="v2-danger-box" style="margin-top:1rem">
          <div style="display:flex;align-items:flex-start;gap:0.65rem">
            <AppIcon name="shield" :size="20" class="v2-tone-red" />
            <div>
              <strong style="color:var(--v2-text)">Excluir minha conta permanentemente (LGPD)</strong>
              <p style="margin:0.25rem 0 0;font-size:0.83rem;color:var(--v2-text-2)">
                Apaga sua conta de usuário e todos os registros associados (movimentações, contas, orçamentos, metas, ativos e histórico). Esta ação não pode ser desfeita.
              </p>
            </div>
          </div>
          <form class="v2-del-account-form" @submit.prevent="handleDeleteAccount">
            <input
              v-model="deletePassword"
              type="password"
              required
              minlength="6"
              placeholder="Confirme sua senha atual"
              autocomplete="current-password"
            />
            <button class="v2-btn danger" type="submit" :disabled="deletingAccount">
              <AppIcon name="trash" :size="15" />
              <span>{{ deletingAccount ? 'Excluindo...' : 'Excluir Minha Conta' }}</span>
            </button>
          </form>
        </div>
      </template>
    </section>
  </div>
</template>

<script setup>
import { ref, computed, inject, onMounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useDataStore } from '../stores/data.js'
import { useAppStore } from '../stores/app.js'
import { usePwaInstall } from '../composables/usePwaInstall.js'
import {
  isNativeApp,
  isNativeAndroid,
  checkNotificationAccess,
  openNotificationAccessSettings,
  getNativeNotificationDiagnostics,
  rebindNativeNotificationListener,
  requestPostNotificationsPermission,
  scanActiveNativeNotifications,
} from '../services/nativeNotifications.js'
import { checkAndApplyOtaUpdate, getInstalledOtaVersion } from '../services/otaUpdater.js'
import AppIcon from '../components/AppIcon.vue'
import { CATEGORY_ICON_CHOICES, getCategoryIconName } from '../utils/categoryIcons.js'
import { defaultCategoryTypes } from '../helpers.js'

const router = useRouter()
const data = useDataStore()
const app = useAppStore()
const confirm = inject('confirm')
const { canPromptInstall, isStandalone, installPwa } = usePwaInstall()

const enabledBanksLocal = ref(['nubank', 'inter', 'itau', 'c6', 'mercadopago'])
const deletePassword = ref('')
const deletingAccount = ref(false)
const nativeApp = isNativeApp()
const nativeAndroid = isNativeAndroid()
const nativeAccessGranted = ref(false)
const nativeDiag = ref(null)
const checkingOta = ref(false)
const otaVersion = ref(getInstalledOtaVersion())

async function handleCheckOta() {
  if (checkingOta.value) return
  checkingOta.value = true
  try {
    const res = await checkAndApplyOtaUpdate({ silent: false })
    otaVersion.value = getInstalledOtaVersion()
    app.showMessage(res.message, res.status === 'error' ? 'error' : (res.status === 'updated' ? 'success' : 'info'))
  } finally {
    checkingOta.value = false
  }
}

function reopenOnboarding() {
  window.dispatchEvent(new CustomEvent('gofund-open-onboarding'))
}

async function refreshNativeDiag(doRebind = false) {
  if (!nativeAndroid) return
  if (doRebind) {
    await requestPostNotificationsPermission()
    await rebindNativeNotificationListener()
    await data.fetchInboxSettings()
  }
  const status = await checkNotificationAccess()
  nativeAccessGranted.value = status.granted
  nativeDiag.value = await getNativeNotificationDiagnostics()
}

onMounted(async () => {
  const s = await data.fetchInboxSettings()
  if (Array.isArray(s?.enabledBanks)) {
    enabledBanksLocal.value = [...s.enabledBanks]
  }
  if (nativeAndroid) {
    await refreshNativeDiag(true)
  }
})

async function handleNativePermission() {
  const ok = await confirm({
    title: 'Permissão de Acesso às Notificações (Android)',
    message: 'Para registrar seus gastos automaticamente, o GoFund precisa ler apenas notificações dos aplicativos bancários autorizados na lista abaixo. Mensagens pessoais (WhatsApp, SMS, redes sociais) são ignoradas localmente no aparelho e nunca são enviadas ao servidor.',
    confirmLabel: 'Abrir Configurações do Android',
    tone: 'info',
  })
  if (!ok) return
  await openNotificationAccessSettings()
  setTimeout(() => refreshNativeDiag(true), 1500)
}

watch(() => data.inboxSettings, (s) => {
  if (Array.isArray(s?.enabledBanks)) {
    enabledBanksLocal.value = [...s.enabledBanks]
  }
})

function toggleBank(bankId) {
  if (enabledBanksLocal.value.includes(bankId)) {
    enabledBanksLocal.value = enabledBanksLocal.value.filter(b => b !== bankId)
  } else {
    enabledBanksLocal.value = [...enabledBanksLocal.value, bankId]
  }
}

async function saveBankWhitelist() {
  await data.saveInboxSettings({
    captureEnabled: true,
    enabledBanks: enabledBanksLocal.value,
  })
  await refreshNativeDiag(false)
}

async function handleScanActiveBar() {
  const res = await scanActiveNativeNotifications()
  if (!res.connected) {
    app.showMessage('Serviço ainda desconectado. Toque em Reconectar ou verifique a permissão.', 'info')
    return
  }
  setTimeout(async () => {
    await data.fetchInbox()
    await refreshNativeDiag(false)
  }, 1200)
  app.showMessage(
    res.scanned > 0
      ? `${res.scanned} notificação(ões) bancária(s) verificada(s) na barra.`
      : 'Nenhuma notificação bancária ativa na barra agora.',
    'info',
  )
}

async function copyInboxToken() {
  const tok = data.inboxSettings?.inboxToken
  if (!tok) return
  try {
    await navigator.clipboard.writeText(tok)
    app.showMessage('Token copiado para a área de transferência.', 'success')
  } catch {
    app.showMessage('Não foi possível copiar automaticamente.', 'info')
  }
}

async function handleDeleteAccount() {
  if (!deletePassword.value || deletingAccount.value) return
  const ok = await confirm({
    title: 'Excluir conta permanentemente?',
    message: 'Todos os seus dados financeiros serão apagados de forma irreversível. Deseja continuar?',
    confirmLabel: 'Excluir conta',
    tone: 'danger',
  })
  if (!ok) return
  deletingAccount.value = true
  try {
    const deleted = await data.deleteMyAccount(deletePassword.value)
    if (deleted) router.push('/')
  } finally {
    deletingAccount.value = false
    deletePassword.value = ''
  }
}

const activeSection = ref('mobile')
const sections = [
  { id: 'mobile', label: 'Aparência & App Mobile', icon: 'smartphone' },
  { id: 'categories', label: 'Categorias Personalizadas', icon: 'tag' },
  { id: 'kpis', label: 'KPIs e Atalhos', icon: 'sliders' },
  { id: 'security', label: 'Conta e Segurança', icon: 'shield' },
  { id: 'danger', label: 'Zona de Perigo', icon: 'trash', danger: true },
]

async function handlePwaInstall() {
  const res = await installPwa()
  if (res === 'installed') app.showMessage('GoFund instalado com sucesso.', 'success')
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
    title: 'Parear transferências antigas',
    message: 'Deseja tentar parear transferências antigas entre contas próprias agora?',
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
    let msg = paired > 0 ? `${paired} transferência(s) interna(s) identificada(s).` : 'Nenhum novo par encontrado.'
    if (updated > 0) msg += ` ${updated} registro(s) atualizado(s).`
    if (failed > 0) msg += ` ${failed} falha(s).`
    app.showMessage(msg, failed > 0 ? 'info' : (updated > 0 ? 'success' : 'info'))
  } catch (e) {
    app.showMessage(`Falha ao parear transferências. (${e.message || ''})`, 'error')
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

const pw = ref({ current: '', newPw: '', confirm: '' })
function handleChangePassword() {
  if (!pw.value.current) { app.showMessage('Informe a senha atual.', 'error'); return }
  if (pw.value.newPw.length < 8) { app.showMessage('Nova senha deve ter no mínimo 8 caracteres.', 'error'); return }
  if (pw.value.newPw !== pw.value.confirm) { app.showMessage('As senhas não conferem.', 'error'); return }
  if (!/[a-zA-Z]/.test(pw.value.newPw) || !/\d/.test(pw.value.newPw)) { app.showMessage('Nova senha deve conter letras e números.', 'error'); return }
  data.changePassword(pw.value.current, pw.value.newPw).then(ok => {
    if (ok) pw.value = { current: '', newPw: '', confirm: '' }
  })
}

const allCategories = computed(() => {
  const catMap = new Map()
  data.categories.forEach(c => catMap.set(c.name.toLowerCase(), { ...c, isCustom: true }))
  const usedCats = new Set(data.transactions.map(t => t.category).filter(Boolean))
  usedCats.forEach(name => {
    const key = name.toLowerCase()
    if (!catMap.has(key)) {
      catMap.set(key, {
        id: null,
        name: key === 'acoes' ? 'Ações' : name,
        type: defaultCategoryTypes[key] || 'todas',
        icon: getCategoryIconName(name),
        isCustom: false,
      })
    }
  })
  return [...catMap.values()].sort((a, b) => a.name.localeCompare(b.name, 'pt-BR'))
})

const catForm = ref({ name: '', type: 'todas', icon: 'tag' })
const editingCatId = computed(() => data.editingCategoryId)

function handleCategorySubmit() {
  data.saveCategory({ name: catForm.value.name, type: catForm.value.type, icon: catForm.value.icon || 'tag' }).then(ok => {
    if (ok) resetCatForm()
  })
}
function resetCatForm() { catForm.value = { name: '', type: 'todas', icon: 'tag' }; data.editingCategoryId = null }
function editCategory(c) {
  data.editingCategoryId = c.id
  catForm.value = { name: c.name, type: c.type || 'todas', icon: getCategoryIconName(c.name, c.icon) }
}
function cancelCatEdit() { resetCatForm() }
async function deleteCategory(c) {
  const ok = await confirm({ title: 'Excluir categoria', message: `Excluir a categoria "${c.name}"?`, confirmLabel: 'Excluir', tone: 'danger' })
  if (!ok) return
  data.deleteCategory(c.id)
}
</script>

<style scoped>
.v2-settings-grid {
  display: grid;
  grid-template-columns: 245px minmax(0, 1fr);
  gap: 1.15rem;
  align-items: start;
}
@media (max-width: 900px) {
  .v2-settings-grid { grid-template-columns: 1fr; }
}
.v2-settings-nav {
  padding: 0.65rem;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}
.v2-snav-btn {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.65rem 0.8rem;
  border-radius: 10px;
  border: 0;
  background: transparent;
  color: var(--v2-text-2);
  font-family: inherit;
  font-size: 0.85rem;
  font-weight: 600;
  cursor: pointer;
  text-align: left;
}
.v2-snav-btn:hover { background: var(--v2-surface-hover); color: var(--v2-text); }
.v2-snav-btn.is-active { background: var(--v2-primary-soft); color: var(--v2-primary); font-weight: 700; }
.v2-snav-btn.danger { color: var(--v2-red); }
.v2-snav-btn.danger.is-active { background: var(--v2-red-soft); color: var(--v2-red); }

.v2-set-block {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 1rem;
  border-radius: 12px;
  background: var(--v2-surface-2);
  border: 1px solid var(--v2-border);
  margin-bottom: 0.85rem;
  flex-wrap: wrap;
}
.v2-set-block strong { font-size: 0.9rem; color: var(--v2-text); }
.v2-set-block p { margin: 0.2rem 0 0; font-size: 0.8rem; color: var(--v2-text-3); }
.v2-install-tips { margin-top: 0.65rem; padding-top: 0.65rem; border-top: 1px solid var(--v2-border); display: flex; flex-direction: column; gap: 0.3rem; }
.v2-install-tips p { margin: 0; font-size: 0.8rem; color: var(--v2-text-2); }

.v2-cat-form { display: flex; flex-direction: column; gap: 0.85rem; margin-bottom: 1.25rem; }
.v2-cat-row { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 0.75rem; }
@media (max-width: 600px) { .v2-cat-row { grid-template-columns: 1fr; } }
.v2-field { display: flex; flex-direction: column; gap: 0.3rem; }
.v2-field > span { font-size: 0.78rem; font-weight: 700; color: var(--v2-text-2); }

.v2-icon-picker { display: flex; flex-wrap: wrap; gap: 0.4rem; }
.v2-icon-choice {
  width: 36px;
  height: 36px;
  border-radius: 9px;
  border: 1px solid var(--v2-border);
  background: var(--v2-surface-2);
  color: var(--v2-text-2);
  display: grid;
  place-items: center;
  cursor: pointer;
}
.v2-icon-choice.active {
  background: var(--v2-primary);
  border-color: var(--v2-primary);
  color: #fff;
}

.v2-cats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 0.65rem;
}
.v2-cat-card {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  padding: 0.65rem 0.75rem;
  border-radius: 12px;
  background: var(--v2-surface-2);
  border: 1px solid var(--v2-border);
}
.v2-cat-ic {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  background: var(--v2-primary-soft);
  color: var(--v2-primary);
  display: grid;
  place-items: center;
  flex-shrink: 0;
}
.v2-cat-name { display: block; font-size: 0.85rem; color: var(--v2-text); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.v2-cat-type { font-size: 0.73rem; color: var(--v2-text-3); }

.v2-shortcuts { display: grid; grid-template-columns: repeat(auto-fill, minmax(210px, 1fr)); gap: 0.55rem; }
.v2-sc-row {
  display: flex; align-items: center; gap: 0.6rem; padding: 0.55rem 0.75rem;
  border-radius: 10px; background: var(--v2-surface-2); border: 1px solid var(--v2-border); font-size: 0.82rem; color: var(--v2-text-2);
}
.v2-sc-row kbd {
  padding: 0.15rem 0.45rem; border-radius: 6px; background: var(--v2-surface); border: 1px solid var(--v2-border-strong);
  font-family: 'JetBrains Mono', monospace; font-size: 0.74rem; font-weight: 700; color: var(--v2-text);
}

.v2-sec-form { max-width: 420px; display: flex; flex-direction: column; gap: 0.85rem; }
.v2-danger-box {
  padding: 1.1rem;
  border-radius: 14px;
  background: var(--v2-red-soft);
  border: 1px solid rgba(220, 38, 38, 0.25);
  display: flex;
  flex-direction: column;
  gap: 0.9rem;
  align-items: flex-start;
}
.v2-set-block.is-col {
  display: flex;
  flex-direction: column;
  flex-wrap: nowrap;
  align-items: stretch;
  justify-content: flex-start;
  gap: 0.85rem;
}
.v2-set-head-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  flex-wrap: wrap;
}
.v2-set-head-actions,
.v2-diag-actions {
  display: flex;
  gap: 0.45rem;
  flex-wrap: wrap;
  max-width: 100%;
}
.v2-diag-box {
  padding: 0.8rem 0.9rem;
  border-radius: 12px;
  background: var(--v2-surface);
  border: 1px solid var(--v2-border);
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
}
.v2-diag-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  flex-wrap: wrap;
}
.v2-diag-pills {
  display: flex;
  gap: 0.4rem;
  flex-wrap: wrap;
}
.v2-diag-line {
  margin: 0;
  font-size: 0.74rem;
  line-height: 1.45;
  color: var(--v2-text-2);
  word-break: break-word;
}
.v2-banks-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(225px, 1fr));
  grid-auto-rows: max-content;
  align-items: start;
  gap: 0.55rem;
  width: 100%;
}
.v2-bank-toggle {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.55rem;
  padding: 0.65rem 0.8rem;
  height: auto;
  min-height: 58px;
  width: 100%;
  border-radius: 11px;
  border: 1px solid var(--v2-border);
  background: var(--v2-surface);
  cursor: pointer;
  text-align: left;
  transition: border-color 0.14s ease, background 0.14s ease;
}
.v2-bank-toggle:hover { background: var(--v2-surface-hover); }
.v2-bank-toggle.active { border-color: var(--v2-green); }
.v2-bank-meta { min-width: 0; flex: 1; }
.v2-bank-toggle strong { display: block; font-size: 0.83rem; line-height: 1.25; color: var(--v2-text); }
.v2-bank-toggle small { display: block; font-size: 0.68rem; line-height: 1.3; color: var(--v2-text-3); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.v2-token-box {
  padding: 0.65rem 0.8rem;
  border-radius: 10px;
  background: var(--v2-surface);
  border: 1px solid var(--v2-border);
  font-size: 0.74rem;
  color: var(--v2-text-2);
  word-break: break-all;
}
.v2-del-account-form {
  display: flex;
  gap: 0.6rem;
  flex-wrap: wrap;
  width: 100%;
  max-width: 460px;
}
.v2-del-account-form input { flex: 1; min-width: 200px; }
</style>
