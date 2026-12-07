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
}
