package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"gestao/backend/internal/market"
)

// MarketRatesHandler serves official Brazilian benchmark rates (Selic, CDI, IPCA).
type MarketRatesHandler struct {
	provider market.RatesProvider
	timeout  time.Duration
}

func NewMarketRatesHandler(provider market.RatesProvider, timeout time.Duration) *MarketRatesHandler {
	return &MarketRatesHandler{provider: provider, timeout: timeout}
}

func (h *MarketRatesHandler) GetBrazilRates(w http.ResponseWriter, r *http.Request) {
	_, ok := MustCurrentUser(w, r)
	if !ok {
		return
	}

	forceRefresh := strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("refresh")), "1") ||
		strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("refresh")), "true")

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	rates := h.provider.GetBrazilRates(ctx, forceRefresh)
	WriteJSON(w, http.StatusOK, rates)
}
