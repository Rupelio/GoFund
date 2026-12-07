<script setup>
import { useRouter } from 'vue-router'
import { useAppStore } from '../stores/app.js'
import AppIcon from '../components/AppIcon.vue'

const router = useRouter()
const app = useAppStore()
</script>

<template>
  <div class="legal-root">
    <header class="legal-header">
      <div class="legal-container legal-header-inner">
        <RouterLink to="/apresentacao" class="legal-brand">
          <img src="/logo-mark.png" alt="GoFund" width="28" height="28" />
          <span>GOFUND</span>
        </RouterLink>
        <div style="display:flex;align-items:center;gap:0.5rem">
          <button class="v2-icon-btn" type="button" aria-label="Alternar tema" @click="app.toggleTheme">
            <AppIcon :name="app.theme === 'dark' ? 'sun' : 'moon'" :size="16" />
          </button>
          <button class="v2-btn sm" type="button" @click="router.push('/')">
            <AppIcon name="chevronLeft" :size="14" />
            <span class="legal-back-full">Voltar para gofund.com.br</span>
            <span class="legal-back-short">Voltar</span>
          </button>
        </div>
      </div>
    </header>

    <main class="legal-container legal-body">
      <span class="legal-kicker">TERMOS DE USO</span>
      <h1 class="legal-title">Termos de Uso do GoFund</h1>
      <p class="legal-meta">Última atualização: Dezembro de 2026 • gofund.com.br e br.com.gofund.app</p>

      <article class="v2-card legal-card">
        <h2>1. Finalidade do Serviço</h2>
        <p>
          O GoFund é uma ferramenta de organização financeira pessoal. Projeções, cálculos de rentabilidade estimada
          (Selic/CDI/IPCA) e respostas do Assistente IA têm caráter estritamente informativo e educacional, não
          constituindo recomendação de investimento, consultoria financeira ou assessoria tributária.
        </p>
      </article>

      <article class="v2-card legal-card">
        <h2>2. Responsabilidade da Conta</h2>
        <p>
          Você é responsável pela confidencialidade das suas credenciais de acesso e pela veracidade dos lançamentos
          registrados ou importados na plataforma.
        </p>
      </article>

      <article class="v2-card legal-card">
        <h2>3. Privacidade e Encerramento</h2>
        <p>
          O tratamento de dados segue integralmente nossa <RouterLink to="/privacidade" style="color:var(--v2-primary);font-weight:700">Política de Privacidade</RouterLink>.
          Você pode encerrar sua conta e apagar permanentemente todos os seus dados a qualquer momento em Configurações.
        </p>
      </article>
    </main>
  </div>
</template>

<style scoped>
.legal-root { min-height: 100vh; background: var(--v2-bg); color: var(--v2-text); overflow-x: hidden; }
.legal-container { width: 100%; max-width: 920px; margin: 0 auto; padding: 0 1.25rem; }
.legal-header { background: var(--v2-surface); border-bottom: 1px solid var(--v2-border); position: sticky; top: 0; z-index: 30; }
.legal-header-inner { height: 66px; display: flex; align-items: center; justify-content: space-between; gap: 0.55rem; }
.legal-brand {
  display: inline-flex; align-items: center; gap: 0.5rem; text-decoration: none;
  color: var(--v2-text); font-family: 'Orbitron', sans-serif; font-weight: 800; font-size: 0.94rem; letter-spacing: 0.07em;
}
.legal-back-short { display: none; }
.legal-body { padding-top: 2.5rem; padding-bottom: 4rem; display: flex; flex-direction: column; gap: 1.1rem; overflow-wrap: anywhere; }
.legal-kicker { font-size: 0.74rem; font-weight: 800; letter-spacing: 0.08em; color: var(--v2-primary); }
.legal-title { margin: 0; font-size: clamp(1.65rem, 3.5vw, 2.2rem); font-weight: 800; color: var(--v2-text); }
.legal-meta { margin: 0 0 0.5rem; font-size: 0.84rem; color: var(--v2-text-3); }
.legal-card h2 { margin: 0 0 0.5rem; font-size: 1.02rem; font-weight: 800; color: var(--v2-text); }
.legal-card p { margin: 0; font-size: 0.9rem; line-height: 1.62; color: var(--v2-text-2); }
@media (max-width: 560px) {
  .legal-container { padding: 0 0.9rem; }
  .legal-back-full { display: none; }
  .legal-back-short { display: inline; }
}
</style>
