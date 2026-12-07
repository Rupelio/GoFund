package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"gestao/backend/internal/domain"
	"gestao/backend/internal/inbox"
	mw "gestao/backend/internal/middleware"
	"gestao/backend/internal/postgres"
)

type InboxHandler struct {
	inboxRepo    *postgres.InboxRepo
	txnRepo      *postgres.TransactionRepo
	accRepo      *postgres.AccountRepo
	auth         *mw.Auth
	queryTimeout time.Duration
}

func NewInboxHandler(inboxRepo *postgres.InboxRepo, txnRepo *postgres.TransactionRepo, accRepo *postgres.AccountRepo, auth *mw.Auth, timeout time.Duration) *InboxHandler {
	return &InboxHandler{
		inboxRepo:    inboxRepo,
		txnRepo:      txnRepo,
		accRepo:      accRepo,
		auth:         auth,
		queryTimeout: timeout,
	}
}

type ingestRequest struct {
	SourceApp   string  `json:"sourceApp"`
	PackageName string  `json:"packageName"`
	App         string  `json:"app"`
	Title       string  `json:"title"`
	Body        string  `json:"body"`
	Text        string  `json:"text"`
	Message     string  `json:"message"`
	Amount      float64 `json:"amount"`
	ReceivedAt  string  `json:"receivedAt"`
}

// Ingest accepts bank notifications from Android (Bearer JWT) OR iOS Apple Pay Shortcut (X-Inbox-Token).
func (h *InboxHandler) Ingest(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.queryTimeout)
	defer cancel()

	userID, ok := h.resolveIngestUserID(ctx, r)
	if !ok {
		WriteError(w, http.StatusUnauthorized, "missing or invalid authentication token")
		return
	}

	var req ingestRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	bodyText := strings.TrimSpace(req.Body)
	if bodyText == "" {
		bodyText = strings.TrimSpace(req.Text)
	}
	if bodyText == "" {
		bodyText = strings.TrimSpace(req.Message)
	}
	if strings.TrimSpace(req.Title) == "" && bodyText == "" && req.Amount <= 0 {
		WriteError(w, http.StatusBadRequest, "title, body or amount is required")
		return
	}

	receivedAt := time.Now().UTC()
	if rawTs := strings.TrimSpace(req.ReceivedAt); rawTs != "" {
		if parsedTs, err := time.Parse(time.RFC3339, rawTs); err == nil {
			receivedAt = parsedTs.UTC()
		}
	}

	sourceRaw := strings.TrimSpace(req.SourceApp)
	if sourceRaw == "" {
		sourceRaw = strings.TrimSpace(req.PackageName)
	}
	if sourceRaw == "" {
		sourceRaw = strings.TrimSpace(req.App)
	}
	parsed := inbox.ParseNotification(sourceRaw, req.Title, bodyText, req.Amount, receivedAt)
	if parsed.Amount <= 0 {
		WriteError(w, http.StatusUnprocessableEntity, "could not extract a valid amount from notification")
		return
	}

	suggestedAccID := h.matchAccountBySource(ctx, userID, parsed.SourceApp, parsed.Method)
	dto, duplicate, err := h.inboxRepo.InsertPending(ctx, userID, req.Title, bodyText, parsed, suggestedAccID, receivedAt)
	if err != nil {
		slog.Error("inbox ingest failed", "error", err)
		WriteError(w, http.StatusInternalServerError, "could not store notification")
		return
	}
	if duplicate {
		WriteJSON(w, http.StatusOK, map[string]any{"duplicate": true})
		return
	}

	WriteJSON(w, http.StatusCreated, dto)
}

func (h *InboxHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), h.queryTimeout)
	defer cancel()

	items, err := h.inboxRepo.ListPending(ctx, user.ID)
	if err != nil {
		slog.Error("inbox list failed", "error", err)
		WriteError(w, http.StatusInternalServerError, "could not list pending notifications")
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"count": len(items),
	})
}

type confirmInboxRequest struct {
	Description string  `json:"description"`
	Amount      float64 `json:"amount"`
	Category    string  `json:"category"`
	Type        string  `json:"type"`
	Method      string  `json:"method"`
	AccountID   string  `json:"accountId"`
	Date        string  `json:"date"`
}

func (h *InboxHandler) Confirm(w http.ResponseWriter, r *http.Request) {
	user, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}
	id, ok := GetPathID(r, "id")
	if !ok {
		WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req confirmInboxRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.queryTimeout)
	defer cancel()

	notif, err := h.inboxRepo.FindByID(ctx, id, user.ID)
	if errors.Is(err, domain.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "notification not found")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "could not load notification")
		return
	}

	desc := strings.TrimSpace(req.Description)
	if desc == "" {
		desc = notif.ParsedDescription
	}
	amt := req.Amount
	if amt <= 0 {
		amt = notif.ParsedAmount
	}
	cat := strings.TrimSpace(req.Category)
	if cat == "" {
		cat = notif.SuggestedCategory
	}
	txType := strings.TrimSpace(req.Type)
	if txType == "" {
		txType = notif.ParsedType
	}
	method := strings.TrimSpace(req.Method)
	if method == "" {
		method = notif.ParsedMethod
	}
	accID := strings.TrimSpace(req.AccountID)
	if accID == "" {
		accID = notif.SuggestedAccountID
	}
	dateStr := strings.TrimSpace(req.Date)
	if dateStr == "" {
		if len(notif.ReceivedAt) >= 10 {
			dateStr = notif.ReceivedAt[:10]
		} else {
			dateStr = time.Now().Format("2006-01-02")
		}
	}

	dateVal, recEnd, payload, valErr := domain.ValidateTransactionPayload(domain.TransactionPayload{
		Date:        dateStr,
		Type:        txType,
		Category:    cat,
		Method:      method,
		Description: desc,
		Amount:      amt,
		Recurrence:  "none",
		AccountID:   accID,
	})
	if valErr != nil {
		WriteError(w, http.StatusBadRequest, valErr.Error())
		return
	}

	txn, err := h.txnRepo.Create(ctx, user.ID, dateVal, recEnd, payload)
	if err != nil {
		slog.Error("inbox confirm create transaction failed", "error", err)
		WriteError(w, http.StatusInternalServerError, "could not create transaction")
		return
	}

	if err := h.inboxRepo.MarkStatus(ctx, id, user.ID, "confirmed"); err != nil {
		slog.Warn("inbox mark confirmed failed", "error", err, "id", id)
	}

	WriteJSON(w, http.StatusCreated, map[string]any{
		"transaction": txn,
		"confirmedId": id,
	})
}

