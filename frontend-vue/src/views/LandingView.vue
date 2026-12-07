<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAppStore } from '../stores/app.js'
import { useAuthStore } from '../stores/auth.js'
import AppIcon from '../components/AppIcon.vue'

const router = useRouter()
const app = useAppStore()
const auth = useAuthStore()

const demoCategory = ref('Alimentação')
const demoCategories = ['Alimentação', 'Delivery', 'Transporte', 'Compras']

const features = [
  {
    icon: 'arrows',
    tone: 'primary',
    title: 'Extrato por Dia e Importação CSV',
    desc: 'Visualize gastos agrupados por Hoje e Ontem, filtre por cartão ou parcelas e importe extratos bancários com detecção de duplicatas.',
  },
  {
    icon: 'pie',
    tone: 'amber',
    title: 'Orçamentos Mensais e Semanais',
    desc: 'Defina limites para mercado ou delivery semanal, veja quanto pode gastar por dia e receba alertas para gastos sem limite.',
  },
  {
    icon: 'sparkles',
    tone: 'primary',
    title: 'Assistente Financeiro IA',
    desc: 'Antes de comprar por impulso, pergunte "Posso gastar?". Se decidir economizar, o valor já entra direto na sua meta.',
  },
  {
    icon: 'trend',
    tone: 'green',
    title: 'Investimentos + Selic e CDI Oficiais',
    desc: 'Acompanhe ações, ETFs, FIIs e Renda Fixa com cotações de mercado e taxas oficiais do Banco Central para Caixinhas.',
  },
  {
    icon: 'card',
    tone: 'primary',
    title: 'Contas vs Cartões e Parcelas',
    desc: 'Separe dinheiro líquido de faturas abertas e veja no Plano de Parcelas exatamente em qual mês sua fatura vai aliviar.',
  },
  {
    icon: 'sliders',
    tone: 'neutral',
    title: 'Modo Claro Editorial e Escuro Obsidian',
    desc: 'Interface limpa com zero emojis, tipografia tabular para valores e sincronização automática com o tema do seu sistema.',
  },
]

const steps = [
  {
    num: '01',
    title: 'Crie sua conta em 30 segundos',
    desc: 'Cadastre-se gratuitamente em gofund.com.br e comece com o tema do seu dispositivo já aplicado.',
  },
  {
    num: '02',
    title: 'Importe seu CSV ou conecte o celular',
    desc: 'Arraste o extrato do seu banco ou ative a captura inteligente de notificações para não esquecer nenhum gasto.',
  },
  {
    num: '03',
    title: 'Decida com clareza todos os dias',
    desc: 'Veja seu saldo livre real, simule compras com a IA e projete seu patrimônio com CDI oficial.',
  },
]

const faqs = [
  {
    q: 'O GoFund é gratuito?',
    a: 'Sim. Você pode criar sua conta grátis, usar todas as 10 telas, importar extratos CSV, acompanhar Selic/CDI e usar no computador e no celular.',
  },
  {
    q: 'O app lê mensagens do WhatsApp ou SMS?',
    a: 'Nunca. A captura no Android usa uma lista fechada (whitelist) apenas dos aplicativos de banco que você ativar manualmente.',
  },
  {
    q: 'Funciona no iPhone (iOS) também?',
    a: 'Sim. Além da versão web responsiva e PWA, oferecemos um guia em 3 passos para integrar o Atalho do Apple Pay direto na sua Caixa de Entrada.',
  },
  {
    q: 'Posso exportar meus dados ou excluir minha conta?',
    a: 'Totalmente. Você exporta seus extratos em CSV ou PDF a qualquer momento e pode excluir sua conta definitivamente em Configurações (LGPD).',
  },
]

function scrollTo(id) {
  const el = document.getElementById(id)
  if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' })
}
</script>

