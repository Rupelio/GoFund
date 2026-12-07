# Kit de Publicação — GoFund (`br.com.gofund.app` & `https://www.gofund.com.br/`)

Todos os arquivos visuais prontos para upload estão nesta pasta (`store-assets/google-play/`):
- **Ícone do app (512×512 PNG):** `icon-512x512.png`
- **Gráfico de recursos / Feature Graphic (1024×500 PNG):** `feature-graphic-1024x500.png`
- **Screenshots de celular (1080×1920 PNG — 5 telas):**
  1. `01-dashboard.png`
  2. `02-captura-automatica.png`
  3. `03-orcamentos.png`
  4. `04-investimentos-bcb.png`
  5. `05-extrato-ofx-csv.png`
- **Bundle AAB para upload:** Artefato `GoFund-android-release-aab` gerado pelo workflow `Build Android APK & AAB (Capacitor)` no GitHub Actions.

---

## 1. Ficha da Google Play Store (Copiar e Colar)

### Nome do app (máx. 30 caracteres)
```text
GoFund: Controle Financeiro
```

### Descrição curta (máx. 80 caracteres)
```text
Controle gastos, cartões, orçamentos, metas e investimentos com Selic/CDI.
```

### Descrição completa (máx. 4000 caracteres — otimizada para ASO/SEO)
```text
Saiba exatamente quanto você pode gastar hoje — sem planilhas complicadas.

O GoFund organiza toda a sua vida financeira pessoal em um só lugar, com interface limpa em Modo Claro Editorial e Modo Escuro Obsidian sincronizados com o tema do seu celular.

COMECE EM 60 SEGUNDOS (MARCO ZERO)
Não precisa importar anos de extratos do passado. Informe o saldo atual das suas contas e comece com clareza imediata — ou importe extratos recentes em OFX e CSV dos maiores bancos brasileiros (Nubank, Santander, Itaú, Bradesco, Banco Inter, Banco do Brasil, Caixa, C6 Bank e Mercado Pago).

CAPTURA AUTOMÁTICA DE NOTIFICAÇÕES BANCÁRIAS (PRIVACIDADE PRIMEIRO)
- Quando ativada voluntariamente por você, a captura lê exclusivamente notificações dos aplicativos bancários habilitados na sua whitelist.
- Mensagens pessoais de WhatsApp, SMS, redes sociais e outros apps são ignoradas localmente no dispositivo e nunca são lidas ou enviadas.
- Classifique gastos em 1 toque ou por ditado de voz e veja na hora o impacto no seu orçamento mensal.

PRINCIPAIS RECURSOS
- Extrato por Dia: movimentações agrupadas por Hoje e Ontem, filtros rápidos e busca instantânea.
- Contas vs Cartões e Plano de Parcelas: separe dinheiro líquido de faturas abertas e veja exatamente em qual mês suas parcelas vão aliviar.
- Orçamentos Mensais e Semanais: acompanhe seu ritmo seguro de gasto por dia e receba alertas para categorias sem limite.
- Assistente Financeiro IA: simule compras com "Posso gastar?" antes de comprar por impulso e transfira economias direto para suas metas.
- Investimentos + Banco Central Oficial: acompanhe ações, ETFs, FIIs e Caixinhas Renda Fixa com taxas Selic, CDI e IPCA oficiais do Banco Central do Brasil.
- Projeção Financeira de 12 a 24 meses e Relatórios Mensais exportáveis em CSV e PDF.

SEGURANÇA E LGPD
- Conexões criptografadas (HTTPS/TLS) e senhas protegidas por hash criptográfico.
- Nunca vendemos ou compartilhamos seus dados financeiros com terceiros.
- Exclusão definitiva e imediata da conta disponível diretamente em Configurações -> Zona de Perigo.
- Política de Privacidade: https://www.gofund.com.br/privacidade
```

### Categoria, Contato & URLs Obrigatórias
- **Categoria:** Finanças (`Finance`)
- **Site:** `https://www.gofund.com.br/`
- **Política de Privacidade:** `https://www.gofund.com.br/privacidade`
- **URL de Exclusão de Conta (Data Safety):** `https://www.gofund.com.br/privacidade` *(e disponível in-app em Configurações → Zona de Perigo → Excluir minha conta)*
- **E-mail de suporte:** `privacidade@gofund.com.br` *(ou seu e-mail oficial do domínio)*

---

## 2. Declaração de Segurança de Dados & Permissão de Notificações (Google Play Review)

Quando a Google Play perguntar sobre **`BIND_NOTIFICATION_LISTENER_SERVICE`** (ou revisão de permissões sensíveis), cole este texto objetivo:

```text
O GoFund é um aplicativo de gestão financeira pessoal. A permissão opcional de acesso às notificações (NotificationListenerService) é usada exclusivamente, mediante consentimento explícito do usuário após divulgação em destaque no aplicativo, para detectar notificações de transações emitidas por aplicativos bancários brasileiros explicitamente selecionados pelo usuário em uma lista fechada (whitelist) de pacotes bancários.

Nenhuma notificação de aplicativos de mensagens pessoais (WhatsApp, SMS, e-mail, redes sociais ou qualquer outro app fora da whitelist bancária) é lida, armazenada ou transmitida. O serviço também aplica os filtros nativos do Android (default_filter_types="alerting", disabled_filter_types="conversations|ongoing|silent") e ignora notificações promocionais. Os dados extraídos (valor, estabelecimento e banco) são usados unicamente para pré-preencher a caixa de entrada de lançamentos financeiros do próprio usuário, que pode confirmar, editar ou excluir a qualquer momento.
```

---

## 3. Indexação no Google Search Console (Passo a Passo — 2 minutos)

1. Acesse **https://search.google.com/search-console** logado na sua conta Google.
2. Clique em **Adicionar propriedade** → escolha **Prefixo do URL** → digite:
   ```text
   https://www.gofund.com.br/
   ```
3. Na tela de verificação de propriedade, escolha **Tag HTML** (ou **DNS** se preferir pelo Cloudflare/Registro.br):
   - Se escolher **Tag HTML**, copie a linha `<meta name="google-site-verification" content="..." />` e me envie aqui no chat — eu adiciono em `frontend-vue/index.html` e subo em 10 segundos para você clicar em **Verificar**!
4. Assim que verificar:
   - No menu esquerdo, clique em **Sitemaps** → digite `sitemap.xml` → clique em **Enviar**.
   - Clique na barra superior **Inspecionar qualquer URL** → cole `https://www.gofund.com.br/` → clique em **Solicitar indexação** (faça o mesmo para `/privacidade` e `/termos`).
5. **Conferir preview no WhatsApp / LinkedIn / Google:**
   - Após o deploy de hoje, teste `https://www.gofund.com.br/` no **https://www.opengraph.xyz/** ou cole o link em um chat consigo mesmo no WhatsApp para ver o novo cartão `og-image.jpg` (1200×630)!
