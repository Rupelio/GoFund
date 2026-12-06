package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"

	"gestao/backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type GuardianRepo struct {
	pool *pgxpool.Pool
}

func NewGuardianRepo(pool *pgxpool.Pool) *GuardianRepo {
	return &GuardianRepo{pool: pool}
}

// UserFinancialSnapshot holds real aggregated financial context for the assistant.
type UserFinancialSnapshot struct {
	UserName          string                              `json:"user_name"`
	ReferenceDate     string                              `json:"reference_date"`
	Summary           domain.AssistantFinancialSummaryDTO `json:"summary"`
	Budgets           []domain.AssistantBudgetStatusDTO   `json:"budgets"`
	Goals             []domain.AssistantGoalStatusDTO     `json:"goals"`
	Accounts          []AccountBalanceSnapshot            `json:"accounts"`
	CategoryExpenses  []CategorySpendSnapshot             `json:"category_expenses_month"`
	Investments       []InvestmentSnapshot                `json:"investments"`
	RecentTransactions []RecentTxnSnapshot                `json:"recent_transactions"`
}

type AccountBalanceSnapshot struct {
	Name    string  `json:"name"`
	Type    string  `json:"type"`
	Balance float64 `json:"balance"`
}

type CategorySpendSnapshot struct {
	Category string  `json:"category"`
	Total    float64 `json:"total"`
	Count    int     `json:"count"`
}

type InvestmentSnapshot struct {
	Name       string  `json:"name"`
	AssetType  string  `json:"asset_type"`
	Ticker     string  `json:"ticker,omitempty"`
	Quantity   float64 `json:"quantity"`
	TotalValue float64 `json:"total_value"`
}

