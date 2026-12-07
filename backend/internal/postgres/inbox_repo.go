package postgres

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"gestao/backend/internal/domain"
	"gestao/backend/internal/inbox"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PendingNotificationDTO struct {
	ID                 string  `json:"id"`
	SourceApp          string  `json:"sourceApp"`
	RawTitle           string  `json:"rawTitle"`
	RawBody            string  `json:"rawBody"`
	ParsedAmount       float64 `json:"parsedAmount"`
	ParsedDescription  string  `json:"parsedDescription"`
	ParsedType         string  `json:"parsedType"`
	ParsedMethod       string  `json:"parsedMethod"`
	SuggestedCategory  string  `json:"suggestedCategory"`
	SuggestedAccountID string  `json:"suggestedAccountId,omitempty"`
	Status             string  `json:"status"`
	ReceivedAt         string  `json:"receivedAt"`
	CreatedAt          string  `json:"createdAt"`
}

type InboxSettingsDTO struct {
	InboxToken     string   `json:"inboxToken"`
	CaptureEnabled bool     `json:"captureEnabled"`
	EnabledBanks   []string `json:"enabledBanks"`
	UpdatedAt      string   `json:"updatedAt"`
}

type InboxRepo struct {
	pool *pgxpool.Pool
}

func NewInboxRepo(pool *pgxpool.Pool) *InboxRepo {
	return &InboxRepo{pool: pool}
}

func generateInboxToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return "gfi_" + hex.EncodeToString(b)
}

func (r *InboxRepo) EnsureSettings(ctx context.Context, userID string) (InboxSettingsDTO, error) {
	defaultBanksJSON, _ := json.Marshal(inbox.DefaultEnabledBanks())
	token := generateInboxToken()

	_, err := r.pool.Exec(ctx,
		`INSERT INTO user_inbox_settings (user_id, inbox_token, capture_enabled, enabled_banks, updated_at)
		 VALUES ($1, $2, TRUE, $3::jsonb, NOW())
		 ON CONFLICT (user_id) DO NOTHING`,
		userID, token, string(defaultBanksJSON),
	)
	if err != nil {
		return InboxSettingsDTO{}, err
	}

	var (
		dto       InboxSettingsDTO
		banksRaw  []byte
		updatedAt time.Time
	)
	err = r.pool.QueryRow(ctx,
		`SELECT inbox_token, capture_enabled, enabled_banks, updated_at
		 FROM user_inbox_settings WHERE user_id = $1`, userID,
	).Scan(&dto.InboxToken, &dto.CaptureEnabled, &banksRaw, &updatedAt)
	if err != nil {
		return InboxSettingsDTO{}, err
	}
	_ = json.Unmarshal(banksRaw, &dto.EnabledBanks)
	if dto.EnabledBanks == nil {
		dto.EnabledBanks = inbox.DefaultEnabledBanks()
	}
	dto.UpdatedAt = domain.FormatTimeUTC(updatedAt)
	return dto, nil
}

func (r *InboxRepo) UpdateSettings(ctx context.Context, userID string, captureEnabled bool, enabledBanks []string) (InboxSettingsDTO, error) {
	if _, err := r.EnsureSettings(ctx, userID); err != nil {
		return InboxSettingsDTO{}, err
	}
	if enabledBanks == nil {
		enabledBanks = []string{}
	}
	banksJSON, _ := json.Marshal(enabledBanks)
	var (
		dto       InboxSettingsDTO
		banksRaw  []byte
		updatedAt time.Time
	)
	err := r.pool.QueryRow(ctx,
		`UPDATE user_inbox_settings
		 SET capture_enabled = $1, enabled_banks = $2::jsonb, updated_at = NOW()
		 WHERE user_id = $3
		 RETURNING inbox_token, capture_enabled, enabled_banks, updated_at`,
		captureEnabled, string(banksJSON), userID,
	).Scan(&dto.InboxToken, &dto.CaptureEnabled, &banksRaw, &updatedAt)
	if err != nil {
		return InboxSettingsDTO{}, err
	}
	_ = json.Unmarshal(banksRaw, &dto.EnabledBanks)
	dto.UpdatedAt = domain.FormatTimeUTC(updatedAt)
	return dto, nil
}

func (r *InboxRepo) RotateToken(ctx context.Context, userID string) (InboxSettingsDTO, error) {
	if _, err := r.EnsureSettings(ctx, userID); err != nil {
		return InboxSettingsDTO{}, err
	}
	newToken := generateInboxToken()
	var (
		dto       InboxSettingsDTO
		banksRaw  []byte
		updatedAt time.Time
	)
	err := r.pool.QueryRow(ctx,
		`UPDATE user_inbox_settings
		 SET inbox_token = $1, updated_at = NOW()
		 WHERE user_id = $2
		 RETURNING inbox_token, capture_enabled, enabled_banks, updated_at`,
		newToken, userID,
	).Scan(&dto.InboxToken, &dto.CaptureEnabled, &banksRaw, &updatedAt)
	if err != nil {
		return InboxSettingsDTO{}, err
	}
	_ = json.Unmarshal(banksRaw, &dto.EnabledBanks)
	dto.UpdatedAt = domain.FormatTimeUTC(updatedAt)
	return dto, nil
}

