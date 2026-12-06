package market

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBCBRatesProviderFetchesAndCachesOfficialSeries(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, "bcdata.sgs.432"):
			_, _ = w.Write([]byte(`[{"data":"05/12/2026","valor":"14.25"}]`))
		case strings.Contains(r.URL.Path, "bcdata.sgs.12"):
			_, _ = w.Write([]byte(`[{"data":"05/12/2026","valor":"0.052531"}]`))
		case strings.Contains(r.URL.Path, "bcdata.sgs.433"):
			_, _ = w.Write([]byte(`[{"data":"01/11/2026","valor":"0.40"},{"data":"01/12/2026","valor":"0.35"}]`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	provider := NewBCBRatesProvider(srv.Client())
	provider.baseURL = srv.URL

	rates := provider.GetBrazilRates(context.Background(), false)
	if rates.Source != "bcb" {
		t.Fatalf("expected source bcb, got %q", rates.Source)
	}
	if rates.SelicAnnual != 14.25 {
		t.Fatalf("expected SelicAnnual 14.25, got %.2f", rates.SelicAnnual)
	}
	if rates.CDIAnnual < 14.0 || rates.CDIAnnual > 14.3 {
		t.Fatalf("unexpected annualized CDI %.2f", rates.CDIAnnual)
	}
	if rates.Caixinha100CdiMonthly <= 0 || rates.Caixinha100CdiNetMonthly >= rates.Caixinha100CdiMonthly {
		t.Fatalf("unexpected caixinha yields: gross=%.2f net=%.2f", rates.Caixinha100CdiMonthly, rates.Caixinha100CdiNetMonthly)
	}
	if hits != 3 {
		t.Fatalf("expected 3 HTTP hits on initial fetch, got %d", hits)
	}

	// Second call should hit memory cache
	cached := provider.GetBrazilRates(context.Background(), false)
	if cached.SelicAnnual != 14.25 || hits != 3 {
		t.Fatalf("expected cached result with 3 total hits, got hits=%d", hits)
	}
}

func TestBCBRatesProviderFallbackOnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	provider := NewBCBRatesProvider(srv.Client())
	provider.baseURL = srv.URL

	rates := provider.GetBrazilRates(context.Background(), false)
	if rates.Source != "fallback" {
		t.Fatalf("expected fallback source on error, got %q", rates.Source)
	}
	if rates.SelicAnnual <= 0 || rates.CDIAnnual <= 0 {
		t.Fatalf("expected positive fallback rates, got %+v", rates)
	}
}
