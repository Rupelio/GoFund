package guardian

import (
	"context"
	"strings"
	"testing"

	"gestao/backend/internal/config"
	"gestao/backend/internal/domain"
	"gestao/backend/internal/postgres"
)

func TestBudgetStatusComputation(t *testing.T) {
	b := domain.AssistantBudgetStatusDTO{
		Category:    "Alimentação",
		Period:      "monthly",
		LimitAmount: 1000,
		SpentAmount: 500,
	}
	b.ComputeStatus()
	if b.UsedPercentage != 50 || b.Status != "green" || b.RemainingAmount != 500 {
		t.Fatalf("expected 50%% green 500 remaining, got %.1f%% %s %.2f", b.UsedPercentage, b.Status, b.RemainingAmount)
	}

	b.SpentAmount = 750
	b.ComputeStatus()
	if b.UsedPercentage != 75 || b.Status != "yellow" {
		t.Fatalf("expected 75%% yellow, got %.1f%% %s", b.UsedPercentage, b.Status)
	}

	b.SpentAmount = 950
	b.ComputeStatus()
	if b.UsedPercentage != 95 || b.Status != "red" {
		t.Fatalf("expected 95%% red, got %.1f%% %s", b.UsedPercentage, b.Status)
	}
}

func TestResolveCredentialsFallbackAndServer(t *testing.T) {
	svcLocal := NewService(nil, config.Config{}, nil)
	credsLocal := svcLocal.resolveCredentials(context.Background(), "")
	if credsLocal.Source != "local" || credsLocal.APIKey != "" {
		t.Fatalf("expected local source without key, got %+v", credsLocal)
	}

	svcGroq := NewService(nil, config.Config{GroqAPIKey: "gsk_test_12345678"}, nil)
	credsGroq := svcGroq.resolveCredentials(context.Background(), "")
	if credsGroq.Source != "server" || credsGroq.Provider != ProviderGroq {
		t.Fatalf("expected server groq credentials, got %+v", credsGroq)
	}
}

func TestEvaluateSpendLocallyUsesRealBudgetAndGoals(t *testing.T) {
	budget := &domain.AssistantBudgetStatusDTO{
		Category:        "Lazer",
		Period:          "weekly",
		LimitAmount:     200,
		SpentAmount:     150,
		RemainingAmount: 50,
		UsedPercentage:  75,
		Status:          "yellow",
	}
	snap := postgres.UserFinancialSnapshot{
		ReferenceDate: "2026-12-05",
		Goals: []domain.AssistantGoalStatusDTO{
			{ID: "g1", Name: "Viagem de Férias", Target: 2000, Current: 500, Remaining: 1500, ProgressPercentage: 25},
		},
	}

	denied := evaluateSpendLocally("Jantar fora", 100, "Lazer", budget, snap)
	if denied.Verdict != "DENIED" {
		t.Fatalf("expected DENIED when exceeding budget, got %s", denied.Verdict)
	}
	if !strings.Contains(denied.Argument, "Viagem de Férias") {
		t.Fatalf("expected argument to reference user's real goal, got: %s", denied.Argument)
	}

	approved := evaluateSpendLocally("Café", 10, "Lazer", budget, snap)
	if approved.Verdict != "WARNING" {
		// 150+10 = 160 / 200 = 80% -> WARNING
		t.Fatalf("expected WARNING at 80%% usage, got %s", approved.Verdict)
	}
}

func TestBuildLocalAnalyticalReplyUsesRealData(t *testing.T) {
	snap := postgres.UserFinancialSnapshot{
		ReferenceDate: "2026-12-05",
		Summary: domain.AssistantFinancialSummaryDTO{
			MonthIncome:          5000,
			MonthExpense:         2200,
			MonthBalance:         2800,
			TotalAccountsBalance: 4100,
		},
		Goals: []domain.AssistantGoalStatusDTO{
			{ID: "g1", Name: "Reserva de Emergência", Target: 10000, Current: 3500, Remaining: 6500, ProgressPercentage: 35},
		},
	}

	reply := buildLocalAnalyticalReply("Como estão minhas metas?", snap)
	if !strings.Contains(reply, "Reserva de Emergência") {
		t.Fatalf("expected reply to contain real goal name, got: %s", reply)
	}
}

func TestFormatBRL(t *testing.T) {
	if got := formatBRL(1234.56); got != "R$ 1.234,56" {
		t.Fatalf("expected R$ 1.234,56, got %s", got)
	}
	if got := formatBRL(42.5); got != "R$ 42,50" {
		t.Fatalf("expected R$ 42,50, got %s", got)
	}
}
