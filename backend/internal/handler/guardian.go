package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gestao/backend/internal/domain"
	"gestao/backend/internal/guardian"
)

type GuardianHandler struct {
	svc          *guardian.Service
	queryTimeout time.Duration
}

func NewGuardianHandler(svc *guardian.Service, queryTimeout time.Duration) *GuardianHandler {
	if queryTimeout <= 0 {
		queryTimeout = 10 * time.Second
	}
	return &GuardianHandler{
		svc:          svc,
		queryTimeout: queryTimeout,
	}
}

// Overview handles GET /api/assistant/overview (and legacy GET /api/guardian/dashboard).
func (h *GuardianHandler) Overview(w http.ResponseWriter, r *http.Request) {
	user, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}

	timeout := h.queryTimeout
	if timeout < 10*time.Second {
		timeout = 10 * time.Second
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()

	dto, err := h.svc.GetOverview(ctx, user.ID, time.Now())
	if err != nil {
		slog.Error("assistant overview failed", "error", err, "user_id", user.ID)
		WriteError(w, http.StatusInternalServerError, "could not load assistant overview")
		return
	}

	WriteJSON(w, http.StatusOK, dto)
}

// Chat handles POST /api/assistant/chat.
func (h *GuardianHandler) Chat(w http.ResponseWriter, r *http.Request) {
	user, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}

	var payload domain.AssistantChatPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 28*time.Second)
	defer cancel()

	res, err := h.svc.Chat(ctx, user.ID, payload, time.Now())
	if err != nil {
		if strings.Contains(err.Error(), "required") {
			WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("assistant chat failed", "error", err, "user_id", user.ID)
		WriteError(w, http.StatusInternalServerError, "could not process assistant chat")
		return
	}

	WriteJSON(w, http.StatusOK, res)
}

// ClearChat handles DELETE /api/assistant/chat.
func (h *GuardianHandler) ClearChat(w http.ResponseWriter, r *http.Request) {
	user, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.queryTimeout)
	defer cancel()

	if err := h.svc.ClearChat(ctx, user.ID); err != nil {
		slog.Error("assistant clear chat failed", "error", err, "user_id", user.ID)
		WriteError(w, http.StatusInternalServerError, "could not clear chat history")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// UpdateSettings handles PUT /api/assistant/settings.
func (h *GuardianHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	user, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}

	var payload domain.UpdateAssistantSettingsPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.queryTimeout)
	defer cancel()

	status, err := h.svc.UpdateSettings(ctx, user.ID, payload)
	if err != nil {
		slog.Error("assistant update settings failed", "error", err, "user_id", user.ID)
		WriteError(w, http.StatusInternalServerError, "could not update AI settings")
		return
	}

	WriteJSON(w, http.StatusOK, status)
}

// TestSettings handles POST /api/assistant/settings/test.
func (h *GuardianHandler) TestSettings(w http.ResponseWriter, r *http.Request) {
	user, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}

	var payload domain.UpdateAssistantSettingsPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()

	res := h.svc.TestSettings(ctx, user.ID, payload)
	WriteJSON(w, http.StatusOK, res)
}

// ListModels handles POST /api/assistant/models.
func (h *GuardianHandler) ListModels(w http.ResponseWriter, r *http.Request) {
	user, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}

	var payload domain.ListAIModelsPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	res := h.svc.ListProviderModels(ctx, user.ID, payload)
	WriteJSON(w, http.StatusOK, res)
}

// EvaluateSpend handles POST /api/assistant/evaluate-spend (and legacy POST /api/guardian/evaluate-spend).
func (h *GuardianHandler) EvaluateSpend(w http.ResponseWriter, r *http.Request) {
	user, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}

	var payload domain.EvaluateSpendPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()

	res, err := h.svc.EvaluateSpend(ctx, user.ID, payload, time.Now())
	if err != nil {
		if strings.Contains(err.Error(), "required") || strings.Contains(err.Error(), "greater than 0") {
			WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("assistant evaluate-spend failed", "error", err, "user_id", user.ID)
		WriteError(w, http.StatusInternalServerError, "could not evaluate spend")
		return
	}

	WriteJSON(w, http.StatusOK, res)
}

// ConfirmDecision handles POST /api/assistant/confirm-decision (and legacy POST /api/guardian/confirm-decision).
func (h *GuardianHandler) ConfirmDecision(w http.ResponseWriter, r *http.Request) {
	user, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}

	var raw struct {
		LogID    any    `json:"log_id"`
		Decision string `json:"decision"`
		GoalID   string `json:"goal_id,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	logID, err := parseFlexibleInt64(raw.LogID)
	if err != nil || logID <= 0 {
		WriteError(w, http.StatusBadRequest, "invalid log_id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.queryTimeout)
	defer cancel()

	res, err := h.svc.ConfirmDecision(ctx, user.ID, domain.ConfirmDecisionPayload{
		LogID:    logID,
		Decision: raw.Decision,
		GoalID:   raw.GoalID,
	}, time.Now())
	if errors.Is(err, domain.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "spend evaluation log not found")
		return
	}
	if err != nil {
		if strings.Contains(err.Error(), "must be SAVED or SPENT") || strings.Contains(err.Error(), "required") || strings.Contains(err.Error(), "goal not found") {
			WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("assistant confirm-decision failed", "error", err, "user_id", user.ID)
		WriteError(w, http.StatusInternalServerError, "could not confirm decision")
		return
	}

	WriteJSON(w, http.StatusOK, res)
}

func parseFlexibleInt64(v any) (int64, error) {
	switch val := v.(type) {
	case float64:
		return int64(val), nil
	case int64:
		return val, nil
	case int:
		return int64(val), nil
	case string:
		return strconv.ParseInt(strings.TrimSpace(val), 10, 64)
	default:
		return 0, errors.New("unsupported id type")
	}
}