<template>
  <div class="lp-root">
    <!-- Sticky Header -->
    <header class="lp-header">
      <div class="lp-container lp-header-inner">
        <a href="#topo" class="lp-brand" @click.prevent="scrollTo('topo')">
          <img src="/logo-mark.png" alt="GoFund" width="30" height="30" />
          <span>GOFUND</span>
        </a>

        <nav class="lp-nav" aria-label="Seções da página">
          <a href="#recursos" @click.prevent="scrollTo('recursos')">Recursos</a>
          <a href="#captura-mobile" @click.prevent="scrollTo('captura-mobile')">Captura Mobile</a>
          <a href="#como-funciona" @click.prevent="scrollTo('como-funciona')">Como funciona</a>
          <a href="#duvidas" @click.prevent="scrollTo('duvidas')">Dúvidas</a>
          <RouterLink to="/privacidade">Privacidade</RouterLink>
        </nav>

        <div class="lp-header-actions">
          <button
            class="v2-icon-btn"
            type="button"
            :title="app.theme === 'dark' ? 'Mudar para Modo Claro' : 'Mudar para Modo Escuro'"
            aria-label="Alternar tema"
            @click="app.toggleTheme"
          >
            <AppIcon :name="app.theme === 'dark' ? 'sun' : 'moon'" :size="16" />
          </button>

          <template v-if="auth.isAuthenticated">
            <button class="v2-btn primary" type="button" @click="router.push({ name: 'dashboard' })">
              <span>Ir para o painel</span>
              <AppIcon name="chevronRight" :size="15" />
            </button>
          </template>
          <template v-else>
            <button class="v2-btn lp-btn-login" type="button" @click="router.push({ name: 'login' })">Entrar</button>
            <button class="v2-btn primary lp-btn-signup" type="button" @click="router.push({ name: 'register' })">
              <span class="lp-cta-full">Criar conta grátis</span>
              <span class="lp-cta-short">Criar conta</span>
              <AppIcon class="lp-cta-arrow" name="chevronRight" :size="15" />
            </button>
          </template>
        </div>
      </div>
    </header>

    <main id="topo">
      <!-- HERO SECTION -->
      <section class="lp-section lp-hero">
        <div class="lp-container lp-hero-grid">
          <div class="lp-hero-copy">
            <span class="lp-pill-badge">
              <AppIcon name="sparkles" :size="14" />
              <span>Controle financeiro + IA + Taxas oficiais BCB</span>
            </span>

            <h1 class="lp-h1">Saiba exatamente quanto você pode gastar hoje — sem planilhas.</h1>
            <p class="lp-lead">
              Unifique contas bancárias, cartões de crédito, orçamentos mensais e semanais, metas e investimentos com Selic e CDI oficiais do Banco Central em uma interface limpa.
            </p>

            <div class="lp-hero-ctas">
              <button
                class="v2-btn primary lp-cta-lg"
                type="button"
                @click="router.push(auth.isAuthenticated ? { name: 'dashboard' } : { name: 'register' })"
              >
                <span>{{ auth.isAuthenticated ? 'Abrir meu Dashboard' : 'Criar conta grátis' }}</span>
                <AppIcon name="chevronRight" :size="16" />
              </button>
              <button
                v-if="!auth.isAuthenticated"
                class="v2-btn lp-cta-lg"
                type="button"
                @click="router.push({ name: 'login' })"
              >
                <span>Já tenho conta — Entrar</span>
              </button>
            </div>

            <div class="lp-trust-row">
              <span><AppIcon name="check" :size="14" class="v2-tone-green" /> Grátis para começar</span>
              <span><AppIcon name="check" :size="14" class="v2-tone-green" /> Claro e Escuro automático</span>
              <span><AppIcon name="check" :size="14" class="v2-tone-green" /> Proteção LGPD</span>
            </div>
          </div>

          <!-- Realistic GoFund v2 Preview Card -->
          <div class="lp-preview-card" aria-label="Prévia do painel GoFund">
            <div class="lp-prev-head">
              <span class="v2-kpi-label">Saldo Livre Disponível</span>
              <span class="v2-badge green">
                <AppIcon name="check" :size="12" />
                <span>Ritmo saudável</span>
              </span>
            </div>

            <div class="lp-prev-balance v2-mono">R$ 11.650,00</div>

            <div class="lp-prev-metrics">
              <div>
                <span>Receitas</span>
                <strong class="v2-mono v2-tone-green">R$ 8.000</strong>
              </div>
              <div>
                <span>Despesas</span>
                <strong class="v2-mono v2-tone-red">R$ 1.350</strong>
              </div>
              <div>
                <span>Investido</span>
                <strong class="v2-mono v2-tone-primary">R$ 25.600</strong>
              </div>
              <div>
                <span>Fatura</span>
                <strong class="v2-mono v2-tone-amber">R$ 1.840</strong>
              </div>
            </div>

            <div class="lp-prev-list">
              <span class="lp-prev-day">HOJE • EXTRATO POR DIA</span>
              <div class="lp-prev-row">
                <span class="v2-tx-icon receita"><AppIcon name="wallet" :size="16" /></span>
                <div class="lp-prev-rm">
                  <strong>Salário Mensal</strong>
                  <small>PIX • Nubank Corrente</small>
                </div>
                <strong class="v2-mono v2-tone-green">+ R$ 8.000,00</strong>
              </div>
              <div class="lp-prev-row">
                <span class="v2-tx-icon despesa"><AppIcon name="utensils" :size="16" /></span>
                <div class="lp-prev-rm">
                  <strong>iFood Almoço</strong>
                  <small>Crédito • Delivery</small>
                </div>
                <strong class="v2-mono">- R$ 58,90</strong>
              </div>
              <div class="lp-prev-row">
                <span class="v2-tx-icon investimento"><AppIcon name="bag" :size="16" /></span>
                <div class="lp-prev-rm">
                  <strong>Supermercado Assaí</strong>
                  <small>Débito • Alimentação</small>
                </div>
                <strong class="v2-mono">- R$ 482,40</strong>
              </div>
            </div>

            <div class="lp-prev-bcb">
              <AppIcon name="bank" :size="15" />
              <span>Banco Central (Oficial): CDI 14,15% a.a. • Caixinha ~0,92%/mês líq.</span>
            </div>
          </div>
        </div>
      </section>

      <!-- HIGHLIGHTS STRIP -->
      <section class="lp-strip-sec">
        <div class="lp-container lp-strip-grid">
          <article class="v2-card lp-strip-card">
            <strong>10 Módulos Integrados</strong>
            <p>Do extrato diário à projeção de 24 meses</p>
          </article>
          <article class="v2-card lp-strip-card">
            <strong>Taxas Oficiais do BCB</strong>
            <p>Selic, CDI e IPCA atualizados na hora</p>
          </article>
          <article class="v2-card lp-strip-card">
            <strong>Assistente IA Integrado</strong>
            <p>Simulador "Posso gastar?" ligado às metas</p>
          </article>
          <article class="v2-card lp-strip-card">
            <strong>100% Web + App Mobile</strong>
            <p>Sincronizado no computador e no celular</p>
          </article>
        </div>
      </section>

      <!-- FEATURES BENTO GRID -->
      <section id="recursos" class="lp-section">
        <div class="lp-container">
          <div class="lp-sec-head">
            <span class="lp-kicker">RECURSOS DO GOFUND</span>
            <h2 class="lp-h2">Tudo o que você precisa para controlar seu dinheiro sem confusão</h2>
            <p class="lp-sec-sub">Cada tela foi desenhada para responder perguntas reais do dia a dia em segundos.</p>
          </div>

          <div class="lp-feat-grid">
            <article v-for="f in features" :key="f.title" class="v2-card lp-feat-card">
              <span class="lp-feat-ic" :class="f.tone">
                <AppIcon :name="f.icon" :size="20" />
              </span>
              <h3>{{ f.title }}</h3>
              <p>{{ f.desc }}</p>
            </article>
          </div>
        </div>
      </section>

      <!-- MOBILE CAPTURE SPOTLIGHT -->
      <section id="captura-mobile" class="lp-section">
        <div class="lp-container">
          <div class="lp-mob-spotlight">
            <div class="lp-mob-copy">
              <span class="lp-pill-badge">
                <AppIcon name="smartphone" :size="14" />
                <span>APP MOBILE • ANDROID E IPHONE</span>
              </span>
              <h2 class="lp-h2">Gastou no cartão? O GoFund pergunta a categoria e já lança pra você.</h2>
              <p class="lp-sec-sub">
                No Android, o GoFund lê apenas notificações dos bancos que você habilitar (Nubank, Inter, Itaú, C6, Mercado Pago). No iPhone, funciona via Atalho do Apple Pay. Nenhuma mensagem pessoal é lida.
              </p>
              <ul class="lp-mob-bullets">
                <li><AppIcon name="shield" :size="16" class="v2-tone-green" /> Whitelist exclusiva de apps de banco (zero acesso a WhatsApp ou SMS)</li>
                <li><AppIcon name="mic" :size="16" class="v2-tone-primary" /> Dite por voz ou confirme a categoria sugerida em 1 toque</li>
                <li><AppIcon name="check" :size="16" class="v2-tone-green" /> Avisa na hora se a compra está dentro do seu limite mensal</li>
              </ul>
            </div>

            <!-- Interactive Quick-Classify Sheet -->
            <div class="lp-inbox-card">
              <span class="v2-badge primary">
                <AppIcon name="card" :size="12" />
                <span>Nubank • Cartão de Crédito</span>
              </span>
              <div class="lp-inbox-val v2-mono">R$ 47,90</div>
              <p class="lp-inbox-q">O que foi esse gasto?</p>
              <div class="lp-inbox-input-row">
                <div class="lp-inbox-input">Almoço iFood Sabor</div>
                <span class="lp-inbox-mic" aria-hidden="true">
                  <AppIcon name="mic" :size="16" />
                </span>
              </div>
              <div class="lp-inbox-chips">
                <button
                  v-for="cat in demoCategories"
                  :key="cat"
                  type="button"
                  class="lp-chip-btn"
                  :class="{ active: demoCategory === cat }"
                  @click="demoCategory = cat"
                >
                  <AppIcon v-if="demoCategory === cat" name="check" :size="12" />
                  <span>{{ cat }}</span>
                </button>
              </div>
              <div class="lp-inbox-ok">
                <AppIcon name="check" :size="14" />
                <span>Dentro do limite de {{ demoCategory }} (restam R$ 532)</span>
              </div>
              <button
                class="v2-btn primary"
                type="button"
                style="width:100%"
                @click="router.push(auth.isAuthenticated ? { name: 'dashboard' } : { name: 'register' })"
              >
                <AppIcon name="check" :size="15" />
                <span>Registrar Gasto</span>
              </button>
            </div>
          </div>
        </div>
      </section>

      <!-- HOW IT WORKS -->
      <section id="como-funciona" class="lp-section">
        <div class="lp-container">
          <div class="lp-sec-head">
            <span class="lp-kicker">COMO FUNCIONA</span>
            <h2 class="lp-h2">Do zero ao controle total em 3 passos</h2>
          </div>

          <div class="lp-steps-grid">
            <article v-for="s in steps" :key="s.num" class="v2-card lp-step-card">
              <span class="lp-step-num v2-mono">{{ s.num }}</span>
              <h3>{{ s.title }}</h3>
              <p>{{ s.desc }}</p>
            </article>
          </div>
        </div>
      </section>

      <!-- FAQ -->
      <section id="duvidas" class="lp-section">
        <div class="lp-container">
          <div class="lp-sec-head">
            <span class="lp-kicker">PERGUNTAS FREQUENTES</span>
            <h2 class="lp-h2">Dúvidas comuns antes de começar</h2>
          </div>

          <div class="lp-faq-grid">
            <article v-for="f in faqs" :key="f.q" class="v2-card lp-faq-card">
              <h3>{{ f.q }}</h3>
              <p>{{ f.a }}</p>
            </article>
          </div>
        </div>
      </section>

      <!-- FINAL CTA -->
      <section class="lp-section lp-cta-sec">
        <div class="lp-container">
          <div class="lp-cta-banner">
            <div>
              <h2>Pronto para ter clareza real sobre seu dinheiro?</h2>
              <p>Crie sua conta gratuita em gofund.com.br e comece hoje mesmo.</p>
            </div>
            <button
              class="lp-cta-white-btn"
              type="button"
              @click="router.push(auth.isAuthenticated ? { name: 'dashboard' } : { name: 'register' })"
            >
              <span>{{ auth.isAuthenticated ? 'Abrir Dashboard' : 'Criar conta grátis' }}</span>
              <AppIcon name="chevronRight" :size="16" />
            </button>
          </div>
        </div>
      </section>
    </main>

    <!-- FOOTER -->
    <footer class="lp-footer">
      <div class="lp-container lp-footer-inner">
        <div class="lp-footer-brand">
          <img src="/logo-mark.png" alt="GoFund" width="24" height="24" />
          <strong>GOFUND</strong>
          <span>• gofund.com.br • 2026 GoFund</span>
        </div>
        <div class="lp-footer-links">
          <RouterLink to="/privacidade">Política de Privacidade</RouterLink>
          <RouterLink to="/termos">Termos de Uso</RouterLink>
          <RouterLink to="/login">Entrar</RouterLink>
          <RouterLink to="/register">Criar conta</RouterLink>
        </div>
      </div>
    </footer>
  </div>
