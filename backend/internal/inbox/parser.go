package inbox

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// BankDef describes a supported Brazilian bank and its Android package name.
type BankDef struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	PackageName string `json:"packageName"`
}

// SupportedBanks is the strict whitelist of Brazilian banking apps.
var SupportedBanks = []BankDef{
	{ID: "nubank", Name: "Nubank", PackageName: "com.nu.production"},
	{ID: "inter", Name: "Banco Inter", PackageName: "br.com.intermedium"},
	{ID: "itau", Name: "Itaú", PackageName: "com.itau"},
	{ID: "bradesco", Name: "Bradesco", PackageName: "com.bradesco"},
	{ID: "santander", Name: "Santander", PackageName: "com.santander.app"},
	{ID: "bb", Name: "Banco do Brasil", PackageName: "br.com.bb.android"},
	{ID: "caixa", Name: "Caixa", PackageName: "br.com.gabba.Caixa"},
	{ID: "c6", Name: "C6 Bank", PackageName: "com.c6bank.app"},
	{ID: "mercadopago", Name: "Mercado Pago", PackageName: "com.mercadopago.wallet"},
	{ID: "picpay", Name: "PicPay", PackageName: "com.picpay"},
	{ID: "xp", Name: "XP", PackageName: "br.com.xp.carteira"},
	{ID: "btg", Name: "BTG Pactual", PackageName: "com.btg.pactual.banking"},
}

// DefaultEnabledBanks returns the default whitelist IDs enabled for new users.
func DefaultEnabledBanks() []string {
	return []string{"nubank", "inter", "itau", "c6", "mercadopago", "bradesco", "santander", "bb"}
}

// ParsedNotification represents structured transaction data extracted from a bank notification.
type ParsedNotification struct {
	SourceApp         string
	Amount            float64
	Description       string
	Type              string // "despesa" | "receita"
	Method            string // "credito" | "debito" | "pix" | "boleto" | "outros"
	SuggestedCategory string
	DedupeHash        string
}

var (
	reCurrencyBRL = regexp.MustCompile(`(?i)r\$\s*([0-9]{1,3}(?:\.[0-9]{3})*,[0-9]{2}|[0-9]+,[0-9]{2}|[0-9]+\.[0-9]{2})`)
	rePlainAmount = regexp.MustCompile(`\b([0-9]{1,3}(?:\.[0-9]{3})*,[0-9]{2}|[0-9]+,[0-9]{2})\b`)
	reMerchantEm  = regexp.MustCompile(`(?i)(?:em|no|na|para|estabelecimento|estab\.?)\s+([A-Za-z0-9À-ÿ*&\-\.\s]{2,50})`)
	reCleanupTail = regexp.MustCompile(`(?i)\b(?:no\s+valor|com\s+o\s+cart|no\s+cart|via\s+pix|foi\s+aprovad|aprovad|em\s+\d+x|às\s+\d{2}:\d{2}|dia\s+\d{2}).*$`)
)

// NormalizeBankSource maps an Android packageName or free-form label to a clean bank display name.
func NormalizeBankSource(raw string) string {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "Banco"
	}
	low := strings.ToLower(v)
	for _, b := range SupportedBanks {
		if low == strings.ToLower(b.PackageName) || low == b.ID || strings.Contains(low, strings.ToLower(b.Name)) {
			return b.Name
		}
	}
	if strings.Contains(low, "apple") || strings.Contains(low, "wallet") || strings.Contains(low, "carteira") {
		return "Apple Pay"
	}
	return v
}

// ParseNotification parses title/body text from Brazilian banks or Apple Pay shortcuts.
func ParseNotification(sourceApp, title, body string, explicitAmount float64, receivedAt time.Time) ParsedNotification {
	source := NormalizeBankSource(sourceApp)
	combined := strings.TrimSpace(title + " " + body)
	low := strings.ToLower(combined)

	amount := explicitAmount
	if amount <= 0 {
		amount = extractBRLAmount(combined)
	}
	amount = math.Round(amount*100) / 100

	txType := "despesa"
	if containsAny(low, []string{
		"pix recebido", "você recebeu", "voce recebeu", "recebeu um pix",
		"transferência recebida", "transferencia recebida", "depósito recebido",
		"deposito recebido", "estorno", "cashback creditado", "salário creditado",
	}) {
		txType = "receita"
	}

	method := "outros"
	switch {
	case containsAny(low, []string{"pix"}):
		method = "pix"
	case containsAny(low, []string{"débito", "debito", "compra no débito", "compra no debito"}):
		method = "debito"
	case containsAny(low, []string{"crédito", "credito", "cartão", "cartao", "apple pay", "compra aprovada", "fatura"}):
		method = "credito"
	case containsAny(low, []string{"boleto"}):
		method = "boleto"
	}

	desc := extractMerchant(title, body)
	if desc == "" {
		if txType == "receita" {
			desc = fmt.Sprintf("Recebimento %s", source)
		} else {
			desc = fmt.Sprintf("Compra %s", source)
		}
	}

	category := SuggestCategory(desc+" "+combined, txType)

	// 2-minute dedupe bucket prevents Android re-delivery duplicates
	bucket := receivedAt.UTC().Truncate(2 * time.Minute).Format(time.RFC3339)
	hashInput := fmt.Sprintf("%s|%s|%.2f|%s", strings.ToLower(source), strings.ToLower(desc), amount, bucket)
	sum := sha256.Sum256([]byte(hashInput))

	return ParsedNotification{
		SourceApp:         source,
		Amount:            amount,
		Description:       desc,
		Type:              txType,
		Method:            method,
		SuggestedCategory: category,
		DedupeHash:        hex.EncodeToString(sum[:16]),
	}
}

