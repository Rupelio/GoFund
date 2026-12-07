package inbox

import (
	"testing"
	"time"
)

func TestParseBrazilianBankNotifications(t *testing.T) {
	now := time.Date(2026, 12, 6, 15, 30, 0, 0, time.UTC)

	tests := []struct {
		name     string
		source   string
		title    string
		body     string
		wantBank string
		wantAmt  float64
		wantType string
		wantMeth string
		wantCat  string
	}{
		{
			name:     "Nubank credit iFood",
			source:   "com.nu.production",
			title:    "Compra aprovada",
			body:     "Compra de R$ 47,90 aprovada em iFood *Restaurante Sabor no cartão de crédito.",
			wantBank: "Nubank",
			wantAmt:  47.90,
			wantType: "despesa",
			wantMeth: "credito",
			wantCat:  "Delivery",
		},
		{
			name:     "Inter debit Uber",
			source:   "br.com.intermedium",
			title:    "Compra no débito",
			body:     "Você gastou R$ 29,50 em Uber Trip no débito.",
			wantBank: "Banco Inter",
			wantAmt:  29.50,
			wantType: "despesa",
			wantMeth: "debito",
			wantCat:  "Transporte",
		},
		{
			name:     "Itau Pix received",
			source:   "com.itau",
			title:    "Pix recebido",
			body:     "Você recebeu um Pix de R$ 1.250,00 de Empresa XYZ.",
			wantBank: "Itaú",
			wantAmt:  1250.00,
			wantType: "receita",
			wantMeth: "pix",
			wantCat:  "Outros",
		},
		{
			name:     "Nubank real transfer received",
			source:   "com.nu.production",
			title:    "Transferência recebida",
			body:     "Você recebeu uma transferência de R$ 1.300,00 de AUDITOP AUDITORES INDEPENDENTES.",
			wantBank: "Nubank",
			wantAmt:  1300.00,
			wantType: "receita",
			wantMeth: "outros",
			wantCat:  "Outros",
		},
		{
			name:     "Santander Way credit card purchase",
			source:   "br.com.santander.way",
			title:    "Compra aprovada",
			body:     "Compra aprovada no cartão Santander final 1234 no valor de R$ 89,90 em Drogaria Raia.",
			wantBank: "Santander",
			wantAmt:  89.90,
			wantType: "despesa",
			wantMeth: "credito",
			wantCat:  "Saúde",
		},
		{
			name:     "Bradesco Cartoes fuel purchase",
			source:   "br.com.bradesco.cartoes",
			title:    "Bradesco Cartões",
			body:     "Compra aprovada de R$ 180,00 em POSTO SHELL no cartão de crédito.",
			wantBank: "Bradesco",
			wantAmt:  180.00,
			wantType: "despesa",
			wantMeth: "credito",
			wantCat:  "Transporte",
		},
		{
			name:     "Mercado Pago Pix sent",
			source:   "com.mercadopago.wallet",
			title:    "Pix enviado",
			body:     "Você pagou R$ 55,00 para Padaria Central via Pix.",
			wantBank: "Mercado Pago",
			wantAmt:  55.00,
			wantType: "despesa",
			wantMeth: "pix",
			wantCat:  "Alimentação",
		},
		{
			name:     "Caixa Tem supermarket purchase",
			source:   "br.gov.caixa.tem",
			title:    "CAIXA",
			body:     "Compra aprovada de R$ 145,00 em SUPERMERCADO EXTRA no débito.",
			wantBank: "Caixa",
			wantAmt:  145.00,
			wantType: "despesa",
			wantMeth: "debito",
			wantCat:  "Alimentação",
		},
		{
			name:     "Apple Pay shortcut supermarket",
			source:   "Apple Pay",
			title:    "Apple Pay",
			body:     "Compra de R$ 312,40 em Supermercado Assai",
			wantBank: "Apple Pay",
			wantAmt:  312.40,
			wantType: "despesa",
			wantMeth: "credito",
			wantCat:  "Alimentação",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseNotification(tc.source, tc.title, tc.body, 0, now)
			if got.SourceApp != tc.wantBank {
				t.Errorf("SourceApp = %q, want %q", got.SourceApp, tc.wantBank)
			}
			if got.Amount != tc.wantAmt {
				t.Errorf("Amount = %.2f, want %.2f", got.Amount, tc.wantAmt)
			}
			if got.Type != tc.wantType {
				t.Errorf("Type = %q, want %q", got.Type, tc.wantType)
			}
			if got.Method != tc.wantMeth {
				t.Errorf("Method = %q, want %q", got.Method, tc.wantMeth)
			}
			if got.SuggestedCategory != tc.wantCat {
				t.Errorf("SuggestedCategory = %q, want %q", got.SuggestedCategory, tc.wantCat)
			}
			if got.DedupeHash == "" {
				t.Errorf("expected non-empty DedupeHash")
			}
		})
	}

	t.Run("Extract incoming payer description", func(t *testing.T) {
		got := ParseNotification("com.nu.production", "Transferência recebida", "Você recebeu uma transferência de R$ 1.300,00 de AUDITOP AUDITORES INDEPENDENTES.", 0, now)
		if got.Description != "AUDITOP AUDITORES INDEPENDENTES" {
			t.Errorf("Description = %q, want AUDITOP AUDITORES INDEPENDENTES", got.Description)
		}
	})

	t.Run("Ignore crypto price alert and marketing promos", func(t *testing.T) {
		btc := ParseNotification("com.nu.production", "BTC caiu 3,1% em 11h", "Agora, BTC está valendo R$ 270.162,11.", 0, now)
		if btc.Amount != 0 {
			t.Errorf("expected BTC price alert to be ignored (Amount=0), got %.2f", btc.Amount)
		}
		promo := ParseNotification("com.nu.production", "Sempre preocupado com o celular?", "Conheça um seguro feito para você por R$ 29,90.", 0, now)
		if promo.Amount != 0 {
			t.Errorf("expected promo alert to be ignored (Amount=0), got %.2f", promo.Amount)
		}
	})
}