type RecentTxnSnapshot struct {
	Date        string  `json:"date"`
	Type        string  `json:"type"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Amount      float64 `json:"amount"`
}

// GetUserFinancialSnapshot loads real financial data for a user from PostgreSQL.
func (r *GuardianRepo) GetUserFinancialSnapshot(ctx context.Context, userID string, now time.Time) (UserFinancialSnapshot, error) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err == nil {
		now = now.In(loc)
	}

	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	monthEnd := monthStart.AddDate(0, 1, 0)

	// Start of current ISO week (Monday 00:00)
	weekdayOffset := (int(now.Weekday()) + 6) % 7 // Monday = 0, Sunday = 6
	weekStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -weekdayOffset)
	weekEnd := weekStart.AddDate(0, 0, 7)

	snap := UserFinancialSnapshot{
		ReferenceDate:      now.Format("2006-01-02"),
		Budgets:            []domain.AssistantBudgetStatusDTO{},
		Goals:              []domain.AssistantGoalStatusDTO{},
		Accounts:           []AccountBalanceSnapshot{},
		CategoryExpenses:   []CategorySpendSnapshot{},
		Investments:        []InvestmentSnapshot{},
		RecentTransactions: []RecentTxnSnapshot{},
	}

	// 1. User name
	_ = r.pool.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, userID).Scan(&snap.UserName)

	// 2. Monthly income / expense / investment totals
	err = r.pool.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN type = 'receita' AND LOWER(TRIM(description)) <> 'saldo inicial' THEN amount ELSE 0 END), 0)::double precision,
			COALESCE(SUM(CASE WHEN type = 'despesa' THEN amount ELSE 0 END), 0)::double precision,
			COALESCE(SUM(CASE WHEN type = 'investimento' THEN amount ELSE 0 END), 0)::double precision
		FROM transactions
		WHERE user_id = $1
		  AND date >= $2::date AND date < $3::date
	`, userID, monthStart, monthEnd).Scan(
		&snap.Summary.MonthIncome,
		&snap.Summary.MonthExpense,
		&snap.Summary.MonthInvestment,
	)
	if err != nil {
		return snap, err
	}
	snap.Summary.MonthIncome = round2(snap.Summary.MonthIncome)
	snap.Summary.MonthExpense = round2(snap.Summary.MonthExpense)
	snap.Summary.MonthInvestment = round2(snap.Summary.MonthInvestment)
	snap.Summary.MonthBalance = round2(snap.Summary.MonthIncome - snap.Summary.MonthExpense - snap.Summary.MonthInvestment)

	// 3. Real account balances
	accRows, err := r.pool.Query(ctx, `
		SELECT
			a.name,
			a.type,
			(
				CASE
					WHEN EXISTS (
						SELECT 1 FROM transactions t0
						WHERE t0.user_id = $1 AND t0.account_id = a.id
						  AND t0.type = 'receita' AND LOWER(TRIM(t0.description)) = 'saldo inicial'
					) THEN 0
					ELSE a.initial_balance
				END
				+ COALESCE((SELECT SUM(t.amount) FROM transactions t WHERE t.user_id = $1 AND t.account_id = a.id AND (t.type = 'receita' OR (t.type = 'transferencia' AND t.transfer_direction = 'in'))), 0)
				- COALESCE((SELECT SUM(t.amount) FROM transactions t WHERE t.user_id = $1 AND t.account_id = a.id AND (t.type IN ('despesa', 'investimento') OR (t.type = 'transferencia' AND t.transfer_direction = 'out'))), 0)
			)::double precision AS balance
		FROM accounts a
		WHERE a.user_id = $1
		ORDER BY a.name ASC
	`, userID)
	if err == nil {
		defer accRows.Close()
		var totalBal float64
		for accRows.Next() {
			var a AccountBalanceSnapshot
			if err := accRows.Scan(&a.Name, &a.Type, &a.Balance); err == nil {
				a.Balance = round2(a.Balance)
				snap.Accounts = append(snap.Accounts, a)
				if a.Type != "credito" {
					totalBal += a.Balance
				}
			}
		}
		snap.Summary.TotalAccountsBalance = round2(totalBal)
	}

	// 4. Monthly and weekly spending per category (lower-cased key)
	monthCatSpend := map[string]float64{}
	catRows, err := r.pool.Query(ctx, `
		SELECT category, COALESCE(SUM(amount), 0)::double precision, COUNT(*)
		FROM transactions
		WHERE user_id = $1
		  AND type IN ('despesa', 'investimento')
		  AND date >= $2::date AND date < $3::date
		GROUP BY category
		ORDER BY SUM(amount) DESC
	`, userID, monthStart, monthEnd)
	if err == nil {
		defer catRows.Close()
		for catRows.Next() {
			var c CategorySpendSnapshot
			if err := catRows.Scan(&c.Category, &c.Total, &c.Count); err == nil {
				c.Total = round2(c.Total)
				snap.CategoryExpenses = append(snap.CategoryExpenses, c)
				monthCatSpend[strings.ToLower(strings.TrimSpace(c.Category))] += c.Total
			}
		}
	}

	weekCatSpend := map[string]float64{}
	weekRows, err := r.pool.Query(ctx, `
		SELECT LOWER(TRIM(category)), COALESCE(SUM(amount), 0)::double precision
		FROM transactions
		WHERE user_id = $1
		  AND type IN ('despesa', 'investimento')
		  AND date >= $2::date AND date < $3::date
		GROUP BY LOWER(TRIM(category))
	`, userID, weekStart, weekEnd)
	if err == nil {
		defer weekRows.Close()
		for weekRows.Next() {
			var cat string
			var total float64
			if err := weekRows.Scan(&cat, &total); err == nil {
				weekCatSpend[cat] = round2(total)
			}
		}
	}

	// 5. Real budgets from `budgets` table
	bRows, err := r.pool.Query(ctx, `
		SELECT id::text, category, limit_amount::double precision, COALESCE(period, 'monthly')
		FROM budgets
		WHERE user_id = $1
		ORDER BY category ASC
	`, userID)
	if err != nil {
		return snap, err
	}
	defer bRows.Close()
	for bRows.Next() {
		var b domain.AssistantBudgetStatusDTO
		if err := bRows.Scan(&b.ID, &b.Category, &b.LimitAmount, &b.Period); err != nil {
			return snap, err
		}
		key := strings.ToLower(strings.TrimSpace(b.Category))
		if b.Period == "weekly" {
			b.SpentAmount = round2(weekCatSpend[key])
		} else {
			b.Period = "monthly"
			b.SpentAmount = round2(monthCatSpend[key])
		}
		b.ComputeStatus()
		snap.Budgets = append(snap.Budgets, b)
	}

	// 6. Real goals from `goals` table
	gRows, err := r.pool.Query(ctx, `
		SELECT id::text, name, target::double precision, current::double precision, due_date
		FROM goals
		WHERE user_id = $1
		ORDER BY due_date NULLS LAST, created_at ASC
	`, userID)
	if err != nil {
		return snap, err
	}
	defer gRows.Close()
	for gRows.Next() {
		var g domain.AssistantGoalStatusDTO
		var due *time.Time
		if err := gRows.Scan(&g.ID, &g.Name, &g.Target, &g.Current, &due); err != nil {
			return snap, err
		}
		if due != nil {
			g.DueDate = due.Format("2006-01-02")
		}
		g.ComputeProgress()
		snap.Goals = append(snap.Goals, g)
	}

	// 7. Real investment assets
	invRows, err := r.pool.Query(ctx, `
		SELECT name, asset_type, COALESCE(ticker, ''), quantity::double precision,
		       (quantity * COALESCE(NULLIF(current_price, 0), NULLIF(average_price, 0), 0))::double precision
		FROM investment_assets
		WHERE user_id = $1
		ORDER BY (quantity * COALESCE(NULLIF(current_price, 0), NULLIF(average_price, 0), 0)) DESC
		LIMIT 20
	`, userID)
	if err == nil {
		defer invRows.Close()
		var totalInv float64
		for invRows.Next() {
			var inv InvestmentSnapshot
			if err := invRows.Scan(&inv.Name, &inv.AssetType, &inv.Ticker, &inv.Quantity, &inv.TotalValue); err == nil {
				inv.TotalValue = round2(inv.TotalValue)
				totalInv += inv.TotalValue
				snap.Investments = append(snap.Investments, inv)
			}
		}
		snap.Summary.TotalInvestedAssets = round2(totalInv)
	}

	// 8. Recent transactions (last 15 for conversational context)
	tRows, err := r.pool.Query(ctx, `
		SELECT date, type, category, description, amount::double precision
		FROM transactions
		WHERE user_id = $1
		ORDER BY date DESC, created_at DESC
		LIMIT 15
	`, userID)
	if err == nil {
		defer tRows.Close()
		for tRows.Next() {
			var t RecentTxnSnapshot
			var dt time.Time
			if err := tRows.Scan(&dt, &t.Type, &t.Category, &t.Description, &t.Amount); err == nil {
				t.Date = dt.Format("2006-01-02")
				t.Amount = round2(t.Amount)
				snap.RecentTransactions = append(snap.RecentTransactions, t)
			}
		}
	}

	// 9. Saved impulse stats this month
	savedTotal, savedCount, err := r.GetMonthSavedStats(ctx, userID)
	if err == nil {
		snap.Summary.TotalSavedMonth = savedTotal
		snap.Summary.SavedCountMonth = savedCount
	}

	return snap, nil
}

