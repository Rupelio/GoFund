package market

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// BrazilRates holds official Brazilian benchmark rates (Selic, CDI, IPCA)
// fetched from Banco Central do Brasil (SGS) with derived monthly/net helpers.
type BrazilRates struct {
	SelicAnnual              float64   `json:"selicAnnual"`
	SelicMonthly             float64   `json:"selicMonthly"`
	CDIAnnual                float64   `json:"cdiAnnual"`
	CDIMonthly               float64   `json:"cdiMonthly"`
	IPCA12mAnnual            float64   `json:"ipca12mAnnual"`
	IPCAMonthly              float64   `json:"ipcaMonthly"`
	RealRateAnnual           float64   `json:"realRateAnnual"`
	Caixinha100CdiMonthly    float64   `json:"caixinha100CdiMonthly"`
	Caixinha100CdiNetMonthly float64   `json:"caixinha100CdiNetMonthly"`
	Caixinha115CdiMonthly    float64   `json:"caixinha115CdiMonthly"`
	ReferenceDate            string    `json:"referenceDate"`
	Source                   string    `json:"source"`
	UpdatedAt                time.Time `json:"updatedAt"`
}

type RatesProvider interface {
	GetBrazilRates(ctx context.Context, forceRefresh bool) BrazilRates
}

type bcbEntry struct {
	Data  string `json:"data"`
	Valor string `json:"valor"`
}

// BCBRatesProvider fetches Selic (432), CDI daily (12), and IPCA monthly (433)
// from the official Banco Central do Brasil SGS API with thread-safe caching.
type BCBRatesProvider struct {
	client   *http.Client
	baseURL  string
	cacheTTL time.Duration

	mu        sync.RWMutex
	cached    *BrazilRates
	expiresAt time.Time
}

func NewBCBRatesProvider(client *http.Client) *BCBRatesProvider {
	if client == nil {
		client = &http.Client{Timeout: 6 * time.Second}
	}
	return &BCBRatesProvider{
		client:   client,
		baseURL:  "https://api.bcb.gov.br/dados/serie",
		cacheTTL: 6 * time.Hour,
	}
}

func (p *BCBRatesProvider) GetBrazilRates(ctx context.Context, forceRefresh bool) BrazilRates {
	now := time.Now().UTC()
	if !forceRefresh {
		p.mu.RLock()
		if p.cached != nil && now.Before(p.expiresAt) {
			copyVal := *p.cached
			p.mu.RUnlock()
			return copyVal
		}
		p.mu.RUnlock()
	}

	fetched, ok := p.fetchFromBCB(ctx, now)
	if ok {
		p.mu.Lock()
		p.cached = &fetched
		p.expiresAt = now.Add(p.cacheTTL)
		p.mu.Unlock()
		return fetched
	}

	// If we have a stale cached BCB result, prefer returning it over static fallback.
	p.mu.RLock()
	if p.cached != nil {
		copyVal := *p.cached
		p.mu.RUnlock()
		return copyVal
	}
	p.mu.RUnlock()

	return buildBrazilRates(14.25, 14.15, 4.80, now.Format("02/01/2006"), "fallback", now)
}

