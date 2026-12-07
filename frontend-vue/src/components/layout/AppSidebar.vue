<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth.js'
import { useAppStore } from '../../stores/app.js'
import { useDataStore } from '../../stores/data.js'
import { usePwaInstall } from '../../composables/usePwaInstall.js'
import AppIcon from '../AppIcon.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const app = useAppStore()
const data = useDataStore()
const { canPromptInstall, isStandalone, installPwa } = usePwaInstall()

const currentPage = computed(() => route.name)

const navGroups = [
  {
    label: 'DIA A DIA',
    items: [
      { name: 'dashboard', label: 'Início', icon: 'home' },
      { name: 'transactions', label: 'Extrato', icon: 'arrows' },
      { name: 'budgets', label: 'Orçamentos', icon: 'pie' },
    ],
  },
  {
    label: 'PATRIMÔNIO',
    items: [
      { name: 'accounts', label: 'Contas e Cartões', icon: 'card' },
      { name: 'goals', label: 'Metas', icon: 'target' },
      { name: 'investments', label: 'Investimentos', icon: 'trend' },
      { name: 'installments', label: 'Parcelas', icon: 'calendar' },
    ],
  },
  {
    label: 'PLANEJAMENTO',
    items: [
      { name: 'projection', label: 'Projeção', icon: 'chart' },
      { name: 'reports', label: 'Relatórios', icon: 'file' },
      { name: 'settings', label: 'Configurações', icon: 'settings' },
    ],
  },
]

function navigate(name) {
  router.push({ name })
  app.closeSidebar()
}

function openNewTransaction() {
  app.requestNewTransaction()
  if (route.name !== 'transactions') {
    router.push({ name: 'transactions' })
  }
  app.closeSidebar()
}

async function handleInstallClick() {
  const result = await installPwa()
  if (result === 'installed') {
    app.showMessage('GoFund instalado no seu dispositivo.', 'success')
  } else if (result === 'guide') {
    router.push({ name: 'settings', hash: '#instalar-app' })
    app.closeSidebar()
  }
}

function logout() {
  auth.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <aside class="sidebar v2-sidebar" :class="{ 'is-open': app.sidebarOpen }">
    <div class="v2-brand">
      <img
        src="/logo-mark.png"
        alt="GoFund"
        width="30"
        height="30"
        style="width:30px;height:30px;object-fit:contain;flex-shrink:0"
      />
      <p class="v2-brand-name">GOFUND</p>
    </div>

    <button class="v2-sidebar-cta" type="button" @click="openNewTransaction">
      <AppIcon name="plus" :size="16" :stroke-width="2.3" />
      <span>Novo Lançamento</span>
    </button>

    <nav class="v2-nav-scroll" aria-label="Navegação principal">
      <div v-for="group in navGroups" :key="group.label" class="v2-nav-group">
        <p class="v2-nav-label">{{ group.label }}</p>
        <a
          v-for="item in group.items"
          :key="item.name"
          href="#"
          class="v2-nav-item"
          :class="{ 'is-active': currentPage === item.name }"
          @click.prevent="navigate(item.name)"
        >
          <AppIcon :name="item.icon" :size="17" />
          <span>{{ item.label }}</span>
          <span v-if="item.name === 'dashboard' && data.inboxCount > 0" class="v2-nav-badge">{{ data.inboxCount }}</span>
        </a>
      </div>

      <div v-if="!isStandalone" class="v2-nav-group">
        <a href="#" class="v2-nav-item" @click.prevent="handleInstallClick">
          <AppIcon name="smartphone" :size="17" />
          <span>{{ canPromptInstall ? 'Instalar App' : 'Usar no Celular' }}</span>
        </a>
      </div>
    </nav>

    <div class="v2-sidebar-footer">
      <div class="v2-avatar">{{ auth.userInitial }}</div>
      <div class="v2-user-meta">
        <p class="v2-user-name">{{ auth.userName }}</p>
        <button class="v2-user-logout" type="button" @click="logout">
          <AppIcon name="logout" :size="12" />
          <span>Sair</span>
        </button>
      </div>
      <button
        class="v2-icon-btn"
        type="button"
        :title="app.theme === 'dark' ? 'Mudar para Modo Claro' : 'Mudar para Modo Escuro'"
        aria-label="Alternar tema"
        @click="app.toggleTheme"
      >
        <AppIcon :name="app.theme === 'dark' ? 'sun' : 'moon'" :size="16" />
      </button>
    </div>
  </aside>
</template>