func (r *GuardianRepo) GetMonthSavedStats(ctx context.Context, userID string) (float64, int, error) {
	var total float64
	var count int
	err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount), 0)::double precision, COUNT(*)
		FROM guardian_impulse_logs
		WHERE user_id = $1
		  AND user_decision = 'SAVED'
		  AND date_trunc('month', created_at) = date_trunc('month', NOW())
	`, userID).Scan(&total, &count)
	if err != nil {
		return 0, 0, err
	}
	return round2(total), count, nil
}

// ── Assistant User AI Settings (Multi-Provider Vault) ────────

func (r *GuardianRepo) GetAssistantSettings(ctx context.Context, userID string) (domain.AssistantUserSettings, error) {
	var s domain.AssistantUserSettings
	var updatedAt time.Time
	err := r.pool.QueryRow(ctx, `
		SELECT provider, model, api_key, updated_at
		FROM assistant_settings
		WHERE user_id = $1
	`, userID).Scan(&s.Provider, &s.Model, &s.APIKey, &updatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.AssistantUserSettings{Provider: "groq"}, nil
	}
	if err != nil {
		return domain.AssistantUserSettings{}, err
	}
	s.UpdatedAt = domain.FormatTimeUTC(updatedAt)

	// Prefer the key stored for this active provider in assistant_provider_keys
	if pk, err := r.GetProviderKey(ctx, userID, s.Provider); err == nil && pk.APIKey != "" {
		s.APIKey = pk.APIKey
		if s.Model == "" && pk.Model != "" {
			s.Model = pk.Model
		}
	}
	return s, nil
}

func (r *GuardianRepo) GetProviderKey(ctx context.Context, userID, provider string) (domain.AssistantUserSettings, error) {
	var s domain.AssistantUserSettings
	var updatedAt time.Time
	err := r.pool.QueryRow(ctx, `
		SELECT provider, model, api_key, updated_at
		FROM assistant_provider_keys
		WHERE user_id = $1 AND provider = $2
	`, userID, provider).Scan(&s.Provider, &s.Model, &s.APIKey, &updatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.AssistantUserSettings{Provider: provider}, nil
	}
	if err != nil {
		return domain.AssistantUserSettings{}, err
	}
	s.UpdatedAt = domain.FormatTimeUTC(updatedAt)
	return s, nil
}

func (r *GuardianRepo) ListProviderKeys(ctx context.Context, userID string) ([]domain.AssistantUserSettings, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT provider, model, api_key, updated_at
		FROM assistant_provider_keys
		WHERE user_id = $1
		ORDER BY updated_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.AssistantUserSettings, 0, 4)
	for rows.Next() {
		var s domain.AssistantUserSettings
		var updatedAt time.Time
		if err := rows.Scan(&s.Provider, &s.Model, &s.APIKey, &updatedAt); err != nil {
			return nil, err
		}
		s.UpdatedAt = domain.FormatTimeUTC(updatedAt)
		items = append(items, s)
	}
	return items, rows.Err()
}

func (r *GuardianRepo) UpsertAssistantSettings(
	ctx context.Context,
	userID string,
	provider, model, apiKey string,
	clearKey bool,
) (domain.AssistantUserSettings, error) {
	existingForProv, err := r.GetProviderKey(ctx, userID, provider)
	if err != nil {
		return domain.AssistantUserSettings{}, err
	}

	finalKey := existingForProv.APIKey
	if clearKey {
		finalKey = ""
	} else if strings.TrimSpace(apiKey) != "" {
		finalKey = strings.TrimSpace(apiKey)
	}

	if clearKey {
		_, err = r.pool.Exec(ctx, `
			DELETE FROM assistant_provider_keys
			WHERE user_id = $1 AND provider = $2
		`, userID, provider)
		if err != nil {
			return domain.AssistantUserSettings{}, err
		}
	} else if finalKey != "" {
		_, err = r.pool.Exec(ctx, `
			INSERT INTO assistant_provider_keys (user_id, provider, model, api_key, updated_at)
			VALUES ($1, $2, $3, $4, NOW())
			ON CONFLICT (user_id, provider) DO UPDATE
			SET model = EXCLUDED.model,
			    api_key = EXCLUDED.api_key,
			    updated_at = NOW()
		`, userID, provider, model, finalKey)
		if err != nil {
			return domain.AssistantUserSettings{}, err
		}
	}

	// If the user cleared the active provider key, switch active provider to another saved one if available
	activeProvider := provider
	activeModel := model
	activeKey := finalKey
	if clearKey {
		if others, listErr := r.ListProviderKeys(ctx, userID); listErr == nil && len(others) > 0 {
			activeProvider = others[0].Provider
			activeModel = others[0].Model
			activeKey = others[0].APIKey
		}
	}

	var s domain.AssistantUserSettings
	var updatedAt time.Time
	err = r.pool.QueryRow(ctx, `
		INSERT INTO assistant_settings (user_id, provider, model, api_key, updated_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (user_id) DO UPDATE
		SET provider = EXCLUDED.provider,
		    model = EXCLUDED.model,
		    api_key = EXCLUDED.api_key,
		    updated_at = NOW()
		RETURNING provider, model, api_key, updated_at
	`, userID, activeProvider, activeModel, activeKey).Scan(&s.Provider, &s.Model, &s.APIKey, &updatedAt)
	if err != nil {
		return domain.AssistantUserSettings{}, err
	}
	s.UpdatedAt = domain.FormatTimeUTC(updatedAt)
	return s, nil
}

// ── Chat Messages ────────────────────────────────────────────

func (r *GuardianRepo) ListChatMessages(ctx context.Context, userID string, limit int) ([]domain.AssistantChatMessageDTO, error) {
	if limit <= 0 {
		limit = 30
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, role, content, created_at
		FROM (
			SELECT id, role, content, created_at
			FROM assistant_messages
			WHERE user_id = $1
			ORDER BY created_at DESC, id DESC
			LIMIT $2
		) sub
		ORDER BY created_at ASC, id ASC
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.AssistantChatMessageDTO, 0, limit)
	for rows.Next() {
		var m domain.AssistantChatMessageDTO
		var createdAt time.Time
		if err := rows.Scan(&m.ID, &m.Role, &m.Content, &createdAt); err != nil {
			return nil, err
		}
		m.CreatedAt = domain.FormatTimeUTC(createdAt)
		items = append(items, m)
	}
	return items, rows.Err()
}

func (r *GuardianRepo) CreateChatMessage(ctx context.Context, userID, role, content string) (domain.AssistantChatMessageDTO, error) {
	var m domain.AssistantChatMessageDTO
	var createdAt time.Time
	err := r.pool.QueryRow(ctx, `
		INSERT INTO assistant_messages (user_id, role, content, created_at)
		VALUES ($1, $2, $3, NOW())
		RETURNING id, role, content, created_at
	`, userID, role, content).Scan(&m.ID, &m.Role, &m.Content, &createdAt)
	if err != nil {
		return domain.AssistantChatMessageDTO{}, err
	}
	m.CreatedAt = domain.FormatTimeUTC(createdAt)
	return m, nil
}

func (r *GuardianRepo) ClearChatMessages(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM assistant_messages WHERE user_id = $1`, userID)
	return err
}