func (r *InboxRepo) FindUserIDByToken(ctx context.Context, token string) (string, error) {
	var userID string
	err := r.pool.QueryRow(ctx,
		`SELECT user_id::text FROM user_inbox_settings WHERE inbox_token = $1`, token,
	).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	return userID, err
}

func (r *InboxRepo) InsertPending(ctx context.Context, userID string, rawTitle, rawBody string, parsed inbox.ParsedNotification, suggestedAccountID string, receivedAt time.Time) (PendingNotificationDTO, bool, error) {
	id := domain.MustUUID()
	var accParam any
	if suggestedAccountID != "" {
		accParam = suggestedAccountID
	}

	var (
		dto       PendingNotificationDTO
		accOut    *string
		recAt     time.Time
		createdAt time.Time
	)
	err := r.pool.QueryRow(ctx,
		`INSERT INTO pending_notifications (
			id, user_id, source_app, raw_title, raw_body,
			parsed_amount, parsed_description, parsed_type, parsed_method,
			suggested_category, suggested_account_id, status, dedupe_hash, received_at, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'pending',$12,$13,NOW())
		ON CONFLICT (user_id, dedupe_hash) DO NOTHING
		RETURNING id::text, source_app, raw_title, raw_body, parsed_amount::float8,
		          parsed_description, parsed_type, parsed_method, suggested_category,
		          suggested_account_id::text, status, received_at, created_at`,
		id, userID, parsed.SourceApp, rawTitle, rawBody,
		parsed.Amount, parsed.Description, parsed.Type, parsed.Method,
		parsed.SuggestedCategory, accParam, parsed.DedupeHash, receivedAt.UTC(),
	).Scan(
		&dto.ID, &dto.SourceApp, &dto.RawTitle, &dto.RawBody, &dto.ParsedAmount,
		&dto.ParsedDescription, &dto.ParsedType, &dto.ParsedMethod, &dto.SuggestedCategory,
		&accOut, &dto.Status, &recAt, &createdAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return PendingNotificationDTO{}, true, nil // Duplicate within window
	}
	if err != nil {
		return PendingNotificationDTO{}, false, err
	}
	if accOut != nil {
		dto.SuggestedAccountID = *accOut
	}
	dto.ReceivedAt = domain.FormatTimeUTC(recAt)
	dto.CreatedAt = domain.FormatTimeUTC(createdAt)
	return dto, false, nil
}

func (r *InboxRepo) ListPending(ctx context.Context, userID string) ([]PendingNotificationDTO, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id::text, source_app, raw_title, raw_body, parsed_amount::float8,
		        parsed_description, parsed_type, parsed_method, suggested_category,
		        suggested_account_id::text, status, received_at, created_at
		 FROM pending_notifications
		 WHERE user_id = $1 AND status = 'pending'
		 ORDER BY received_at DESC, created_at DESC
		 LIMIT 100`, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]PendingNotificationDTO, 0)
	for rows.Next() {
		var (
			dto       PendingNotificationDTO
			accOut    *string
			recAt     time.Time
			createdAt time.Time
		)
		if err := rows.Scan(
			&dto.ID, &dto.SourceApp, &dto.RawTitle, &dto.RawBody, &dto.ParsedAmount,
			&dto.ParsedDescription, &dto.ParsedType, &dto.ParsedMethod, &dto.SuggestedCategory,
			&accOut, &dto.Status, &recAt, &createdAt,
		); err != nil {
			return nil, err
		}
		if accOut != nil {
			dto.SuggestedAccountID = *accOut
		}
		dto.ReceivedAt = domain.FormatTimeUTC(recAt)
		dto.CreatedAt = domain.FormatTimeUTC(createdAt)
		items = append(items, dto)
	}
	return items, rows.Err()
}

func (r *InboxRepo) FindByID(ctx context.Context, id, userID string) (PendingNotificationDTO, error) {
	var (
		dto       PendingNotificationDTO
		accOut    *string
		recAt     time.Time
		createdAt time.Time
	)
	err := r.pool.QueryRow(ctx,
		`SELECT id::text, source_app, raw_title, raw_body, parsed_amount::float8,
		        parsed_description, parsed_type, parsed_method, suggested_category,
		        suggested_account_id::text, status, received_at, created_at
		 FROM pending_notifications
		 WHERE id = $1 AND user_id = $2`, id, userID,
	).Scan(
		&dto.ID, &dto.SourceApp, &dto.RawTitle, &dto.RawBody, &dto.ParsedAmount,
		&dto.ParsedDescription, &dto.ParsedType, &dto.ParsedMethod, &dto.SuggestedCategory,
		&accOut, &dto.Status, &recAt, &createdAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return PendingNotificationDTO{}, domain.ErrNotFound
	}
	if err != nil {
		return PendingNotificationDTO{}, err
	}
	if accOut != nil {
		dto.SuggestedAccountID = *accOut
	}
	dto.ReceivedAt = domain.FormatTimeUTC(recAt)
	dto.CreatedAt = domain.FormatTimeUTC(createdAt)
	return dto, nil
}

func (r *InboxRepo) MarkStatus(ctx context.Context, id, userID, status string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE pending_notifications SET status = $1 WHERE id = $2 AND user_id = $3`,
		status, id, userID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
