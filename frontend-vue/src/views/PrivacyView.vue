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
          <button
            class="v2-icon-btn"
            type="button"
            aria-label="Alternar tema"
            @click="app.toggleTheme"
          >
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
      <span class="legal-kicker">TRANSPARÊNCIA &amp; LGPD</span>
      <h1 class="legal-title">Política de Privacidade do GoFund</h1>
      <p class="legal-meta">
        Última atualização: Dezembro de 2026 • Aplicável à Web (<strong>gofund.com.br</strong>) e App Mobile (<strong>br.com.gofund.app</strong>)
      </p>

      <section class="legal-callout">
        <div class="legal-callout-head">
          <AppIcon name="shield" :size="18" />
          <strong>Compromisso de Privacidade sobre Notificações Bancárias (Android)</strong>
        </div>
        <p>
          Quando ativado voluntariamente pelo usuário, o leitor de notificações do GoFund opera com uma
          <strong>lista fechada (whitelist)</strong> contendo exclusivamente os aplicativos bancários selecionados
          por você (como Nubank, Inter, Itaú, Bradesco, Santander, Banco do Brasil, Caixa, C6 Bank, Mercado Pago,
          PicPay, XP e BTG). Mensagens pessoais de WhatsApp, Telegram, Instagram, SMS, e-mails e quaisquer outros
          aplicativos são ignoradas localmente no dispositivo e <strong>nunca</strong> são lidas, armazenadas ou
          enviadas aos nossos servidores.
        </p>
      </section>

      <article class="v2-card legal-card">
        <h2>1. Quais dados coletamos</h2>
        <p>
          Coletamos apenas os dados estritamente necessários para a gestão financeira pessoal: nome, e-mail de cadastro,
          senha protegida por hash criptográfico (bcrypt) e os registros financeiros que você cadastra ou importa
          (movimentações, contas, cartões, orçamentos, metas, ativos de investimento e notificações bancárias aprovadas).
        </p>
      </article>

      <article class="v2-card legal-card">
        <h2>2. Como usamos e protegemos suas informações</h2>
        <p>
          Todas as comunicações entre seu navegador/aplicativo e nossos servidores usam criptografia HTTPS/TLS.
          <strong>Nunca vendemos, alugamos ou compartilhamos</strong> seus dados financeiros com terceiros para fins
          publicitários, de crédito ou de perfilamento comercial.
        </p>
      </article>

      <article class="v2-card legal-card">
        <h2>3. Integrações opcionais (Taxas BCB e Assistente IA)</h2>
        <p>
          As taxas de referência Selic, CDI e IPCA são consultadas em APIs públicas oficiais do Banco Central do Brasil
          (BCB SGS) sem envio de dados pessoais. O Assistente Financeiro IA processa o resumo financeiro somente quando
          você opta por enviar uma pergunta no chat ou avaliar uma compra.
        </p>
      </article>

      <article class="v2-card legal-card">
        <h2>4. Seus direitos (LGPD) e Exclusão Definitiva de Conta</h2>
        <p>
          Em conformidade com a Lei Geral de Proteção de Dados (Lei nº 13.709/2018) e as políticas da Google Play e
          App Store, você pode exportar seus dados em CSV ou PDF a qualquer momento e solicitar a
          <strong>exclusão permanente e imediata da sua conta</strong> e de todos os dados associados diretamente dentro
          do aplicativo em <strong>Configurações → Zona de Perigo → Excluir minha conta</strong>.
        </p>
      </article>

      <article class="v2-card legal-card">
        <h2>5. Contato</h2>
        <p>
          Para dúvidas sobre privacidade, segurança ou solicitações LGPD, acesse <strong>https://www.gofund.com.br/</strong>
          ou envie e-mail para <strong>privacidade@gofund.com.br</strong>.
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
.legal-body { padding-top: 2.75rem; padding-bottom: 4rem; display: flex; flex-direction: column; gap: 1.1rem; overflow-wrap: anywhere; }
.legal-kicker { font-size: 0.74rem; font-weight: 800; letter-spacing: 0.08em; color: var(--v2-primary); }
.legal-title { margin: 0; font-size: clamp(1.65rem, 3.5vw, 2.2rem); font-weight: 800; color: var(--v2-text); }
.legal-meta { margin: 0 0 0.5rem; font-size: 0.84rem; color: var(--v2-text-3); }
.legal-callout {
  background: var(--v2-green-soft);
  border: 1px solid rgba(5, 150, 105, 0.3);
  border-radius: 16px;
  padding: 1.25rem 1.35rem;
}
.legal-callout-head { display: flex; align-items: center; gap: 0.5rem; color: var(--v2-green); font-size: 0.95rem; margin-bottom: 0.5rem; }
.legal-callout p { margin: 0; font-size: 0.88rem; line-height: 1.6; color: var(--v2-text); }
.legal-card h2 { margin: 0 0 0.5rem; font-size: 1.02rem; font-weight: 800; color: var(--v2-text); }
.legal-card p { margin: 0; font-size: 0.9rem; line-height: 1.62; color: var(--v2-text-2); }
@media (max-width: 560px) {
  .legal-container { padding: 0 0.9rem; }
  .legal-back-full { display: none; }
  .legal-back-short { display: inline; }
}
</style>