func (h *InboxHandler) Dismiss(w http.ResponseWriter, r *http.Request) {
	user, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}
	id, ok := GetPathID(r, "id")
	if !ok {
		WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), h.queryTimeout)
	defer cancel()

	if err := h.inboxRepo.MarkStatus(ctx, id, user.ID, "dismissed"); errors.Is(err, domain.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "notification not found")
		return
	} else if err != nil {
		WriteError(w, http.StatusInternalServerError, "could not dismiss notification")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *InboxHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	user, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), h.queryTimeout)
	defer cancel()

	settings, err := h.inboxRepo.EnsureSettings(ctx, user.ID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "could not load inbox settings")
		return
	}
	WriteJSON(w, http.StatusOK, map[string]any{
		"settings":       settings,
		"supportedBanks": inbox.SupportedBanks,
	})
}

type updateInboxSettingsReq struct {
	CaptureEnabled bool     `json:"captureEnabled"`
	EnabledBanks   []string `json:"enabledBanks"`
}

func (h *InboxHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	user, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}
	var req updateInboxSettingsReq
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), h.queryTimeout)
	defer cancel()

	settings, err := h.inboxRepo.UpdateSettings(ctx, user.ID, req.CaptureEnabled, req.EnabledBanks)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "could not update inbox settings")
		return
	}
	WriteJSON(w, http.StatusOK, settings)
}

func (h *InboxHandler) RotateToken(w http.ResponseWriter, r *http.Request) {
	user, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), h.queryTimeout)
	defer cancel()

	settings, err := h.inboxRepo.RotateToken(ctx, user.ID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "could not rotate inbox token")
		return
	}
	WriteJSON(w, http.StatusOK, settings)
}

// SimulateTest inserts a realistic Brazilian bank notification so the user can test the quick-classify inbox UX immediately.
func (h *InboxHandler) SimulateTest(w http.ResponseWriter, r *http.Request) {
	user, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), h.queryTimeout)
	defer cancel()

	now := time.Now().UTC()
	title := "Compra aprovada"
	body := "Compra de R$ 47,90 aprovada em iFood *Restaurante Sabor no cartão de crédito."
	parsed := inbox.ParseNotification("com.nu.production", title, body, 47.90, now)
	// Unique hash for manual tests so repeated clicks work cleanly
	parsed.DedupeHash = domain.MustUUID()

	accID := h.matchAccountBySource(ctx, user.ID, parsed.SourceApp, parsed.Method)
	dto, _, err := h.inboxRepo.InsertPending(ctx, user.ID, title, body, parsed, accID, now)
	if err != nil {
		slog.Error("inbox test failed", "error", err)
		WriteError(w, http.StatusInternalServerError, "could not simulate notification")
		return
	}
	WriteJSON(w, http.StatusCreated, dto)
}

func (h *InboxHandler) resolveIngestUserID(ctx context.Context, r *http.Request) (string, bool) {
	if inboxToken := strings.TrimSpace(r.Header.Get("X-Inbox-Token")); inboxToken != "" {
		uid, err := h.inboxRepo.FindUserIDByToken(ctx, inboxToken)
		if err == nil && uid != "" {
			return uid, true
		}
		return "", false
	}
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		rawJWT := strings.TrimSpace(authHeader[7:])
		if user, err := h.auth.VerifyToken(rawJWT); err == nil && user.ID != "" {
			return user.ID, true
		}
	}
	return "", false
}

func (h *InboxHandler) matchAccountBySource(ctx context.Context, userID, sourceApp, method string) string {
	accounts, err := h.accRepo.ListAll(ctx, userID)
	if err != nil || len(accounts) == 0 {
		return ""
	}
	lowSource := strings.ToLower(sourceApp)
	for _, acc := range accounts {
		lowName := strings.ToLower(acc.Name)
		if strings.Contains(lowName, lowSource) || strings.Contains(lowSource, lowName) {
			if method == "credito" && acc.Type == "credito" {
				return acc.ID
			}
			if method != "credito" && acc.Type != "credito" {
				return acc.ID
			}
		}
	}
	for _, acc := range accounts {
		lowName := strings.ToLower(acc.Name)
		if strings.Contains(lowName, lowSource) || strings.Contains(lowSource, lowName) {
			return acc.ID
		}
	}
	return ""
}