</template>

<style scoped>
.lp-root {
  min-height: 100vh;
  background: var(--v2-bg);
  color: var(--v2-text);
  overflow-x: hidden;
}
.lp-container {
  width: 100%;
  max-width: 1220px;
  margin: 0 auto;
  padding: 0 1.5rem;
}
.lp-header {
  position: sticky;
  top: 0;
  z-index: 40;
  background: var(--v2-surface);
  border-bottom: 1px solid var(--v2-border);
}
.lp-header-inner {
  height: 70px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
}
.lp-brand {
  display: inline-flex;
  align-items: center;
  gap: 0.55rem;
  text-decoration: none;
  color: var(--v2-text);
  font-family: 'Orbitron', sans-serif;
  font-weight: 800;
  font-size: 0.98rem;
  letter-spacing: 0.07em;
}
.lp-nav {
  display: flex;
  align-items: center;
  gap: 1.5rem;
}
.lp-nav a {
  text-decoration: none;
  color: var(--v2-text-2);
  font-size: 0.88rem;
  font-weight: 600;
}
.lp-nav a:hover { color: var(--v2-primary); }
.lp-header-actions {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  flex-shrink: 0;
}
.lp-cta-short {
  display: none;
}

.lp-section { padding: 3.5rem 0; }
.lp-hero { padding: 4rem 0 3rem; }
.lp-hero-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.05fr) minmax(0, 1fr);
  gap: 3rem;
  align-items: center;
}
.lp-hero-copy {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 1.15rem;
}
.lp-pill-badge {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.35rem 0.8rem;
  border-radius: 999px;
  background: var(--v2-primary-soft);
  border: 1px solid var(--v2-primary-border);
  color: var(--v2-primary);
  font-size: 0.76rem;
  font-weight: 700;
}
.lp-h1 {
  margin: 0;
  font-size: clamp(2rem, 4.2vw, 2.9rem);
  font-weight: 800;
  line-height: 1.12;
  letter-spacing: -0.03em;
  color: var(--v2-text);
}
.lp-lead {
  margin: 0;
  font-size: 1.02rem;
  line-height: 1.6;
  color: var(--v2-text-2);
  max-width: 540px;
}
.lp-hero-ctas {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  flex-wrap: wrap;
}
.lp-cta-lg {
  height: 46px;
  padding: 0 1.25rem;
  font-size: 0.9rem;
}
.lp-trust-row {
  display: flex;
  align-items: center;
  gap: 1.15rem;
  flex-wrap: wrap;
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--v2-text-3);
}
.lp-trust-row span { display: inline-flex; align-items: center; gap: 0.35rem; }