func (p *BCBRatesProvider) fetchFromBCB(ctx context.Context, now time.Time) (BrazilRates, bool) {
	selicEntries, selicErr := p.fetchSeries(ctx, 432, 1)
	cdiEntries, cdiErr := p.fetchSeries(ctx, 12, 1)
	ipcaEntries, ipcaErr := p.fetchSeries(ctx, 433, 12)

	if selicErr != nil && cdiErr != nil {
		return BrazilRates{}, false
	}

	var selicAnnual float64
	refDate := now.Format("02/01/2006")
	if selicErr == nil && len(selicEntries) > 0 {
		if v, err := parseBCBFloat(selicEntries[len(selicEntries)-1].Valor); err == nil && v > 0 {
			selicAnnual = v
			if strings.TrimSpace(selicEntries[len(selicEntries)-1].Data) != "" {
				refDate = strings.TrimSpace(selicEntries[len(selicEntries)-1].Data)
			}
		}
	}

	var cdiAnnual float64
	if cdiErr == nil && len(cdiEntries) > 0 {
		if dailyPct, err := parseBCBFloat(cdiEntries[len(cdiEntries)-1].Valor); err == nil && dailyPct > 0 {
			// Annualize daily CDI over 252 business days
			cdiAnnual = (math.Pow(1.0+dailyPct/100.0, 252.0) - 1.0) * 100.0
			if selicAnnual == 0 {
				selicAnnual = cdiAnnual + 0.10
			}
			if strings.TrimSpace(cdiEntries[len(cdiEntries)-1].Data) != "" {
				refDate = strings.TrimSpace(cdiEntries[len(cdiEntries)-1].Data)
			}
		}
	}

	if selicAnnual == 0 {
		return BrazilRates{}, false
	}
	if cdiAnnual == 0 {
		cdiAnnual = math.Max(0, selicAnnual-0.10)
	}

	ipca12m := 4.80
	if ipcaErr == nil && len(ipcaEntries) > 0 {
		acc := 1.0
		valid := 0
		for _, item := range ipcaEntries {
			if mPct, err := parseBCBFloat(item.Valor); err == nil {
				acc *= (1.0 + mPct/100.0)
				valid++
			}
		}
		if valid > 0 {
			ipca12m = (acc - 1.0) * 100.0
		}
	}

	return buildBrazilRates(selicAnnual, cdiAnnual, ipca12m, refDate, "bcb", now), true
}

func (p *BCBRatesProvider) fetchSeries(ctx context.Context, code int, lastN int) ([]bcbEntry, error) {
	endpoint := fmt.Sprintf("%s/bcdata.sgs.%d/dados/ultimos/%d?formato=json", strings.TrimRight(p.baseURL, "/"), code, lastN)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gofund-backend/1.0")
	req.Header.Set("Accept", "application/json")

	res, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, fmt.Errorf("bcb sgs %d returned status %d", code, res.StatusCode)
	}

	var items []bcbEntry
	if err := json.NewDecoder(res.Body).Decode(&items); err != nil {
		return nil, err
	}
	return items, nil
}

func parseBCBFloat(raw string) (float64, error) {
	clean := strings.ReplaceAll(strings.TrimSpace(raw), ",", ".")
	return strconv.ParseFloat(clean, 64)
}

func annualToMonthlyPct(annualPct float64) float64 {
	if annualPct <= -100 {
		return 0
	}
	return (math.Pow(1.0+annualPct/100.0, 1.0/12.0) - 1.0) * 100.0
}

func roundRate(v float64) float64 {
	return math.Round(v*100) / 100
}

func buildBrazilRates(selicAnnual, cdiAnnual, ipca12mAnnual float64, refDate, source string, now time.Time) BrazilRates {
	selicMonthly := annualToMonthlyPct(selicAnnual)
	cdiMonthly := annualToMonthlyPct(cdiAnnual)
	ipcaMonthly := annualToMonthlyPct(ipca12mAnnual)
	realAnnual := ((1.0+cdiAnnual/100.0)/(1.0+ipca12mAnnual/100.0) - 1.0) * 100.0
	caixinha100 := cdiMonthly
	// Approximate net monthly yield assuming 17.5% regressive IR bracket (12-24m)
	caixinha100Net := cdiMonthly * (1.0 - 0.175)
	caixinha115 := annualToMonthlyPct(cdiAnnual * 1.15)

	return BrazilRates{
		SelicAnnual:              roundRate(selicAnnual),
		SelicMonthly:             roundRate(selicMonthly),
		CDIAnnual:                roundRate(cdiAnnual),
		CDIMonthly:               roundRate(cdiMonthly),
		IPCA12mAnnual:            roundRate(ipca12mAnnual),
		IPCAMonthly:              roundRate(ipcaMonthly),
		RealRateAnnual:           roundRate(realAnnual),
		Caixinha100CdiMonthly:    roundRate(caixinha100),
		Caixinha100CdiNetMonthly: roundRate(caixinha100Net),
		Caixinha115CdiMonthly:    roundRate(caixinha115),
		ReferenceDate:            refDate,
		Source:                   source,
		UpdatedAt:                now,
	}
}