func extractBRLAmount(text string) float64 {
	if m := reCurrencyBRL.FindStringSubmatch(text); len(m) > 1 {
		if v := parseBRNumber(m[1]); v > 0 {
			return v
		}
	}
	if m := rePlainAmount.FindStringSubmatch(text); len(m) > 1 {
		if v := parseBRNumber(m[1]); v > 0 {
			return v
		}
	}
	return 0
}

func parseBRNumber(raw string) float64 {
	s := strings.TrimSpace(raw)
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.ReplaceAll(s, ",", ".")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	return v
}

func extractMerchant(title, body string) string {
	for _, candidate := range []string{body, title} {
		if m := reMerchantEm.FindStringSubmatch(candidate); len(m) > 1 {
			clean := strings.TrimSpace(reCleanupTail.ReplaceAllString(m[1], ""))
			clean = strings.Trim(clean, " .,-:;!*")
			if len(clean) >= 2 {
				if len(clean) > 70 {
					clean = strings.TrimSpace(clean[:70])
				}
				return clean
			}
		}
	}
	// Fallback to cleaned title when it isn't generic
	t := strings.TrimSpace(title)
	low := strings.ToLower(t)
	if t != "" && !containsAny(low, []string{"compra aprovada", "nubank", "inter", "itaú", "itau", "notificação", "pix"}) {
		if len(t) > 70 {
			t = t[:70]
		}
		return t
	}
	return ""
}

// SuggestCategory infers a Brazilian finance category from merchant & description text.
func SuggestCategory(text, txType string) string {
	if txType == "receita" {
		low := strings.ToLower(text)
		if containsAny(low, []string{"salário", "salario", "folha", "pagamento"}) {
			return "Salário"
		}
		return "Outros"
	}
	low := strings.ToLower(text)
	switch {
	case containsAny(low, []string{"ifood", "rappi", "aiqfome", "zé delivery", "ze delivery", "delivery"}):
		return "Delivery"
	case containsAny(low, []string{"mercado", "supermercado", "assaí", "assai", "carrefour", "atacadão", "atacadao", "extra", "padaria", "restaurante", "lanchonete", "burger", "pizza", "café", "cafe", "mcdonald", "bk "}):
		return "Alimentação"
	case containsAny(low, []string{"uber", "99app", "99pop", "posto", "combust", "ipiranga", "shell", "estacionamento", "pedágio", "pedagio", "metrô", "metro"}):
		return "Transporte"
	case containsAny(low, []string{"farmácia", "farmacia", "drogaria", "droga", "raia", "pague menos", "hospital", "clínica", "clinica", "academia", "smartfit"}):
		return "Saúde"
	case containsAny(low, []string{"netflix", "spotify", "amazon prime", "disney", "youtube", "icloud", "chatgpt", "openai", "vivo", "claro", "tim"}):
		return "Assinaturas"
	case containsAny(low, []string{"amazon", "mercado livre", "mercadolivre", "shopee", "magalu", "shein", "kabum", "renner", "zara", "shopping"}):
		return "Compras"
	case containsAny(low, []string{"cinema", "ingresso", "bar ", "show", "steam", "playstation", "xbox", "viagem", "hotel", "airbnb"}):
		return "Lazer"
	case containsAny(low, []string{"aluguel", "condomínio", "condominio", "energia", "enel", "sabesp", "cpfl", "light"}):
		return "Moradia"
	case containsAny(low, []string{"curso", "faculdade", "escola", "udemy", "alura", "livro"}):
		return "Educação"
	default:
		return "Outros"
	}
}

func containsAny(s string, needles []string) bool {
	for _, n := range needles {
		if strings.Contains(s, n) {
			return true
		}
	}
	return false
}