.lp-preview-card {
  background: var(--v2-surface);
  border: 1px solid var(--v2-border);
  border-radius: 20px;
  padding: 1.4rem;
  box-shadow: var(--v2-shadow-lg);
  display: flex;
  flex-direction: column;
  gap: 1rem;
}
.lp-prev-head { display: flex; align-items: center; justify-content: space-between; gap: 0.5rem; }
.lp-prev-balance { font-size: clamp(1.75rem, 3vw, 2.2rem); font-weight: 800; letter-spacing: -0.03em; color: var(--v2-text); }
.lp-prev-metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 0.65rem;
  padding: 0.8rem 0;
  border-top: 1px solid var(--v2-border);
  border-bottom: 1px solid var(--v2-border);
}
.lp-prev-metrics span { display: block; font-size: 0.72rem; color: var(--v2-text-3); font-weight: 600; }
.lp-prev-metrics strong { font-size: 0.84rem; font-weight: 700; }
.lp-prev-list { display: flex; flex-direction: column; gap: 0.5rem; }
.lp-prev-day { font-size: 0.68rem; font-weight: 800; letter-spacing: 0.06em; color: var(--v2-text-3); }
.lp-prev-row {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  padding: 0.6rem 0.75rem;
  border-radius: 12px;
  background: var(--v2-surface-2);
  font-size: 0.84rem;
}
.lp-prev-rm { flex: 1; min-width: 0; }
.lp-prev-rm strong { display: block; font-size: 0.84rem; color: var(--v2-text); }
.lp-prev-rm small { font-size: 0.72rem; color: var(--v2-text-3); }
.lp-prev-bcb {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.65rem 0.85rem;
  border-radius: 10px;
  background: var(--v2-primary-soft);
  border: 1px solid var(--v2-primary-border);
  color: var(--v2-primary);
  font-size: 0.77rem;
  font-weight: 700;
}

