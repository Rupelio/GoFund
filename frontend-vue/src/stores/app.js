import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

function getSystemPreferredTheme() {
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
  }
  return 'light'
}

function applyThemeToDom(mode) {
  if (typeof document === 'undefined') return
  document.documentElement.setAttribute('data-theme', mode)
  if (document.body) {
    document.body.setAttribute('data-theme', mode)
  }
}

export const useAppStore = defineStore('app', () => {
  // Current month in YYYY-MM format
  const now = new Date()
  const currentMonth = ref(
    `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`
  )

  // Theme: respect saved manual preference, otherwise follow user's OS color scheme
  const savedTheme = typeof localStorage !== 'undefined' ? localStorage.getItem('gf_theme') : null
  const themeSource = ref(savedTheme === 'dark' || savedTheme === 'light' ? 'manual' : 'system')
  const theme = ref(savedTheme === 'dark' || savedTheme === 'light' ? savedTheme : getSystemPreferredTheme())
  const neutralizeInternalTransfersInKpis = ref(
    typeof localStorage !== 'undefined' && localStorage.getItem('gf_kpi_neutralize_internal_transfers') === '1'
  )

  // Sidebar collapsed (mobile) & global new-transaction drawer trigger
  const sidebarOpen = ref(false)
  const newTransactionSignal = ref(0)
  const pendingNewTransaction = ref(false)

  // Global message
  const message = ref('')
  const messageType = ref('info') // info, success, error
  let messageTimer = null

  const monthLabel = computed(() => {
    const [y, m] = currentMonth.value.split('-')
    const date = new Date(Number(y), Number(m) - 1, 1)
    return date.toLocaleDateString('pt-BR', { month: 'long', year: 'numeric' })
  })

  function prevMonth() {
    const [y, m] = currentMonth.value.split('-').map(Number)
    const d = new Date(y, m - 2, 1)
    currentMonth.value = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
  }

  function nextMonth() {
    const [y, m] = currentMonth.value.split('-').map(Number)
    const d = new Date(y, m, 1)
    currentMonth.value = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
  }

  function setMonth(value) {
    currentMonth.value = value
  }

  function setTheme(mode) {
    if (mode === 'system') {
      themeSource.value = 'system'
      localStorage.removeItem('gf_theme')
      theme.value = getSystemPreferredTheme()
      applyThemeToDom(theme.value)
      return
    }
    const next = mode === 'dark' ? 'dark' : 'light'
    themeSource.value = 'manual'
    theme.value = next
    localStorage.setItem('gf_theme', next)
    applyThemeToDom(next)
  }

  function toggleTheme() {
    setTheme(theme.value === 'dark' ? 'light' : 'dark')
  }

  function requestNewTransaction() {
    pendingNewTransaction.value = true
    newTransactionSignal.value += 1
  }

  function consumeNewTransaction() {
    if (!pendingNewTransaction.value) return false
    pendingNewTransaction.value = false
    return true
  }

  function setNeutralizeInternalTransfersInKpis(enabled) {
    const next = Boolean(enabled)
    neutralizeInternalTransfersInKpis.value = next
    localStorage.setItem('gf_kpi_neutralize_internal_transfers', next ? '1' : '0')
  }

  function toggleSidebar() {
    sidebarOpen.value = !sidebarOpen.value
  }

  function closeSidebar() {
    sidebarOpen.value = false
  }

  function showMessage(msg, type = 'info', duration = 4000) {
    message.value = msg
    messageType.value = type
    if (messageTimer) clearTimeout(messageTimer)
    messageTimer = setTimeout(() => { message.value = '' }, duration)
  }

  // Initialize theme immediately & react to OS theme changes when in 'system' mode
  applyThemeToDom(theme.value)
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    const mq = window.matchMedia('(prefers-color-scheme: dark)')
    const onOsChange = (e) => {
      if (themeSource.value === 'system') {
        theme.value = e.matches ? 'dark' : 'light'
        applyThemeToDom(theme.value)
      }
    }
    if (typeof mq.addEventListener === 'function') {
      mq.addEventListener('change', onOsChange)
    }
  }

  return {
    currentMonth, theme, themeSource, sidebarOpen, neutralizeInternalTransfersInKpis,
    message, messageType, monthLabel, newTransactionSignal, pendingNewTransaction,
    prevMonth, nextMonth, setMonth,
    setNeutralizeInternalTransfersInKpis,
    setTheme, toggleTheme, toggleSidebar, closeSidebar,
    requestNewTransaction, consumeNewTransaction,
    showMessage,
  }
})
