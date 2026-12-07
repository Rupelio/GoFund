<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useAuthStore } from '../stores/auth.js'
import { useDataStore } from '../stores/data.js'
import { useAppStore } from '../stores/app.js'
import AppIcon from './AppIcon.vue'
import { formatCurrency } from '../helpers.js'
import { isNativeAndroid, openNotificationAccessSettings } from '../services/nativeNotifications.js'

const props = defineProps({
  open: { type: Boolean, default: false },
})
const emit = defineEmits(['close', 'trigger-import'])

const auth = useAuthStore()
const data = useDataStore()
const app = useAppStore()

const step = ref(1)
const saving = ref(false)
const nativeAndroid = isNativeAndroid()
const createdCount = ref(0)
const createdTotalBalance = ref(0)

const BANK_PRESETS = [
  { id: 'nubank', name: 'Nubank', type: 'corrente', color: '#820AD1' },
  { id: 'itau', name: 'Itaú', type: 'corrente', color: '#EC7000' },
  { id: 'inter', name: 'Banco Inter', type: 'corrente', color: '#FF7A00' },
  { id: 'santander', name: 'Santander', type: 'corrente', color: '#CC0000' },
  { id: 'bradesco', name: 'Bradesco', type: 'corrente', color: '#CC092F' },
  { id: 'bb', name: 'Banco do Brasil', type: 'corrente', color: '#F59E0B' },
  { id: 'c6', name: 'C6 Bank', type: 'corrente', color: '#1F2937' },
  { id: 'caixa', name: 'Caixa', type: 'corrente', color: '#005CA9' },
  { id: 'mercadopago', name: 'Mercado Pago', type: 'corrente', color: '#009EE3' },
  { id: 'carteira', name: 'Carteira / Dinheiro', type: 'carteira', color: '#059669' },
]

const EXPORT_GUIDES = [
  { bank: 'Nubank', path: 'App → Conta → Extrato → Exportar (OFX ou CSV)' },
  { bank: 'Santander', path: 'Internet Banking → Conta Corrente → Extrato → Exportar OFX ou CSV' },
  { bank: 'Itaú', path: 'Site/App → Extrato → Salvar em OFX ou CSV' },
  { bank: 'Bradesco', path: 'Internet Banking → Saldos e Extratos → Salvar como OFX ou CSV' },
  { bank: 'Banco Inter', path: 'App/Web → Extrato → Exportar (OFX ou CSV)' },
  { bank: 'Banco do Brasil', path: 'Autoatendimento → Extrato → Salvar arquivo OFX ou CSV' },
]

const selectedBanks = ref([
  { id: 'nubank', name: 'Nubank', type: 'corrente', color: '#820AD1', balance: 0 },
])

function isPresetSelected(id) {
  return selectedBanks.value.some(b => b.id === id)
}

function togglePreset(preset) {
  if (isPresetSelected(preset.id)) {
    selectedBanks.value = selectedBanks.value.filter(b => b.id !== preset.id)
  } else {
    selectedBanks.value.push({ ...preset, balance: 0 })
  }
}

const totalPreviewBalance = computed(() =>
  selectedBanks.value
    .filter(b => b.type !== 'credito')
    .reduce((sum, b) => sum + (Number(b.balance) || 0), 0),
)

function markCompleted() {
  const uid = auth.user?.id || 'default'
  try {
    localStorage.setItem(`gf_onboarding_done_${uid}`, '1')
  } catch {
    // ignore storage quota
  }
}

function skipAndClose() {
  markCompleted()
  step.value = 1
  emit('close')
}

async function saveStep1Accounts() {
  if (saving.value) return
  saving.value = true
  try {
    let created = 0
    let totalBal = 0
    const existingNames = new Set(data.accounts.map(a => String(a.name || '').trim().toLowerCase()))
    const enabledBankIds = []

    for (const item of selectedBanks.value) {
      const cleanName = String(item.name || '').trim()
      if (!cleanName) continue
      const bal = Number(item.balance) || 0
      if (!existingNames.has(cleanName.toLowerCase())) {
        const res = await data.saveAccountDirect({
          name: cleanName,
          type: item.type || 'corrente',
          initialBalance: bal,
          color: item.color || '#4F46E5',
        })
        if (res?.id) {
          created++
          if (item.type !== 'credito') totalBal += bal
        }
      }
      if (item.id && item.id !== 'carteira') enabledBankIds.push(item.id)
    }

    if (enabledBankIds.length) {
      await data.saveInboxSettings({
        captureEnabled: true,
        enabledBanks: enabledBankIds,
      })
    }

    createdCount.value = created
    createdTotalBalance.value = totalBal
    step.value = 2
  } finally {
    saving.value = false
  }
}