.lp-strip-sec { padding: 0.75rem 0 1.5rem; }
.lp-strip-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 0.9rem;
}
.lp-strip-card { padding: 1rem 1.15rem; }
.lp-strip-card strong { display: block; font-size: 0.9rem; font-weight: 800; color: var(--v2-text); }
.lp-strip-card p { margin: 0.25rem 0 0; font-size: 0.78rem; color: var(--v2-text-3); }

.lp-sec-head { margin-bottom: 1.75rem; max-width: 680px; }
.lp-kicker { display: block; font-size: 0.74rem; font-weight: 800; letter-spacing: 0.08em; color: var(--v2-primary); margin-bottom: 0.45rem; }
.lp-h2 { margin: 0; font-size: clamp(1.5rem, 3vw, 2.05rem); font-weight: 800; letter-spacing: -0.02em; line-height: 1.2; color: var(--v2-text); }
.lp-sec-sub { margin: 0.5rem 0 0; font-size: 0.95rem; line-height: 1.55; color: var(--v2-text-2); }

.lp-feat-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 1.1rem;
}
.lp-feat-card { display: flex; flex-direction: column; gap: 0.65rem; }
.lp-feat-ic {
  width: 40px; height: 40px; border-radius: 11px; display: grid; place-items: center;
  background: var(--v2-primary-soft); color: var(--v2-primary);
}
.lp-feat-ic.green { background: var(--v2-green-soft); color: var(--v2-green); }
.lp-feat-ic.amber { background: var(--v2-amber-soft); color: var(--v2-amber); }
.lp-feat-ic.neutral { background: var(--v2-surface-2); color: var(--v2-text); border: 1px solid var(--v2-border); }
.lp-feat-card h3 { margin: 0; font-size: 1rem; font-weight: 800; color: var(--v2-text); }
.lp-feat-card p { margin: 0; font-size: 0.85rem; line-height: 1.55; color: var(--v2-text-2); }

