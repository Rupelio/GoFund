package domain

import "math"

// ── Financial Assistant DTOs ─────────────────────────────────

type AssistantProviderKeySummaryDTO struct {
	Provider   string `json:"provider"`
	Model      string `json:"model"`
	HasKey     bool   `json:"has_key"`
	KeyPreview string `json:"key_preview,omitempty"`
	IsActive   bool   `json:"is_active"`
}

type AssistantAIStatusDTO struct {
	Configured     bool                             `json:"configured"`
	Provider       string                           `json:"provider"`
	Model          string                           `json:"model"`
	Source         string                           `json:"source"` // "user", "server", "local"
	HasUserKey     bool                             `json:"has_user_key"`
	KeyPreview     string                           `json:"key_preview,omitempty"`
	SavedProviders []AssistantProviderKeySummaryDTO `json:"saved_providers,omitempty"`
}

type AssistantBudgetStatusDTO struct {
	ID              string  `json:"id"`
	Category        string  `json:"category"`
	Period          string  `json:"period"` // "monthly" or "weekly"
	LimitAmount     float64 `json:"limit_amount"`
	SpentAmount     float64 `json:"spent_amount"`
	RemainingAmount float64 `json:"remaining_amount"`
	UsedPercentage  float64 `json:"used_percentage"`
	Status          string  `json:"status"` // "green" (<70%), "yellow" (70-90%), "red" (>90%)
}

func (b *AssistantBudgetStatusDTO) ComputeStatus() {
	rem := b.LimitAmount - b.SpentAmount
	b.RemainingAmount = math.Round(rem*100) / 100

	var pct float64
	if b.LimitAmount > 0 {
		pct = (b.SpentAmount / b.LimitAmount) * 100
	}
	if pct < 0 {
		pct = 0
	}
	b.UsedPercentage = math.Round(pct*10) / 10

	switch {
	case b.UsedPercentage >= 90:
		b.Status = "red"
	case b.UsedPercentage >= 70:
		b.Status = "yellow"
	default:
		b.Status = "green"
	}
}

type AssistantGoalStatusDTO struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Target             float64 `json:"target"`
	Current            float64 `json:"current"`
	Remaining          float64 `json:"remaining"`
	ProgressPercentage float64 `json:"progress_percentage"`
	DueDate            string  `json:"due_date,omitempty"`
}

func (g *AssistantGoalStatusDTO) ComputeProgress() {
	rem := g.Target - g.Current
	if rem < 0 {
		rem = 0
	}
	g.Remaining = math.Round(rem*100) / 100

	var pct float64
	if g.Target > 0 {
		pct = (g.Current / g.Target) * 100
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	g.ProgressPercentage = math.Round(pct*10) / 10
}

type AssistantFinancialSummaryDTO struct {
	MonthIncome          float64 `json:"month_income"`
	MonthExpense         float64 `json:"month_expense"`
	MonthInvestment      float64 `json:"month_investment"`
	MonthBalance         float64 `json:"month_balance"`
	TotalAccountsBalance float64 `json:"total_accounts_balance"`
	TotalInvestedAssets  float64 `json:"total_invested_assets"`
	TotalSavedMonth      float64 `json:"total_saved_month"`
	SavedCountMonth      int     `json:"saved_count_month"`
}

type AssistantChatMessageDTO struct {
	ID        int64  `json:"id"`
	Role      string `json:"role"` // "user" or "assistant"
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

type GuardianImpulseLogDTO struct {
	ID              int64   `json:"id"`
	UserID          string  `json:"user_id,omitempty"`
	ItemDescription string  `json:"item_description"`
	Amount          float64 `json:"amount"`
	Category        string  `json:"category"`
	AIVerdict       string  `json:"ai_verdict"`
	AIMessage       string  `json:"ai_message"`
	Headline        string  `json:"headline,omitempty"`
	Argument        string  `json:"argument,omitempty"`
	UserDecision    string  `json:"user_decision"`
	GoalID          string  `json:"goal_id,omitempty"`
	GoalName        string  `json:"goal_name,omitempty"`
	CreatedAt       string  `json:"created_at"`
}

type AssistantOverviewDTO struct {
	AIStatus         AssistantAIStatusDTO         `json:"ai_status"`
	FinancialSummary AssistantFinancialSummaryDTO `json:"financial_summary"`
	Budgets          []AssistantBudgetStatusDTO   `json:"budgets"`
	Goals            []AssistantGoalStatusDTO     `json:"goals"`
	Messages         []AssistantChatMessageDTO    `json:"messages"`
	RecentDecisions  []GuardianImpulseLogDTO      `json:"recent_decisions"`
}

// ── Chat Payloads ────────────────────────────────────────────

type AssistantChatPayload struct {
	Message string `json:"message"`
}

type AssistantChatResponse struct {
	UserMessage      AssistantChatMessageDTO `json:"user_message"`
	AssistantMessage AssistantChatMessageDTO `json:"assistant_message"`
	AIStatus         AssistantAIStatusDTO    `json:"ai_status"`
}

// ── AI Settings Payloads ─────────────────────────────────────

type AssistantUserSettings struct {
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	APIKey    string `json:"api_key"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

type UpdateAssistantSettingsPayload struct {
	Provider    string `json:"provider"`
	Model       string `json:"model"`
	APIKey      string `json:"api_key,omitempty"`
	ClearAPIKey bool   `json:"clear_api_key,omitempty"`
}

type TestAISettingsResponse struct {
	OK       bool   `json:"ok"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Reply    string `json:"reply,omitempty"`
	Error    string `json:"error,omitempty"`
}

type ListAIModelsPayload struct {
	Provider string `json:"provider"`
	APIKey   string `json:"api_key,omitempty"`
}

type AIModelOptionDTO struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type ListAIModelsResponse struct {
	Provider string             `json:"provider"`
	Models   []AIModelOptionDTO `json:"models"`
	Error    string             `json:"error,omitempty"`
}

// ── Spend Evaluation & Decision Payloads ─────────────────────

type EvaluateSpendPayload struct {
	Description string  `json:"description"`
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
}

type EvaluateSpendResponse struct {
	LogID           int64                      `json:"log_id"`
	AIStatus        AssistantAIStatusDTO       `json:"ai_status"`
	Verdict         string                     `json:"verdict"` // APPROVED, WARNING, DENIED
	Headline        string                     `json:"headline"`
	Argument        string                     `json:"argument"`
	Category        string                     `json:"category"`
	Amount          float64                    `json:"amount"`
	Description     string                     `json:"description"`
	MatchedBudget   *AssistantBudgetStatusDTO  `json:"matched_budget,omitempty"`
	Goals           []AssistantGoalStatusDTO   `json:"goals"`
}

type ConfirmDecisionPayload struct {
	LogID    int64  `json:"log_id"`
	Decision string `json:"decision"` // "SAVED" or "SPENT"
	GoalID   string `json:"goal_id,omitempty"`
}

type ConfirmDecisionResponse struct {
	Log              GuardianImpulseLogDTO        `json:"log"`
	UpdatedGoal      *AssistantGoalStatusDTO      `json:"updated_goal,omitempty"`
	Goals            []AssistantGoalStatusDTO     `json:"goals"`
	Budgets          []AssistantBudgetStatusDTO   `json:"budgets"`
	FinancialSummary AssistantFinancialSummaryDTO `json:"financial_summary"`
}