async function handleEnableAndroidNotifs() {
  await openNotificationAccessSettings()
}

function handleStartImport() {
  markCompleted()
  emit('close')
  emit('trigger-import')
}

function finishOnboarding() {
  markCompleted()
  app.showMessage('Configuração inicial concluída! Bem-vindo ao GoFund.', 'success')
  step.value = 1
  emit('close')
}

function handleEsc(e) {
  if (e.key === 'Escape' && props.open) {
    skipAndClose()
  }
}

onMounted(() => window.addEventListener('keydown', handleEsc))
onUnmounted(() => window.removeEventListener('keydown', handleEsc))
</script>

<template>
  <Teleport to="body">
    <div v-if="open" class="v2-ob-backdrop" @click.self="skipAndClose">
      <section class="v2-ob-modal" role="dialog" aria-modal="true" aria-label="Configuração inicial do GoFund">
        <header class="v2-ob-head">
          <div style="display:flex;align-items:center;gap:0.6rem">
            <img src="/logo-mark.png" alt="GoFund" width="28" height="28" style="width:28px;height:28px;object-fit:contain" />
            <div>
              <h2 class="v2-ob-title">Comece em 60 segundos</h2>
              <p class="v2-ob-sub">Passo {{ step }} de 3 — sem planilhas e sem precisar importar anos de passado</p>
            </div>
          </div>
          <button type="button" class="v2-icon-btn" aria-label="Fechar" @click="skipAndClose">
            <AppIcon name="x" :size="16" />
          </button>
        </header>

        <div class="v2-ob-stepper" aria-hidden="true">
          <span :class="{ active: step >= 1 }"></span>
          <span :class="{ active: step >= 2 }"></span>
          <span :class="{ active: step >= 3 }"></span>
        </div>

        <!-- STEP 1: Marco Zero (Accounts + Today's Balance) -->
        <div v-if="step === 1" class="v2-ob-body">
          <p class="v2-ob-lead">
            <strong>1. Selecione os bancos que você usa hoje</strong> e informe o saldo atual de cada conta. A partir de hoje, seus novos gastos entram automaticamente.
          </p>

          <div class="v2-ob-chips">
            <button
              v-for="p in BANK_PRESETS"
              :key="p.id"
              type="button"
              class="v2-ob-chip"
              :class="{ active: isPresetSelected(p.id) }"
              @click="togglePreset(p)"
            >
              <AppIcon v-if="isPresetSelected(p.id)" name="check" :size="12" />
              <span>{{ p.name }}</span>
            </button>
          </div>

          <div v-if="selectedBanks.length" class="v2-ob-list">
            <div v-for="b in selectedBanks" :key="b.id" class="v2-ob-acc-row">
              <div class="v2-ob-acc-name">
                <span class="v2-ob-dot" :style="{ background: b.color }"></span>
                <strong>{{ b.name }}</strong>
              </div>
              <select v-model="b.type" class="v2-ob-type" aria-label="Tipo da conta">
                <option value="corrente">Conta Corrente</option>
                <option value="poupanca">Poupança</option>
                <option value="credito">Cartão de Crédito</option>
                <option value="investimento">Corretora</option>
                <option value="carteira">Carteira</option>
              </select>
              <label class="v2-ob-bal">
                <span>Saldo hoje (R$)</span>
                <input v-model.number="b.balance" type="number" step="0.01" placeholder="0,00" />
              </label>
            </div>
          </div>

          <div v-if="selectedBanks.length" class="v2-ob-total">
            <span>Saldo líquido inicial:</span>
            <strong class="v2-mono">{{ formatCurrency(totalPreviewBalance) }}</strong>
          </div>

          <footer class="v2-ob-foot">
            <button type="button" class="v2-btn" @click="skipAndClose">Fazer depois</button>
            <button type="button" class="v2-btn primary" :disabled="saving || !selectedBanks.length" @click="saveStep1Accounts">
              <span>{{ saving ? 'Salvando contas...' : 'Salvar contas e continuar' }}</span>
              <AppIcon name="chevronRight" :size="15" />
            </button>
          </footer>
        </div>

        <!-- STEP 2: How to bring expenses (Auto Notifications vs OFX/CSV Import) -->
        <div v-else-if="step === 2" class="v2-ob-body">
          <p class="v2-ob-lead">
            <strong>2. Como você prefere trazer suas movimentações?</strong> Você pode combinar os dois jeitos quando quiser.
          </p>

          <div class="v2-ob-cards">
            <article class="v2-ob-opt">
              <div class="v2-ob-opt-head">
                <span class="v2-ob-opt-ic green"><AppIcon name="bell" :size="17" /></span>
                <div>
                  <strong>A partir de hoje (Automático)</strong>
                  <p>Cada Pix ou compra no cartão cai direto na Caixa de Entrada do GoFund. Zero trabalho manual.</p>
                </div>
              </div>
              <button v-if="nativeAndroid" type="button" class="v2-btn soft-primary sm" @click="handleEnableAndroidNotifs">
                <AppIcon name="shield" :size="14" />
                <span>Ativar leitura de notificações</span>
              </button>
              <span v-else class="v2-badge green">Bancos já habilitados na sua Whitelist</span>
            </article>

            <article class="v2-ob-opt">
              <div class="v2-ob-opt-head">
                <span class="v2-ob-opt-ic primary"><AppIcon name="upload" :size="17" /></span>
                <div>
                  <strong>Trazer últimos 30–90 dias (OFX ou CSV)</strong>
                  <p>Aceitamos <strong>.OFX</strong> (recomendado — padrão oficial dos bancos) e <strong>.CSV</strong> de Santander, Bradesco, Itaú, BB, Inter, Nubank, Caixa e C6.</p>
                </div>
              </div>
              <button type="button" class="v2-btn primary sm" @click="handleStartImport">
                <AppIcon name="upload" :size="14" />
                <span>Importar extrato (.OFX / .CSV) agora</span>
              </button>
              <details class="v2-ob-guide">
                <summary>Onde baixar o extrato no meu banco?</summary>
                <ul>
                  <li v-for="g in EXPORT_GUIDES" :key="g.bank">
                    <strong>{{ g.bank }}:</strong> {{ g.path }}
                  </li>
                </ul>
              </details>
            </article>
          </div>

          <footer class="v2-ob-foot">
            <button type="button" class="v2-btn" @click="step = 1">
              <AppIcon name="chevronLeft" :size="15" />
              <span>Voltar</span>
            </button>
            <button type="button" class="v2-btn primary" @click="step = 3">
              <span>Continuar</span>
              <AppIcon name="chevronRight" :size="15" />
            </button>
          </footer>
        </div>

        <!-- STEP 3: All Set -->
        <div v-else class="v2-ob-body v2-ob-done">
          <div class="v2-ob-done-ic">
            <AppIcon name="check" :size="26" />
          </div>
          <h3>Tudo pronto para começar!</h3>
          <p class="v2-ob-lead" style="text-align:center">
            Criamos <strong>{{ createdCount }}</strong> conta(s) com saldo inicial de
            <strong class="v2-mono">{{ formatCurrency(createdTotalBalance) }}</strong>.
            Você pode importar extratos OFX/CSV ou adicionar contas a qualquer momento.
          </p>

          <footer class="v2-ob-foot" style="justify-content:center;width:100%">
            <button type="button" class="v2-btn primary" @click="finishOnboarding">
              <span>Ir para meu Dashboard</span>
              <AppIcon name="chevronRight" :size="15" />
            </button>
          </footer>
        </div>
      </section>
    </div>
  </Teleport>
</template>

<style scoped>
.v2-ob-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(11, 15, 26, 0.65);
  backdrop-filter: blur(4px);
  z-index: 2100;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 1rem;
}
.v2-ob-modal {
  width: min(640px, 100%);
  max-height: 92vh;
  overflow-y: auto;
  background: var(--v2-surface);
  border: 1px solid var(--v2-border);
  border-radius: 22px;
  padding: 1.35rem 1.45rem;
  box-shadow: var(--v2-shadow-lg);
  display: flex;
  flex-direction: column;
  gap: 1rem;
}
.v2-ob-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 0.75rem;
}
.v2-ob-title { margin: 0; font-size: 1.12rem; font-weight: 800; color: var(--v2-text); }
.v2-ob-sub { margin: 0.15rem 0 0; font-size: 0.78rem; color: var(--v2-text-3); }
.v2-ob-stepper {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 0.4rem;
}
.v2-ob-stepper span {
  height: 4px;
  border-radius: 999px;
  background: var(--v2-border);
}
.v2-ob-stepper span.active { background: var(--v2-primary); }
.v2-ob-body { display: flex; flex-direction: column; gap: 0.9rem; }
.v2-ob-lead { margin: 0; font-size: 0.87rem; line-height: 1.5; color: var(--v2-text-2); }
.v2-ob-lead strong { color: var(--v2-text); }
.v2-ob-chips { display: flex; flex-wrap: wrap; gap: 0.4rem; }
.v2-ob-chip {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  padding: 0.38rem 0.72rem;
  border-radius: 999px;
  border: 1px solid var(--v2-border);
  background: var(--v2-surface-2);
  color: var(--v2-text-2);
  font-family: inherit;
  font-size: 0.78rem;
  font-weight: 700;
  cursor: pointer;
}
.v2-ob-chip.active {
  background: var(--v2-primary);
  border-color: var(--v2-primary);
  color: #fff;
}
.v2-ob-list { display: flex; flex-direction: column; gap: 0.55rem; max-height: 250px; overflow-y: auto; }
.v2-ob-acc-row {
  display: grid;
  grid-template-columns: minmax(110px, 1fr) 150px 140px;
  align-items: end;
  gap: 0.55rem;
  padding: 0.65rem 0.75rem;
  border-radius: 12px;
  background: var(--v2-surface-2);
  border: 1px solid var(--v2-border);
}
.v2-ob-acc-name { display: flex; align-items: center; gap: 0.45rem; font-size: 0.85rem; color: var(--v2-text); padding-bottom: 0.55rem; }
.v2-ob-dot { width: 10px; height: 10px; border-radius: 999px; flex-shrink: 0; }
.v2-ob-type,
.v2-ob-bal input {
  width: 100%;
  height: 36px;
  border-radius: 9px;
  border: 1px solid var(--v2-border);
  background-color: var(--v2-surface);
  color: var(--v2-text);
  padding: 0 0.6rem;
  font-family: inherit;
  font-size: 0.82rem;
}
.v2-ob-bal { display: flex; flex-direction: column; gap: 0.2rem; }
.v2-ob-bal span { font-size: 0.7rem; font-weight: 700; color: var(--v2-text-3); }
.v2-ob-total {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0.65rem 0.85rem;
  border-radius: 10px;
  background: var(--v2-primary-soft);
  color: var(--v2-primary);
  font-size: 0.84rem;
  font-weight: 700;
}
.v2-ob-cards { display: flex; flex-direction: column; gap: 0.75rem; }
.v2-ob-opt {
  padding: 0.95rem 1rem;
  border-radius: 14px;
  background: var(--v2-surface-2);
  border: 1px solid var(--v2-border);
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.65rem;
}
.v2-ob-opt-head { display: flex; align-items: flex-start; gap: 0.7rem; }
.v2-ob-opt-head > div > strong { display: block; font-size: 0.9rem; color: var(--v2-text); }
.v2-ob-opt-head p { margin: 0.2rem 0 0; font-size: 0.8rem; line-height: 1.45; color: var(--v2-text-2); }
.v2-ob-opt-ic {
  width: 34px; height: 34px; border-radius: 10px; display: grid; place-items: center; flex-shrink: 0;
}
.v2-ob-opt-ic.green { background: var(--v2-green-soft); color: var(--v2-green); }
.v2-ob-opt-ic.primary { background: var(--v2-primary-soft); color: var(--v2-primary); }
.v2-ob-guide { width: 100%; font-size: 0.77rem; color: var(--v2-text-2); }
.v2-ob-guide summary { cursor: pointer; font-weight: 700; color: var(--v2-primary); }
.v2-ob-guide ul { margin: 0.45rem 0 0; padding-left: 1.1rem; display: flex; flex-direction: column; gap: 0.25rem; }
.v2-ob-done { align-items: center; padding: 1rem 0 0.5rem; }
.v2-ob-done-ic {
  width: 56px; height: 56px; border-radius: 999px; background: var(--v2-green-soft); color: var(--v2-green);
  display: grid; place-items: center;
}
.v2-ob-done h3 { margin: 0; font-size: 1.15rem; font-weight: 800; color: var(--v2-text); }
.v2-ob-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.6rem;
  padding-top: 0.5rem;
  border-top: 1px solid var(--v2-border);
  flex-wrap: wrap;
}
@media (max-width: 640px) {
  .v2-ob-backdrop { align-items: flex-end; padding: 0; }
  .v2-ob-modal { border-bottom-left-radius: 0; border-bottom-right-radius: 0; width: 100%; padding: 1.1rem 1rem 1.35rem; }
  .v2-ob-acc-row { grid-template-columns: 1fr 1fr; }
  .v2-ob-acc-name { grid-column: 1 / -1; padding-bottom: 0; }
}
</style>
