<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useAppStore } from '../../stores/app.js'
import { useAuthStore } from '../../stores/auth.js'
import { useDataStore } from '../../stores/data.js'
import AppIcon from '../AppIcon.vue'

const route = useRoute()
const app = useAppStore()
const auth = useAuthStore()
const data = useDataStore()

const greeting = computed(() => {
  const h = new Date().getHours()
  if (h < 12) return 'Bom dia'
  if (h < 18) return 'Boa tarde'
  return 'Boa noite'
})

const firstName = computed(() => {
  const raw = String(auth.userName || '').trim()
  return raw ? raw.split(/\s+/)[0] : 'Usuário'
})

const headerInfo = computed(() => {
  switch (route.name) {
    case 'dashboard': {
      const dd = data.dashboardData
      const spentPct = dd.income > 0 ? Math.round((dd.expense / dd.income) * 100) : null
      const sub = spentPct !== null
        ? `Você gastou ${spentPct}% das suas receitas em ${app.monthLabel}`
        : `Visão geral financeira de ${app.monthLabel}`
      return { title: `${greeting.value}, ${firstName.value}`, sub }
    }
    case 'transactions':
      return { title: 'Extrato', sub: 'Movimentações agrupadas por dia com busca e lançamento rápido.' }
    case 'accounts':
      return { title: 'Contas e Cartões', sub: 'Separação clara entre liquidez bancária e faturas de cartão.' }
    case 'budgets':
      return { title: 'Orçamentos', sub: 'Limites mensais e semanais ordenados por prioridade e ritmo diário.' }
    case 'goals':
      return { title: 'Metas Financeiras', sub: 'Acompanhe seus objetivos, prazos e aportes mensais.' }
    case 'investments':
      return { title: 'Investimentos', sub: 'Carteira de ativos, aportes e automação de extratos em abas.' }
    case 'installments':
      return { title: 'Plano de Parcelas', sub: 'Compromissos futuros no cartão e previsão de alívio nas faturas.' }
    case 'projection':
      return { title: 'Projeção Financeira', sub: 'Simulação de caixa e patrimônio com taxas oficiais Selic e CDI.' }
    case 'reports':
      return { title: 'Relatórios Mensais', sub: 'Resumo executivo, comparativo de meses e conciliação bancária.' }
    case 'settings':
      return { title: 'Configurações', sub: 'Preferências, categorias, segurança, aparência e app mobile.' }
    default:
      return { title: 'GoFund', sub: '' }
  }
})
</script>

<template>
  <header class="v2-topbar">
    <div class="v2-topbar-left">
      <div class="v2-mobile-header-brand">
        <img src="/logo-mark.png" alt="GoFund" width="26" height="26" style="width:26px;height:26px;object-fit:contain" />
      </div>
      <div style="min-width:0">
        <h1 class="v2-topbar-title">{{ headerInfo.title }}</h1>
        <p v-if="headerInfo.sub" class="v2-topbar-sub">{{ headerInfo.sub }}</p>
      </div>
    </div>

    <div class="v2-topbar-right">
      <div class="v2-month-pill" aria-label="Selecionar mês">
        <button type="button" title="Mês anterior (←)" aria-label="Mês anterior" @click="app.prevMonth">
          <AppIcon name="chevronLeft" :size="15" />
        </button>
        <input
          type="month"
          aria-label="Mês de referência"
          :value="app.currentMonth"
          @input="app.setMonth($event.target.value)"
        />
        <button type="button" title="Próximo mês (→)" aria-label="Próximo mês" @click="app.nextMonth">
          <AppIcon name="chevronRight" :size="15" />
        </button>
      </div>

      <slot name="actions" />
    </div>
  </header>

  <div
    v-if="app.message"
    class="v2-toast"
    :class="app.messageType"
    role="status"
    aria-live="polite"
  >
    <AppIcon
      :name="app.messageType === 'error' ? 'alert' : app.messageType === 'success' ? 'check' : 'info'"
      :size="16"
    />
    <span>{{ app.message }}</span>
  </div>
</template>
