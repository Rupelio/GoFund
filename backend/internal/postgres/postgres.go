package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"gestao/backend/internal/config"
	"gestao/backend/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// NewPool creates a connection pool with configurable retry.
func NewPool(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	var lastErr error

	poolCfg, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}

	poolCfg.MaxConns = cfg.DBMaxConns
	poolCfg.MinConns = cfg.DBMinConns
	poolCfg.MaxConnLifetime = 2 * time.Hour
	poolCfg.MaxConnIdleTime = cfg.DBMaxConnIdleTime
	poolCfg.HealthCheckPeriod = 1 * time.Minute

	for attempt := 1; attempt <= cfg.DBConnectRetries; attempt++ {
		pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
		if err != nil {
			lastErr = err
			slog.Warn("database connection attempt failed", "attempt", attempt, "error", err)
			time.Sleep(cfg.DBConnectRetryDelay)
			continue
		}

		pingCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
		pingErr := pool.Ping(pingCtx)
		cancel()
		if pingErr == nil {
			return pool, nil
		}

		lastErr = pingErr
		pool.Close()
		slog.Warn("database ping failed", "attempt", attempt, "error", pingErr)
		time.Sleep(cfg.DBConnectRetryDelay)
	}

	return nil, fmt.Errorf("database unavailable after %d attempts: %w", cfg.DBConnectRetries, lastErr)
}