.lp-mob-spotlight {
  background: var(--v2-primary-soft);
  border: 1px solid var(--v2-primary-border);
  border-radius: 24px;
  padding: 2.5rem;
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) minmax(0, 390px);
  gap: 2.5rem;
  align-items: center;
}
.lp-mob-copy { display: flex; flex-direction: column; align-items: flex-start; gap: 0.9rem; }
.lp-mob-bullets { list-style: none; padding: 0; margin: 0.25rem 0 0; display: flex; flex-direction: column; gap: 0.55rem; }
.lp-mob-bullets li { display: flex; align-items: center; gap: 0.5rem; font-size: 0.86rem; font-weight: 600; color: var(--v2-text); }

.lp-inbox-card {
  background: var(--v2-surface);
  border: 1px solid var(--v2-border);
  border-radius: 20px;
  padding: 1.35rem;
  box-shadow: var(--v2-shadow-md);
  display: flex;
  flex-direction: column;
  gap: 0.8rem;
}
.lp-inbox-val { font-size: 1.75rem; font-weight: 800; color: var(--v2-text); }
.lp-inbox-q { margin: 0; font-size: 0.88rem; font-weight: 700; color: var(--v2-text); }
.lp-inbox-input-row { display: flex; gap: 0.5rem; align-items: center; }
.lp-inbox-input {
  flex: 1; padding: 0.6rem 0.75rem; border-radius: 10px; background: var(--v2-surface-2);
  border: 1.5px solid var(--v2-primary); font-size: 0.84rem; font-weight: 600; color: var(--v2-text);
}
.lp-inbox-mic {
  width: 38px; height: 38px; border-radius: 10px; background: var(--v2-primary); color: #fff;
  display: grid; place-items: center; flex-shrink: 0;
}
.lp-inbox-chips { display: flex; gap: 0.4rem; flex-wrap: wrap; }
.lp-chip-btn {
  display: inline-flex; align-items: center; gap: 0.3rem; padding: 0.32rem 0.7rem; border-radius: 999px;
  border: 1px solid var(--v2-border); background: var(--v2-surface-2); color: var(--v2-text-2);
  font-family: inherit; font-size: 0.76rem; font-weight: 700; cursor: pointer;
}
.lp-chip-btn.active { background: var(--v2-green); border-color: var(--v2-green); color: #fff; }
.lp-inbox-ok {
  display: flex; align-items: center; gap: 0.45rem; padding: 0.55rem 0.75rem; border-radius: 10px;
  background: var(--v2-green-soft); color: var(--v2-green); font-size: 0.76rem; font-weight: 700;
}

.lp-steps-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 1.1rem; }
.lp-step-card { display: flex; flex-direction: column; gap: 0.55rem; }
.lp-step-num { font-size: 1.35rem; font-weight: 800; color: var(--v2-primary); }
.lp-step-card h3 { margin: 0; font-size: 1rem; font-weight: 800; color: var(--v2-text); }
.lp-step-card p { margin: 0; font-size: 0.85rem; line-height: 1.55; color: var(--v2-text-2); }