// ── Impulse Spend Logs & Decisions (Linked to Real Goals) ────

func (r *GuardianRepo) ListRecentDecisions(ctx context.Context, userID string, limit int) ([]domain.GuardianImpulseLogDTO, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := r.pool.Query(ctx, `
		SELECT l.id, l.user_id::text, l.item_description, l.amount::double precision,
		       l.category_slug, l.ai_verdict, l.ai_message, l.user_decision,
		       COALESCE(l.goal_id::text, ''), COALESCE(g.name, ''), l.created_at
		FROM guardian_impulse_logs l
		LEFT JOIN goals g ON g.id = l.goal_id
		WHERE l.user_id = $1
		ORDER BY l.created_at DESC, l.id DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.GuardianImpulseLogDTO, 0, limit)
	for rows.Next() {
		var dto domain.GuardianImpulseLogDTO
		var createdAt time.Time
		if err := rows.Scan(
			&dto.ID,
			&dto.UserID,
			&dto.ItemDescription,
			&dto.Amount,
			&dto.Category,
			&dto.AIVerdict,
			&dto.AIMessage,
			&dto.UserDecision,
			&dto.GoalID,
			&dto.GoalName,
			&createdAt,
		); err != nil {
			return nil, err
		}
		dto.CreatedAt = domain.FormatTimeUTC(createdAt)
		enrichImpulseLogFromMessage(&dto)
		items = append(items, dto)
	}
	return items, rows.Err()
}

func (r *GuardianRepo) CreateImpulseLog(
	ctx context.Context,
	userID, description string,
	amount float64,
	category, aiVerdict, aiMessage string,
) (domain.GuardianImpulseLogDTO, error) {
	cat := strings.TrimSpace(category)
	if len(cat) > 64 {
		cat = cat[:64]
	}
	if cat == "" {
		cat = "Geral"
	}

	var dto domain.GuardianImpulseLogDTO
	var createdAt time.Time
	err := r.pool.QueryRow(ctx, `
		INSERT INTO guardian_impulse_logs (user_id, item_description, amount, category_slug, ai_verdict, ai_message, user_decision, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, 'PENDING', NOW())
		RETURNING id, user_id::text, item_description, amount::double precision, category_slug, ai_verdict, ai_message, user_decision, created_at
	`, userID, description, amount, cat, aiVerdict, aiMessage).Scan(
		&dto.ID,
		&dto.UserID,
		&dto.ItemDescription,
		&dto.Amount,
		&dto.Category,
		&dto.AIVerdict,
		&dto.AIMessage,
		&dto.UserDecision,
		&createdAt,
	)
	if err != nil {
		return domain.GuardianImpulseLogDTO{}, err
	}
	dto.CreatedAt = domain.FormatTimeUTC(createdAt)
	enrichImpulseLogFromMessage(&dto)
	return dto, nil
}

// ConfirmDecision records SAVED or SPENT and, when SAVED with a real goalID,
// atomically adds the saved amount to the user's real goal in `goals`.
func (r *GuardianRepo) ConfirmDecision(
	ctx context.Context,
	userID string,
	logID int64,
	decision string,
	goalID string,
) (domain.GuardianImpulseLogDTO, *domain.AssistantGoalStatusDTO, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.GuardianImpulseLogDTO{}, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var dto domain.GuardianImpulseLogDTO
	var createdAt time.Time
	err = tx.QueryRow(ctx, `
		SELECT id, user_id::text, item_description, amount::double precision, category_slug, ai_verdict, ai_message, user_decision, created_at
		FROM guardian_impulse_logs
		WHERE id = $1 AND user_id = $2
		FOR UPDATE
	`, logID, userID).Scan(
		&dto.ID,
		&dto.UserID,
		&dto.ItemDescription,
		&dto.Amount,
		&dto.Category,
		&dto.AIVerdict,
		&dto.AIMessage,
		&dto.UserDecision,
		&createdAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.GuardianImpulseLogDTO{}, nil, domain.ErrNotFound
	}
	if err != nil {
		return domain.GuardianImpulseLogDTO{}, nil, err
	}

	var updatedGoal *domain.AssistantGoalStatusDTO
	trimmedGoalID := strings.TrimSpace(goalID)

	if dto.UserDecision == "PENDING" {
		if decision == "SAVED" && trimmedGoalID != "" {
			var g domain.AssistantGoalStatusDTO
			var due *time.Time
			err = tx.QueryRow(ctx, `
				UPDATE goals
				SET current = current + $3, updated_at = NOW()
				WHERE id = $1::uuid AND user_id = $2
				RETURNING id::text, name, target::double precision, current::double precision, due_date
			`, trimmedGoalID, userID, dto.Amount).Scan(&g.ID, &g.Name, &g.Target, &g.Current, &due)
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.GuardianImpulseLogDTO{}, nil, errors.New("selected goal not found")
			}
			if err != nil {
				return domain.GuardianImpulseLogDTO{}, nil, err
			}
			if due != nil {
				g.DueDate = due.Format("2006-01-02")
			}
			g.ComputeProgress()
			updatedGoal = &g
			dto.GoalID = g.ID
			dto.GoalName = g.Name

			_, err = tx.Exec(ctx, `
				UPDATE guardian_impulse_logs
				SET user_decision = $3, goal_id = $4::uuid
				WHERE id = $1 AND user_id = $2
			`, logID, userID, decision, g.ID)
			if err != nil {
				return domain.GuardianImpulseLogDTO{}, nil, err
			}
		} else {
			_, err = tx.Exec(ctx, `
				UPDATE guardian_impulse_logs
				SET user_decision = $3
				WHERE id = $1 AND user_id = $2
			`, logID, userID, decision)
			if err != nil {
				return domain.GuardianImpulseLogDTO{}, nil, err
			}
		}
		dto.UserDecision = decision
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.GuardianImpulseLogDTO{}, nil, err
	}

	dto.CreatedAt = domain.FormatTimeUTC(createdAt)
	enrichImpulseLogFromMessage(&dto)
	return dto, updatedGoal, nil
}

func enrichImpulseLogFromMessage(dto *domain.GuardianImpulseLogDTO) {
	if dto == nil || strings.TrimSpace(dto.AIMessage) == "" {
		return
	}
	var parsed struct {
		Headline string `json:"headline"`
		Argument string `json:"argument"`
	}
	if err := json.Unmarshal([]byte(dto.AIMessage), &parsed); err == nil {
		dto.Headline = parsed.Headline
		dto.Argument = parsed.Argument
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