// RunMigrations applies all schema migrations idempotently.
func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	if err := execStatements(ctx, pool,
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY,
			name TEXT NOT NULL,
			email TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS transactions (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			date DATE NOT NULL,
			type TEXT NOT NULL CHECK (type IN ('receita', 'despesa', 'investimento')),
			category TEXT NOT NULL,
			method TEXT NOT NULL,
			description TEXT NOT NULL,
			amount NUMERIC(12,2) NOT NULL CHECK (amount > 0),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS budgets (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			category TEXT NOT NULL,
			limit_amount NUMERIC(12,2) NOT NULL CHECK (limit_amount > 0),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (user_id, category)
		)`,
		`CREATE TABLE IF NOT EXISTS goals (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			target NUMERIC(12,2) NOT NULL CHECK (target > 0),
			current NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (current >= 0),
			due_date DATE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS projection_settings (
			user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
			months INT NOT NULL DEFAULT 6 CHECK (months >= 1 AND months <= 24),
			income NUMERIC(12,2),
			expense NUMERIC(12,2),
			investment NUMERIC(12,2),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
	); err != nil {
		return err
	}

	legacyUserID, err := ensureMigrationUser(ctx, pool)
	if err != nil {
		return err
	}
	if err := migrateLegacyTables(ctx, pool, legacyUserID); err != nil {
		return err
	}

	// Recurring transaction support.
	if err := execStatements(ctx, pool,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS recurrence TEXT NOT NULL DEFAULT 'none'`,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS recurrence_end DATE`,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS installments INT NOT NULL DEFAULT 0`,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS dedupe_key TEXT`,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS source_id TEXT`,
	); err != nil {
		return err
	}

	// Categories & Accounts.
	if err := execStatements(ctx, pool,
		`CREATE TABLE IF NOT EXISTS categories (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			type TEXT NOT NULL CHECK (type IN ('receita', 'despesa', 'investimento', 'todas')),
			icon TEXT NOT NULL DEFAULT '📁',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (user_id, name)
		)`,
		`CREATE TABLE IF NOT EXISTS accounts (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			type TEXT NOT NULL CHECK (type IN ('corrente', 'poupanca', 'carteira', 'investimento')),
			initial_balance NUMERIC(12,2) NOT NULL DEFAULT 0,
			color TEXT NOT NULL DEFAULT '#5e7fff',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (user_id, name)
		)`,
		`CREATE TABLE IF NOT EXISTS investment_assets (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			asset_type TEXT NOT NULL CHECK (asset_type IN ('renda_fixa', 'acao', 'etf', 'fii', 'fundo', 'cripto', 'outro')),
			category TEXT NOT NULL DEFAULT 'Investimentos',
			ticker TEXT,
			pricing_source TEXT NOT NULL DEFAULT 'manual' CHECK (pricing_source IN ('manual', 'market')),
			quantity NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (quantity >= 0),
			average_price NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (average_price >= 0),
			current_price NUMERIC(20,8),
			annual_yield_rate NUMERIC(10,4),
			expected_profile TEXT NOT NULL DEFAULT 'base' CHECK (expected_profile IN ('conservador', 'base', 'agressivo')),
			currency TEXT NOT NULL DEFAULT 'BRL',
			notes TEXT,
			last_quote_at TIMESTAMPTZ,
			last_quote_change NUMERIC(10,4),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (user_id, name)
		)`,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS account_id UUID REFERENCES accounts(id) ON DELETE SET NULL`,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS transfer_direction TEXT`,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS transfer_counterparty TEXT`,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS transfer_group_id TEXT`,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS transfer_from_account_id UUID REFERENCES accounts(id) ON DELETE SET NULL`,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS transfer_to_account_id UUID REFERENCES accounts(id) ON DELETE SET NULL`,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS import_batch_id UUID`,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS import_job_id UUID`,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS import_file_name TEXT`,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS import_row_index INT`,
		`CREATE TABLE IF NOT EXISTS transaction_import_jobs (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			batch_id UUID NOT NULL,
			status TEXT NOT NULL CHECK (status IN ('pending', 'running', 'completed', 'failed')),
			total_rows INT NOT NULL DEFAULT 0,
			processed_rows INT NOT NULL DEFAULT 0,
			valid_rows INT NOT NULL DEFAULT 0,
			imported_rows INT NOT NULL DEFAULT 0,
			duplicates_rows INT NOT NULL DEFAULT 0,
			invalid_rows INT NOT NULL DEFAULT 0,
			failed_rows INT NOT NULL DEFAULT 0,
			files_json JSONB NOT NULL DEFAULT '[]'::jsonb,
			error_message TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			started_at TIMESTAMPTZ,
			finished_at TIMESTAMPTZ,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
	); err != nil {
		return err
	}

	return execStatements(ctx, pool,
		`CREATE INDEX IF NOT EXISTS idx_transactions_user_date ON transactions (user_id, date DESC, created_at DESC)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_transactions_user_dedupe_key ON transactions (user_id, dedupe_key) WHERE dedupe_key IS NOT NULL`,
		`CREATE INDEX IF NOT EXISTS idx_goals_user_due_date ON goals (user_id, due_date)`,
		`CREATE INDEX IF NOT EXISTS idx_categories_user ON categories (user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_accounts_user ON accounts (user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_investment_assets_user ON investment_assets (user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_investment_assets_ticker ON investment_assets (ticker) WHERE ticker IS NOT NULL`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_account ON transactions (account_id)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_transfer_from ON transactions (transfer_from_account_id) WHERE transfer_from_account_id IS NOT NULL`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_transfer_to ON transactions (transfer_to_account_id) WHERE transfer_to_account_id IS NOT NULL`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_transfer_group ON transactions (user_id, transfer_group_id) WHERE transfer_group_id IS NOT NULL`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_import_batch ON transactions (user_id, import_batch_id) WHERE import_batch_id IS NOT NULL`,
		`CREATE INDEX IF NOT EXISTS idx_import_jobs_user_created ON transaction_import_jobs (user_id, created_at DESC)`,
		`CREATE TABLE IF NOT EXISTS password_reset_tokens (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			token TEXT NOT NULL UNIQUE,
			expires_at TIMESTAMPTZ NOT NULL,
			used BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_reset_tokens_token ON password_reset_tokens (token) WHERE used = FALSE`,
		// Migrate transaction type CHECK to include 'transferencia'
		`DO $$ BEGIN
			ALTER TABLE transactions DROP CONSTRAINT IF EXISTS transactions_type_check;
			ALTER TABLE transactions ADD CONSTRAINT transactions_type_check CHECK (type IN ('receita', 'despesa', 'investimento', 'transferencia'));
		END $$`,
		// Ensure transfer direction accepts only known values.
		`DO $$ BEGIN
			ALTER TABLE transactions DROP CONSTRAINT IF EXISTS transactions_transfer_direction_check;
			ALTER TABLE transactions ADD CONSTRAINT transactions_transfer_direction_check CHECK (transfer_direction IS NULL OR transfer_direction IN ('in', 'out'));
		END $$`,
		// Migrate account type CHECK to include 'credito'
		`DO $$ BEGIN
			ALTER TABLE accounts DROP CONSTRAINT IF EXISTS accounts_type_check;
			ALTER TABLE accounts ADD CONSTRAINT accounts_type_check CHECK (type IN ('corrente', 'poupanca', 'carteira', 'investimento', 'credito'));
		END $$`,
		// Optional backfill: classify old transfer-like rows as transferencia when category/method/description agree.
		`UPDATE transactions
		 SET type = 'transferencia'
		 WHERE type IN ('receita', 'despesa')
		   AND (lower(category) = 'transferência' OR lower(category) = 'transferencia')
		   AND method IN ('pix', 'transferencia')
		   AND description ~* '(transfer|pix|ted|doc|ag[eê]ncia:|conta:)'
		   AND description !~* '(sal[aá]rio|folha|pro\\s*labore|honor[aá]rio|fatura|boleto|internet|energia|[aá]gua|g[aá]s)'`,
		// Backfill transfer direction from description/type.
		`UPDATE transactions
		 SET transfer_direction = CASE
			WHEN description ~* '(recebid[ao]|creditad[ao]|entrada|depositad[ao])' THEN 'in'
			WHEN description ~* '(enviad[ao]|debitad[ao]|saida)' THEN 'out'
			WHEN type = 'receita' THEN 'in'
			WHEN type = 'despesa' THEN 'out'
			ELSE transfer_direction
		 END
		 WHERE transfer_direction IS NULL
		   AND (type = 'transferencia' OR lower(category) = 'transferência' OR lower(category) = 'transferencia')`,
		// Backfill linked account side for transfer rows.
		`UPDATE transactions
		 SET transfer_from_account_id = account_id
		 WHERE transfer_from_account_id IS NULL
		   AND account_id IS NOT NULL
		   AND transfer_direction = 'out'
		   AND (type = 'transferencia' OR lower(category) = 'transferência' OR lower(category) = 'transferencia')`,
		`UPDATE transactions
		 SET transfer_to_account_id = account_id
		 WHERE transfer_to_account_id IS NULL
		   AND account_id IS NOT NULL
		   AND transfer_direction = 'in'
		   AND (type = 'transferencia' OR lower(category) = 'transferência' OR lower(category) = 'transferencia')`,
		// Repair imported rows affected by transfer-type overclassification:
		// some PIX entries were imported as type=transferencia when they were
		// real inflow/outflow movements (receita/despesa).
		`UPDATE transactions
		 SET type = CASE
			WHEN description ~* '(recebid[ao]|creditad[ao]|entrada)' THEN 'receita'
			WHEN description ~* '(enviad[ao]|debitad[ao]|saida)' THEN 'despesa'
			ELSE type
		 END
		 WHERE type = 'transferencia'
		   AND import_batch_id IS NOT NULL
		   AND method IN ('pix', 'transferencia')
		   AND (lower(category) = 'transferência' OR lower(category) = 'transferencia')`,
		// Migrate legacy initial-balance transactions to a supported method.
		`UPDATE transactions
		 SET method = 'transferencia'
		 WHERE description = 'Saldo inicial'
		   AND method = 'outros'`,
		// Budget period support (monthly or weekly)
		`ALTER TABLE budgets ADD COLUMN IF NOT EXISTS period TEXT NOT NULL DEFAULT 'monthly'`,
		`DO $$ BEGIN
			ALTER TABLE budgets DROP CONSTRAINT IF EXISTS budgets_period_check;
			ALTER TABLE budgets ADD CONSTRAINT budgets_period_check CHECK (period IN ('monthly', 'weekly'));
		END $$`,
		// Financial Assistant tables (chat, impulse savings linked to real goals, AI settings)
		`CREATE TABLE IF NOT EXISTS guardian_impulse_logs (
			id SERIAL PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			item_description VARCHAR(255) NOT NULL,
			amount NUMERIC(10,2) NOT NULL,
			category_slug VARCHAR(64) NOT NULL,
			ai_verdict VARCHAR(16) NOT NULL CHECK (ai_verdict IN ('APPROVED', 'DENIED', 'WARNING')),
			ai_message TEXT NOT NULL,
			user_decision VARCHAR(16) NOT NULL DEFAULT 'PENDING' CHECK (user_decision IN ('SAVED', 'SPENT', 'PENDING')),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE guardian_impulse_logs ADD COLUMN IF NOT EXISTS goal_id UUID REFERENCES goals(id) ON DELETE SET NULL`,
		`CREATE INDEX IF NOT EXISTS idx_guardian_impulse_logs_user_created ON guardian_impulse_logs (user_id, created_at DESC)`,
		`CREATE TABLE IF NOT EXISTS assistant_messages (
			id SERIAL PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			role TEXT NOT NULL CHECK (role IN ('user', 'assistant')),
			content TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_assistant_messages_user_created ON assistant_messages (user_id, created_at DESC, id DESC)`,
		`CREATE TABLE IF NOT EXISTS assistant_settings (
			user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
			provider TEXT NOT NULL DEFAULT 'gemini' CHECK (provider IN ('gemini', 'openai', 'groq', 'openrouter')),
			model TEXT NOT NULL DEFAULT '',
			api_key TEXT NOT NULL DEFAULT '',
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS assistant_provider_keys (
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			provider TEXT NOT NULL CHECK (provider IN ('gemini', 'openai', 'groq', 'openrouter')),
			model TEXT NOT NULL DEFAULT '',
			api_key TEXT NOT NULL DEFAULT '',
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			PRIMARY KEY (user_id, provider)
		)`,
		// Migrate existing single-provider key from assistant_settings into assistant_provider_keys
		`INSERT INTO assistant_provider_keys (user_id, provider, model, api_key, updated_at)
		 SELECT user_id, provider, model, api_key, updated_at
		 FROM assistant_settings
		 WHERE api_key <> ''
		 ON CONFLICT (user_id, provider) DO NOTHING`,
		// Mobile notification inbox (automatic bank capture + per-user webhook token)
		`CREATE TABLE IF NOT EXISTS pending_notifications (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			source_app TEXT NOT NULL DEFAULT 'Banco',
			raw_title TEXT NOT NULL DEFAULT '',
			raw_body TEXT NOT NULL DEFAULT '',
			parsed_amount NUMERIC(12,2) NOT NULL CHECK (parsed_amount > 0),
			parsed_description TEXT NOT NULL,
			parsed_type TEXT NOT NULL CHECK (parsed_type IN ('despesa', 'receita')),
			parsed_method TEXT NOT NULL DEFAULT 'outros',
			suggested_category TEXT NOT NULL DEFAULT 'Outros',
			suggested_account_id UUID REFERENCES accounts(id) ON DELETE SET NULL,
			status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'confirmed', 'dismissed')),
			dedupe_hash TEXT NOT NULL,
			received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (user_id, dedupe_hash)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_pending_notifications_user_status ON pending_notifications (user_id, status, received_at DESC)`,
		`CREATE TABLE IF NOT EXISTS user_inbox_settings (
			user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
			inbox_token TEXT NOT NULL UNIQUE,
			capture_enabled BOOLEAN NOT NULL DEFAULT TRUE,
			enabled_banks JSONB NOT NULL DEFAULT '[]'::jsonb,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
	)
}

func migrateLegacyTables(ctx context.Context, pool *pgxpool.Pool, userID string) error {
	if err := execStatements(ctx, pool,
		`ALTER TABLE transactions ADD COLUMN IF NOT EXISTS user_id UUID`,
		`ALTER TABLE budgets ADD COLUMN IF NOT EXISTS user_id UUID`,
		`ALTER TABLE goals ADD COLUMN IF NOT EXISTS user_id UUID`,
		`ALTER TABLE projection_settings ADD COLUMN IF NOT EXISTS user_id UUID`,
	); err != nil {
		return err
	}

	tables := []string{"transactions", "budgets", "goals", "projection_settings"}
	for _, t := range tables {
		if _, err := pool.Exec(ctx, fmt.Sprintf(`UPDATE %s SET user_id = $1 WHERE user_id IS NULL`, t), userID); err != nil {
			return err
		}
	}

	if err := execStatements(ctx, pool,
		`ALTER TABLE transactions ALTER COLUMN user_id SET NOT NULL`,
		`ALTER TABLE budgets ALTER COLUMN user_id SET NOT NULL`,
		`ALTER TABLE goals ALTER COLUMN user_id SET NOT NULL`,
		`ALTER TABLE projection_settings ALTER COLUMN user_id SET NOT NULL`,
		`ALTER TABLE budgets DROP CONSTRAINT IF EXISTS budgets_category_key`,
		`ALTER TABLE budgets DROP CONSTRAINT IF EXISTS budgets_user_id_category_key`,
		`ALTER TABLE budgets ADD CONSTRAINT budgets_user_id_category_key UNIQUE (user_id, category)`,
		`ALTER TABLE projection_settings DROP CONSTRAINT IF EXISTS projection_settings_id_check`,
		`ALTER TABLE projection_settings DROP CONSTRAINT IF EXISTS projection_settings_pkey`,
		`ALTER TABLE projection_settings DROP COLUMN IF EXISTS id`,
		`ALTER TABLE projection_settings ADD CONSTRAINT projection_settings_pkey PRIMARY KEY (user_id)`,
	); err != nil {
		return err
	}

	fkeys := []struct{ constraint, table string }{
		{"transactions_user_id_fkey", "transactions"},
		{"budgets_user_id_fkey", "budgets"},
		{"goals_user_id_fkey", "goals"},
		{"projection_settings_user_id_fkey", "projection_settings"},
	}
	for _, fk := range fkeys {
		stmt := fmt.Sprintf(`
			DO $$ BEGIN
				IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = '%s') THEN
					ALTER TABLE %s ADD CONSTRAINT %s FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
				END IF;
			END $$`, fk.constraint, fk.table, fk.constraint)
		if _, err := pool.Exec(ctx, stmt); err != nil {
			return err
		}
	}

	return nil
}

func ensureMigrationUser(ctx context.Context, pool *pgxpool.Pool) (string, error) {
	var existingID string
	err := pool.QueryRow(ctx, `SELECT id::text FROM users ORDER BY created_at ASC LIMIT 1`).Scan(&existingID)
	if err == nil {
		return existingID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}

	id := domain.MustUUID()
	email := fmt.Sprintf("legacy-%s@gofund.local", strings.ReplaceAll(id, "-", ""))
	hash, err := bcrypt.GenerateFromPassword([]byte(domain.MustUUID()), bcrypt.MinCost)
	if err != nil {
		return "", err
	}

	_, err = pool.Exec(ctx,
		`INSERT INTO users (id, name, email, password_hash, created_at, updated_at) VALUES ($1, $2, $3, $4, NOW(), NOW())`,
		id, "Conta Migrada", email, string(hash),
	)
	return id, err
}

func execStatements(ctx context.Context, pool *pgxpool.Pool, stmts ...string) error {
	for _, s := range stmts {
		if _, err := pool.Exec(ctx, s); err != nil {
			return err
		}
	}
	return nil
}