.lp-faq-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 1.1rem; }
.lp-faq-card h3 { margin: 0 0 0.45rem; font-size: 0.98rem; font-weight: 800; color: var(--v2-text); }
.lp-faq-card p { margin: 0; font-size: 0.86rem; line-height: 1.55; color: var(--v2-text-2); }

.lp-cta-sec { padding-top: 1rem; padding-bottom: 4rem; }
.lp-cta-banner {
  background: var(--v2-primary);
  border-radius: 22px;
  padding: 2.5rem;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1.5rem;
  flex-wrap: wrap;
}
.lp-cta-banner h2 { margin: 0; font-size: clamp(1.35rem, 2.5vw, 1.85rem); font-weight: 800; color: #fff; }
.lp-cta-banner p { margin: 0.4rem 0 0; font-size: 0.95rem; color: #E0E7FF; }
.lp-cta-white-btn {
  height: 48px; padding: 0 1.4rem; border-radius: 12px; border: 0;
  background: #FFFFFF; color: #4F46E5; font-family: inherit; font-size: 0.9rem; font-weight: 800;
  display: inline-flex; align-items: center; gap: 0.45rem; cursor: pointer;
}
.lp-cta-white-btn:hover { background: #F8FAFC; }

.lp-footer {
  background: var(--v2-surface);
  border-top: 1px solid var(--v2-border);
  padding: 1.75rem 0;
}
.lp-footer-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  flex-wrap: wrap;
}
.lp-footer-brand { display: flex; align-items: center; gap: 0.5rem; font-size: 0.82rem; color: var(--v2-text-3); flex-wrap: wrap; }
.lp-footer-brand strong { font-family: 'Orbitron', sans-serif; color: var(--v2-text); font-size: 0.88rem; }
.lp-footer-links { display: flex; align-items: center; gap: 1.25rem; flex-wrap: wrap; }
.lp-footer-links a { text-decoration: none; color: var(--v2-text-2); font-size: 0.84rem; font-weight: 600; }
.lp-footer-links a:hover { color: var(--v2-primary); }

@media (max-width: 980px) {
  .lp-nav { display: none; }
  .lp-hero-grid, .lp-mob-spotlight { grid-template-columns: 1fr; }
  .lp-strip-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .lp-feat-grid, .lp-steps-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@media (max-width: 640px) {
  .lp-container { padding: 0 0.85rem; }
  .lp-header-inner { height: 62px; gap: 0.45rem; }
  .lp-brand { gap: 0.4rem; font-size: 0.88rem; letter-spacing: 0.04em; }
  .lp-brand img { width: 26px; height: 26px; }
  .lp-header-actions { gap: 0.35rem; }
  .lp-header-actions .v2-icon-btn { width: 32px; height: 32px; }
  .lp-header-actions .v2-btn { height: 32px; padding: 0 0.6rem; font-size: 0.78rem; }
  .lp-cta-full, .lp-cta-arrow { display: none; }
  .lp-cta-short { display: inline; }
  .lp-hero { padding: 2.25rem 0 2rem; }
  .lp-section { padding: 2.25rem 0; }
  .lp-strip-grid, .lp-feat-grid, .lp-steps-grid, .lp-faq-grid { grid-template-columns: 1fr; }
  .lp-prev-metrics { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .lp-mob-spotlight { padding: 1.35rem; }
  .lp-cta-banner { padding: 1.65rem; }
}
</style>
