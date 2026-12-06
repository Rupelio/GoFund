package guardian

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"os"
	"strings"
	"time"

	"gestao/backend/internal/config"
	"gestao/backend/internal/domain"
	"gestao/backend/internal/postgres"
)

const (
	ProviderGemini     = "gemini"
	ProviderGroq       = "groq"
	ProviderOpenAI     = "openai"
	ProviderOpenRouter = "openrouter"
)

type ServerAIConfig struct {
	Provider         string
	Model            string
	GeminiAPIKey     string
	OpenAIAPIKey     string
	GroqAPIKey       string
	OpenRouterAPIKey string
}

type resolvedAICredentials struct {
	Provider   string
	Model      string
	APIKey     string
	Source     string // "user", "server", "local"
	HasUserKey bool
	KeyPreview string
}

type Service struct {
	repo       *postgres.GuardianRepo
	serverAI   ServerAIConfig
	httpClient *http.Client
}

func NewService(
	repo *postgres.GuardianRepo,
	cfg config.Config,
	httpClient *http.Client,
) *Service {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 25 * time.Second}
	}
	return &Service{
		repo: repo,
		serverAI: ServerAIConfig{
			Provider:         strings.ToLower(strings.TrimSpace(cfg.AIProvider)),
			Model:            strings.TrimSpace(cfg.AIModel),
			GeminiAPIKey:     strings.TrimSpace(cfg.GeminiAPIKey),
			OpenAIAPIKey:     strings.TrimSpace(cfg.OpenAIAPIKey),
			GroqAPIKey:       strings.TrimSpace(cfg.GroqAPIKey),
			OpenRouterAPIKey: strings.TrimSpace(cfg.OpenRouterAPIKey),
		},
		httpClient: httpClient,
	}
}

func DefaultModelForProvider(provider string) string {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case ProviderGroq:
		return "openai/gpt-oss-20b"
	case ProviderOpenAI:
		return "gpt-4o-mini"
	case ProviderOpenRouter:
		return "openrouter/free"
	default:
		return "gemini-2.5-flash"
	}
}

func NormalizeProvider(provider string) string {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case ProviderGemini:
		return ProviderGemini
	case ProviderGroq:
		return ProviderGroq
	case ProviderOpenAI:
		return ProviderOpenAI
	case ProviderOpenRouter:
		return ProviderOpenRouter
	default:
		return ProviderGemini
	}
}

func maskKey(key string) string {
	k := strings.TrimSpace(key)
	if len(k) == 0 {
		return ""
	}
	if len(k) <= 8 {
		return "••••" + k[len(k)-2:]
	}
	return k[:4] + "••••" + k[len(k)-4:]
}

func (s *Service) resolveCredentials(ctx context.Context, userID string) resolvedAICredentials {
	var userCfg domain.AssistantUserSettings
	if s.repo != nil && userID != "" {
		if loaded, err := s.repo.GetAssistantSettings(ctx, userID); err == nil {
			userCfg = loaded
		}
	}

	if strings.TrimSpace(userCfg.APIKey) != "" {
		prov := NormalizeProvider(userCfg.Provider)
		model := strings.TrimSpace(userCfg.Model)
		if model == "" {
			model = DefaultModelForProvider(prov)
		}
		return resolvedAICredentials{
			Provider:   prov,
			Model:      model,
			APIKey:     strings.TrimSpace(userCfg.APIKey),
			Source:     "user",
			HasUserKey: true,
			KeyPreview: maskKey(userCfg.APIKey),
		}
	}

	// Fallback to server-level env vars
	geminiKey := firstNonEmpty(s.serverAI.GeminiAPIKey, os.Getenv("GEMINI_API_KEY"))
	groqKey := firstNonEmpty(s.serverAI.GroqAPIKey, os.Getenv("GROQ_API_KEY"))
	openaiKey := firstNonEmpty(s.serverAI.OpenAIAPIKey, os.Getenv("OPENAI_API_KEY"))
	openrouterKey := firstNonEmpty(s.serverAI.OpenRouterAPIKey, os.Getenv("OPENROUTER_API_KEY"))

	pickServer := func(prov, key string) resolvedAICredentials {
		model := s.serverAI.Model
		if model == "" {
			model = DefaultModelForProvider(prov)
		}
		return resolvedAICredentials{
			Provider: prov,
			Model:    model,
			APIKey:   key,
			Source:   "server",
		}
	}

	switch s.serverAI.Provider {
	case ProviderGroq:
		if groqKey != "" {
			return pickServer(ProviderGroq, groqKey)
		}
	case ProviderOpenAI:
		if openaiKey != "" {
			return pickServer(ProviderOpenAI, openaiKey)
		}
	case ProviderOpenRouter:
		if openrouterKey != "" {
			return pickServer(ProviderOpenRouter, openrouterKey)
		}
	case ProviderGemini:
		if geminiKey != "" {
			return pickServer(ProviderGemini, geminiKey)
		}
	}

	if geminiKey != "" {
		return pickServer(ProviderGemini, geminiKey)
	}
	if groqKey != "" {
		return pickServer(ProviderGroq, groqKey)
	}
	if openaiKey != "" {
		return pickServer(ProviderOpenAI, openaiKey)
	}
	if openrouterKey != "" {
		return pickServer(ProviderOpenRouter, openrouterKey)
	}

	prov := NormalizeProvider(userCfg.Provider)
	model := strings.TrimSpace(userCfg.Model)
	if model == "" {
		model = DefaultModelForProvider(prov)
	}
	return resolvedAICredentials{
		Provider: prov,
		Model:    model,
		Source:   "local",
	}
}

func (s *Service) buildAIStatusDTO(ctx context.Context, userID string, c resolvedAICredentials) domain.AssistantAIStatusDTO {
	dto := domain.AssistantAIStatusDTO{
		Configured: c.APIKey != "",
		Provider:   c.Provider,
		Model:      c.Model,
		Source:     c.Source,
		HasUserKey: c.HasUserKey,
		KeyPreview: c.KeyPreview,
	}

	if s.repo != nil && userID != "" {
		if saved, err := s.repo.ListProviderKeys(ctx, userID); err == nil {
			byProv := make(map[string]domain.AssistantUserSettings, len(saved))
			for _, item := range saved {
				byProv[item.Provider] = item
			}
			order := []string{ProviderGroq, ProviderOpenRouter, ProviderGemini, ProviderOpenAI}
			list := make([]domain.AssistantProviderKeySummaryDTO, 0, len(order))
			for _, p := range order {
				item := byProv[p]
				hasKey := strings.TrimSpace(item.APIKey) != ""
				model := strings.TrimSpace(item.Model)
				if model == "" {
					model = DefaultModelForProvider(p)
				}
				list = append(list, domain.AssistantProviderKeySummaryDTO{
					Provider:   p,
					Model:      model,
					HasKey:     hasKey,
					KeyPreview: maskKey(item.APIKey),
					IsActive:   c.Provider == p && c.APIKey != "",
				})
			}
			dto.SavedProviders = list
		}
	}

	return dto
}

// ── Overview ─────────────────────────────────────────────────

func (s *Service) GetOverview(ctx context.Context, userID string, now time.Time) (domain.AssistantOverviewDTO, error) {
	snap, err := s.repo.GetUserFinancialSnapshot(ctx, userID, now)
	if err != nil {
		return domain.AssistantOverviewDTO{}, err
	}

	messages, err := s.repo.ListChatMessages(ctx, userID, 40)
	if err != nil {
		slog.Warn("list assistant messages failed", "error", err)
		messages = []domain.AssistantChatMessageDTO{}
	}

	decisions, err := s.repo.ListRecentDecisions(ctx, userID, 10)
	if err != nil {
		slog.Warn("list recent decisions failed", "error", err)
		decisions = []domain.GuardianImpulseLogDTO{}
	}

	creds := s.resolveCredentials(ctx, userID)

	return domain.AssistantOverviewDTO{
		AIStatus:         s.buildAIStatusDTO(ctx, userID, creds),
		FinancialSummary: snap.Summary,
		Budgets:          snap.Budgets,
		Goals:            snap.Goals,
		Messages:         messages,
		RecentDecisions:  decisions,
	}, nil
}

// ── Conversational Chat ──────────────────────────────────────

func (s *Service) Chat(ctx context.Context, userID string, payload domain.AssistantChatPayload, now time.Time) (domain.AssistantChatResponse, error) {
	msgText := strings.TrimSpace(payload.Message)
	if msgText == "" {
		return domain.AssistantChatResponse{}, errors.New("message is required")
	}
	if len(msgText) > 2000 {
		msgText = msgText[:2000]
	}

	snap, err := s.repo.GetUserFinancialSnapshot(ctx, userID, now)
	if err != nil {
		return domain.AssistantChatResponse{}, err
	}

	history, err := s.repo.ListChatMessages(ctx, userID, 12)
	if err != nil {
		history = nil
	}

	userMsg, err := s.repo.CreateChatMessage(ctx, userID, "user", msgText)
	if err != nil {
		return domain.AssistantChatResponse{}, err
	}

	creds := s.resolveCredentials(ctx, userID)
	systemPrompt := buildAssistantChatSystemPrompt(snap)

	var reply string
	if creds.APIKey != "" {
		aiReply, aiErr := s.callLLMChat(ctx, creds, systemPrompt, history, msgText)
		if aiErr == nil && strings.TrimSpace(aiReply) != "" {
			reply = strings.TrimSpace(aiReply)
		} else {
			slog.Warn("assistant LLM chat failed, falling back to local analytical response", "provider", creds.Provider, "error", aiErr)
			reply = buildLocalAnalyticalReply(msgText, snap) + "\n\n_(Obs: não foi possível consultar o provedor de IA configurado agora; respondi com base direta nos seus dados.)_"
		}
	} else {
		reply = buildLocalAnalyticalReply(msgText, snap)
	}

	assistantMsg, err := s.repo.CreateChatMessage(ctx, userID, "assistant", reply)
	if err != nil {
		return domain.AssistantChatResponse{}, err
	}

	return domain.AssistantChatResponse{
		UserMessage:      userMsg,
		AssistantMessage: assistantMsg,
		AIStatus:         s.buildAIStatusDTO(ctx, userID, creds),
	}, nil
}

func (s *Service) ClearChat(ctx context.Context, userID string) error {
	return s.repo.ClearChatMessages(ctx, userID)
}

// ── AI Settings & Connection Test ────────────────────────────

func (s *Service) UpdateSettings(ctx context.Context, userID string, payload domain.UpdateAssistantSettingsPayload) (domain.AssistantAIStatusDTO, error) {
	prov := NormalizeProvider(payload.Provider)
	model := strings.TrimSpace(payload.Model)
	if model == "" {
		model = DefaultModelForProvider(prov)
	}

	if _, err := s.repo.UpsertAssistantSettings(ctx, userID, prov, model, payload.APIKey, payload.ClearAPIKey); err != nil {
		return domain.AssistantAIStatusDTO{}, err
	}

	creds := s.resolveCredentials(ctx, userID)
	return s.buildAIStatusDTO(ctx, userID, creds), nil
}

func (s *Service) TestSettings(ctx context.Context, userID string, payload domain.UpdateAssistantSettingsPayload) domain.TestAISettingsResponse {
	prov := NormalizeProvider(payload.Provider)
	model := strings.TrimSpace(payload.Model)
	if model == "" {
		model = DefaultModelForProvider(prov)
	}

	apiKey := strings.TrimSpace(payload.APIKey)
	if apiKey == "" && s.repo != nil && userID != "" {
		if saved, err := s.repo.GetProviderKey(ctx, userID, prov); err == nil && strings.TrimSpace(saved.APIKey) != "" {
			apiKey = strings.TrimSpace(saved.APIKey)
			if payload.Model == "" && strings.TrimSpace(saved.Model) != "" {
				model = strings.TrimSpace(saved.Model)
			}
		}
	}
	if apiKey == "" {
		resolved := s.resolveCredentials(ctx, userID)
		if resolved.APIKey != "" && resolved.Provider == prov {
			apiKey = resolved.APIKey
			if payload.Model == "" {
				model = resolved.Model
			}
		}
	}

	if apiKey == "" {
		return domain.TestAISettingsResponse{
			OK:       false,
			Provider: prov,
			Model:    model,
			Error:    "Informe uma chave de API para testar a conexão.",
		}
	}

	creds := resolvedAICredentials{
		Provider: prov,
		Model:    model,
		APIKey:   apiKey,
	}

	reply, err := s.callLLMChat(
		ctx,
		creds,
		"Você é um assistente financeiro. Responda em português de forma bem curta (1 frase) confirmando que a conexão funcionou.",
		nil,
		"Olá, teste de conexão.",
	)
	if err != nil {
		return domain.TestAISettingsResponse{
			OK:       false,
			Provider: prov,
			Model:    model,
			Error:    err.Error(),
		}
	}

	return domain.TestAISettingsResponse{
		OK:       true,
		Provider: prov,
		Model:    model,
		Reply:    strings.TrimSpace(reply),
	}
}

// ListProviderModels queries the live model list accessible by the user's API key.
func (s *Service) ListProviderModels(ctx context.Context, userID string, payload domain.ListAIModelsPayload) domain.ListAIModelsResponse {
	prov := NormalizeProvider(payload.Provider)
	apiKey := strings.TrimSpace(payload.APIKey)
	if apiKey == "" && s.repo != nil && userID != "" {
		if saved, err := s.repo.GetProviderKey(ctx, userID, prov); err == nil && strings.TrimSpace(saved.APIKey) != "" {
			apiKey = strings.TrimSpace(saved.APIKey)
		}
	}
	if apiKey == "" {
		resolved := s.resolveCredentials(ctx, userID)
		if resolved.APIKey != "" && resolved.Provider == prov {
			apiKey = resolved.APIKey
		}
	}

	if prov == ProviderOpenRouter {
		models, err := s.fetchOpenRouterModels(ctx, apiKey)
		if err != nil {
			return domain.ListAIModelsResponse{
				Provider: prov,
				Models: []domain.AIModelOptionDTO{
					{ID: "openrouter/free", Label: "openrouter/free (Roteador Automático Gratuito)"},
				},
				Error: err.Error(),
			}
		}
		return domain.ListAIModelsResponse{Provider: prov, Models: models}
	}

	if apiKey == "" {
		return domain.ListAIModelsResponse{
			Provider: prov,
			Models:   defaultModelsFallback(prov),
		}
	}

	var models []domain.AIModelOptionDTO
	var err error
	if prov == ProviderGemini {
		models, err = s.fetchGeminiModels(ctx, apiKey)
	} else {
		models, err = s.fetchOpenAICompatibleModels(ctx, prov, apiKey)
	}
	if err != nil || len(models) == 0 {
		errMsg := ""
		if err != nil {
			errMsg = err.Error()
		}
		return domain.ListAIModelsResponse{
			Provider: prov,
			Models:   defaultModelsFallback(prov),
			Error:    errMsg,
		}
	}
	return domain.ListAIModelsResponse{Provider: prov, Models: models}
}

func defaultModelsFallback(provider string) []domain.AIModelOptionDTO {
	switch provider {
	case ProviderGroq:
		return []domain.AIModelOptionDTO{
			{ID: "openai/gpt-oss-20b", Label: "openai/gpt-oss-20b"},
			{ID: "openai/gpt-oss-120b", Label: "openai/gpt-oss-120b"},
			{ID: "llama-3.1-8b-instant", Label: "llama-3.1-8b-instant"},
			{ID: "qwen/qwen3-32b", Label: "qwen/qwen3-32b"},
		}
	case ProviderOpenRouter:
		return []domain.AIModelOptionDTO{
			{ID: "openrouter/free", Label: "openrouter/free (Automático Gratuito)"},
		}
	case ProviderOpenAI:
		return []domain.AIModelOptionDTO{
			{ID: "gpt-4o-mini", Label: "gpt-4o-mini"},
			{ID: "gpt-4.1-mini", Label: "gpt-4.1-mini"},
		}
	default:
		return []domain.AIModelOptionDTO{
			{ID: "gemini-2.5-flash", Label: "gemini-2.5-flash"},
			{ID: "gemini-2.5-flash-lite", Label: "gemini-2.5-flash-lite"},
		}
	}
}

func (s *Service) fetchOpenAICompatibleModels(ctx context.Context, provider, apiKey string) ([]domain.AIModelOptionDTO, error) {
	endpoint := "https://api.openai.com/v1/models"
	if provider == ProviderGroq {
		endpoint = "https://api.groq.com/openai/v1/models"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%s retornou HTTP %d: %s", provider, resp.StatusCode, extractProviderError(body))
	}

	var parsed struct {
		Data []struct {
			ID     string `json:"id"`
			Active *bool  `json:"active,omitempty"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}

	models := make([]domain.AIModelOptionDTO, 0, len(parsed.Data))
	for _, m := range parsed.Data {
		id := strings.TrimSpace(m.ID)
		if id == "" {
			continue
		}
		if m.Active != nil && !*m.Active {
			continue
		}
		lower := strings.ToLower(id)
		// Skip non-chat models (audio, tts, embeddings, moderation, guard)
		if containsAny(lower, "whisper", "tts", "audio", "embedding", "moderation", "dall-e", "image", "sora", "guard", "safeguard", "playai", "orpheus", "transcribe", "realtime") {
			continue
		}
		if provider == ProviderOpenAI && !strings.HasPrefix(lower, "gpt-") && !strings.HasPrefix(lower, "o1") && !strings.HasPrefix(lower, "o3") && !strings.HasPrefix(lower, "o4") {
			continue
		}
		models = append(models, domain.AIModelOptionDTO{ID: id, Label: id})
	}
	return models, nil
}

func (s *Service) fetchOpenRouterModels(ctx context.Context, apiKey string) ([]domain.AIModelOptionDTO, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://openrouter.ai/api/v1/models", nil)
	if err != nil {
		return nil, err
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("openrouter retornou HTTP %d: %s", resp.StatusCode, extractProviderError(body))
	}

	var parsed struct {
		Data []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}

	models := []domain.AIModelOptionDTO{
		{ID: "openrouter/free", Label: "openrouter/free (Automático Gratuito — Recomendado)"},
	}
	for _, m := range parsed.Data {
		if strings.HasSuffix(m.ID, ":free") {
			label := m.ID
			if m.Name != "" {
				label = m.Name + " (" + m.ID + ")"
			}
			models = append(models, domain.AIModelOptionDTO{ID: m.ID, Label: label})
			if len(models) >= 25 {
				break
			}
		}
	}
	return models, nil
}

func (s *Service) fetchGeminiModels(ctx context.Context, apiKey string) ([]domain.AIModelOptionDTO, error) {
	endpoint := "https://generativelanguage.googleapis.com/v1beta/models?key=" + apiKey
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("gemini retornou HTTP %d: %s", resp.StatusCode, extractProviderError(body))
	}

	var parsed struct {
		Models []struct {
			Name                       string   `json:"name"`
			DisplayName                string   `json:"displayName"`
			SupportedGenerationMethods []string `json:"supportedGenerationMethods"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}

	models := make([]domain.AIModelOptionDTO, 0, len(parsed.Models))
	for _, m := range parsed.Models {
		supportsChat := false
		for _, method := range m.SupportedGenerationMethods {
			if method == "generateContent" {
				supportsChat = true
				break
			}
		}
		if !supportsChat {
			continue
		}
		id := strings.TrimPrefix(strings.TrimSpace(m.Name), "models/")
		lower := strings.ToLower(id)
		if !strings.Contains(lower, "gemini") || containsAny(lower, "embedding", "tts", "image", "audio", "aqa") {
			continue
		}
		label := id
		if m.DisplayName != "" {
			label = m.DisplayName + " (" + id + ")"
		}
		models = append(models, domain.AIModelOptionDTO{ID: id, Label: label})
	}
	return models, nil
}

// ── Spend Evaluation & Decision ──────────────────────────────

type llmVerdictPayload struct {
	Verdict  string `json:"verdict"`
	Headline string `json:"headline"`
	Argument string `json:"argument"`
}

func (s *Service) EvaluateSpend(
	ctx context.Context,
	userID string,
	payload domain.EvaluateSpendPayload,
	now time.Time,
) (domain.EvaluateSpendResponse, error) {
	desc := strings.TrimSpace(payload.Description)
	if desc == "" {
		return domain.EvaluateSpendResponse{}, errors.New("description is required")
	}
	if payload.Amount <= 0 || math.IsNaN(payload.Amount) || math.IsInf(payload.Amount, 0) {
		return domain.EvaluateSpendResponse{}, errors.New("amount must be greater than 0")
	}

	category := strings.TrimSpace(payload.Category)
	if category == "" {
		category = "Geral"
	}

	snap, err := s.repo.GetUserFinancialSnapshot(ctx, userID, now)
	if err != nil {
		return domain.EvaluateSpendResponse{}, err
	}

	var matchedBudget *domain.AssistantBudgetStatusDTO
	for i := range snap.Budgets {
		if strings.EqualFold(strings.TrimSpace(snap.Budgets[i].Category), category) {
			bCopy := snap.Budgets[i]
			matchedBudget = &bCopy
			break
		}
	}

	creds := s.resolveCredentials(ctx, userID)
	var verdict llmVerdictPayload

	if creds.APIKey != "" {
		aiVerdict, aiErr := s.callLLMEvaluateSpend(ctx, creds, snap, desc, payload.Amount, category, matchedBudget)
		if aiErr == nil && (aiVerdict.Headline != "" || aiVerdict.Argument != "") {
			verdict = aiVerdict
		} else {
			slog.Warn("LLM spend evaluation failed, using local analytical verdict", "provider", creds.Provider, "error", aiErr)
			verdict = evaluateSpendLocally(desc, payload.Amount, category, matchedBudget, snap)
		}
	} else {
		verdict = evaluateSpendLocally(desc, payload.Amount, category, matchedBudget, snap)
	}

	verdict.Verdict = normalizeVerdict(verdict.Verdict)

	storedMsg, _ := json.Marshal(verdict)
	logDTO, err := s.repo.CreateImpulseLog(
		ctx,
		userID,
		desc,
		payload.Amount,
		category,
		verdict.Verdict,
		string(storedMsg),
	)
	if err != nil {
		return domain.EvaluateSpendResponse{}, err
	}

	return domain.EvaluateSpendResponse{
		LogID:         logDTO.ID,
		AIStatus:      s.buildAIStatusDTO(ctx, userID, creds),
		Verdict:       verdict.Verdict,
		Headline:      verdict.Headline,
		Argument:      verdict.Argument,
		Category:      category,
		Amount:        payload.Amount,
		Description:   desc,
		MatchedBudget: matchedBudget,
		Goals:         snap.Goals,
	}, nil
}

func (s *Service) ConfirmDecision(
	ctx context.Context,
	userID string,
	payload domain.ConfirmDecisionPayload,
	now time.Time,
) (domain.ConfirmDecisionResponse, error) {
	decision := strings.ToUpper(strings.TrimSpace(payload.Decision))
	if decision != "SAVED" && decision != "SPENT" {
		return domain.ConfirmDecisionResponse{}, errors.New("decision must be SAVED or SPENT")
	}
	if payload.LogID <= 0 {
		return domain.ConfirmDecisionResponse{}, errors.New("log_id is required")
	}

	logDTO, updatedGoal, err := s.repo.ConfirmDecision(ctx, userID, payload.LogID, decision, payload.GoalID)
	if err != nil {
		return domain.ConfirmDecisionResponse{}, err
	}

	snap, err := s.repo.GetUserFinancialSnapshot(ctx, userID, now)
	if err != nil {
		return domain.ConfirmDecisionResponse{}, err
	}

	return domain.ConfirmDecisionResponse{
		Log:              logDTO,
		UpdatedGoal:      updatedGoal,
		Goals:            snap.Goals,
		Budgets:          snap.Budgets,
		FinancialSummary: snap.Summary,
	}, nil
}

// ── Prompts & Local Analytical Engine (100% Real Data) ───────

func buildAssistantChatSystemPrompt(snap postgres.UserFinancialSnapshot) string {
	ctxJSON, _ := json.Marshal(snap)
	return fmt.Sprintf(`Você é o Assistente Financeiro pessoal do aplicativo GoFund.
Seu objetivo é ajudar o usuário a tomar boas decisões financeiras conversando de forma clara, direta, educada e prática em português do Brasil.

Regras importantes:
1. Use APENAS os dados reais do usuário presentes no JSON abaixo. Nunca invente valores, metas, contas, ativos ou nomes que não estejam nos dados.
2. Quando o usuário perguntar se pode comprar/gastar algo, analise o orçamento real da categoria (se existir), o saldo do mês, o saldo das contas e o impacto nas metas reais cadastradas.
3. Se o usuário ainda não tiver orçamentos ou metas cadastrados para algo que perguntou, avise de forma útil e sugira cadastrar nas abas Orçamento ou Metas.
4. Formate valores em Real brasileiro (R$ 1.234,56). Seja objetivo (normalmente 1 a 3 parágrafos curtos ou tópicos limpos).

Dados financeiros reais do usuário (JSON):
%s`, string(ctxJSON))
}

func buildSpendEvaluationSystemPrompt(
	snap postgres.UserFinancialSnapshot,
	matchedBudget *domain.AssistantBudgetStatusDTO,
) string {
	payload := map[string]any{
		"resumo_financeiro": snap.Summary,
		"orcamento_categoria": matchedBudget,
		"todos_orcamentos":  snap.Budgets,
		"metas_usuario":     snap.Goals,
		"data_atual":        snap.ReferenceDate,
	}
	ctxJSON, _ := json.Marshal(payload)
	return fmt.Sprintf(`Você é o Assistente Financeiro do GoFund avaliando uma intenção de compra do usuário ANTES de ele gastar.
Use EXCLUSIVAMENTE os dados reais do JSON abaixo — nunca invente metas, cotas ou valores externos.
Se o usuário tiver metas reais cadastradas em "metas_usuario", você pode comparar o valor da compra com o progresso da meta mais próxima ou relevante.
Se houver orçamento em "orcamento_categoria", leve em conta quanto já foi gasto e quanto restará (ou quanto excederá).

Dados reais do usuário:
%s

Responda ESTRITAMENTE em JSON válido com as chaves:
- "verdict": "APPROVED" (cabe com folga), "WARNING" (atenção/perto do limite ou compromete saldo) ou "DENIED" (estoura orçamento ou saldo negativo crítico)
- "headline": frase curta e objetiva resumindo o veredito
- "argument": 2 a 3 frases diretas em português do Brasil usando os números reais do usuário.`, string(ctxJSON))
}

func evaluateSpendLocally(
	description string,
	amount float64,
	category string,
	budget *domain.AssistantBudgetStatusDTO,
	snap postgres.UserFinancialSnapshot,
) llmVerdictPayload {
	var goalHint string
	if len(snap.Goals) > 0 {
		// Pick the first incomplete goal (or first goal)
		targetGoal := snap.Goals[0]
		for _, g := range snap.Goals {
			if g.Current < g.Target {
				targetGoal = g
				break
			}
		}
		if targetGoal.Target > 0 {
			pct := (amount / targetGoal.Target) * 100
			goalHint = fmt.Sprintf(
				" Se você desistir dessa compra, esse valor representa %.1f%% da sua meta \"%s\" (atual: %s / %s).",
				pct, targetGoal.Name, formatBRL(targetGoal.Current), formatBRL(targetGoal.Target),
			)
		}
	}

	if budget != nil {
		remainingAfter := budget.RemainingAmount - amount
		periodLabel := "do mês"
		if budget.Period == "weekly" {
			periodLabel = "da semana"
		}

		if remainingAfter < 0 {
			over := math.Abs(remainingAfter)
			return llmVerdictPayload{
				Verdict:  "DENIED",
				Headline: fmt.Sprintf("Estoura o orçamento de %s em %s", budget.Category, formatBRL(over)),
				Argument: fmt.Sprintf(
					"Você já gastou %s de %s %s em %s (restam %s). Gastar %s em \"%s\" ultrapassaria seu limite em %s.%s",
					formatBRL(budget.SpentAmount), formatBRL(budget.LimitAmount), periodLabel, budget.Category,
					formatBRL(math.Max(0, budget.RemainingAmount)), formatBRL(amount), description, formatBRL(over), goalHint,
				),
			}
		}

		afterUsedPct := 0.0
		if budget.LimitAmount > 0 {
			afterUsedPct = ((budget.SpentAmount + amount) / budget.LimitAmount) * 100
		}
		if afterUsedPct >= 80 {
			return llmVerdictPayload{
				Verdict:  "WARNING",
				Headline: fmt.Sprintf("Atenção: %s chegaria a %.0f%% do limite", budget.Category, afterUsedPct),
				Argument: fmt.Sprintf(
					"O gasto de %s em \"%s\" ainda cabe no orçamento de %s (%s), mas deixaria apenas %s livres (%.0f%% usado).%s",
					formatBRL(amount), description, budget.Category, periodLabel, formatBRL(remainingAfter), afterUsedPct, goalHint,
				),
			}
		}

		return llmVerdictPayload{
			Verdict:  "APPROVED",
			Headline: fmt.Sprintf("Cabe no orçamento de %s (restarão %s)", budget.Category, formatBRL(remainingAfter)),
			Argument: fmt.Sprintf(
				"Com %s em \"%s\", você usaria %.0f%% do orçamento %s de %s e ainda teria %s livres.%s",
				formatBRL(amount), description, afterUsedPct, periodLabel, budget.Category, formatBRL(remainingAfter), goalHint,
			),
		}
	}

	// No budget configured for this category — evaluate against monthly balance and accounts
	if snap.Summary.MonthIncome > 0 && amount > snap.Summary.MonthBalance {
		return llmVerdictPayload{
			Verdict:  "WARNING",
			Headline: fmt.Sprintf("Sem orçamento para %s e valor acima do saldo do mês", category),
			Argument: fmt.Sprintf(
				"Você não tem um orçamento definido para \"%s\". Seu saldo líquido do mês atual está em %s (receitas %s − saídas %s), então gastar %s em \"%s\" deixaria o mês negativo.%s",
				category, formatBRL(snap.Summary.MonthBalance), formatBRL(snap.Summary.MonthIncome),
				formatBRL(snap.Summary.MonthExpense+snap.Summary.MonthInvestment), formatBRL(amount), description, goalHint,
			),
		}
	}

	return llmVerdictPayload{
		Verdict:  "APPROVED",
		Headline: fmt.Sprintf("Gasto avaliado: %s em %s", formatBRL(amount), category),
		Argument: fmt.Sprintf(
			"Não há limite configurado na aba Orçamentos para \"%s\". Seu saldo atual em contas é %s e o resultado do mês está em %s.%s",
			category, formatBRL(snap.Summary.TotalAccountsBalance), formatBRL(snap.Summary.MonthBalance), goalHint,
		),
	}
}

func buildLocalAnalyticalReply(question string, snap postgres.UserFinancialSnapshot) string {
	q := strings.ToLower(strings.TrimSpace(question))

	var b strings.Builder

	switch {
	case containsAny(q, "meta", "metas", "objetivo", "quest", "falta"):
		if len(snap.Goals) == 0 {
			b.WriteString("Você ainda não cadastrou nenhuma meta na aba **Metas**. Crie suas metas lá para eu acompanhar seu progresso e direcionar economias para elas.")
		} else {
			b.WriteString("Aqui está o resumo atual das suas **Metas**:\n")
			for _, g := range snap.Goals {
				line := fmt.Sprintf("- **%s**: %s / %s (%.1f%% — faltam %s)",
					g.Name, formatBRL(g.Current), formatBRL(g.Target), g.ProgressPercentage, formatBRL(g.Remaining))
				if g.DueDate != "" {
					line += fmt.Sprintf(" • prazo %s", g.DueDate)
				}
				b.WriteString(line + "\n")
			}
		}

	case containsAny(q, "orçamento", "orcamento", "limite", "estour", "semanal"):
		if len(snap.Budgets) == 0 {
			b.WriteString("Você ainda não tem orçamentos definidos na aba **Orçamento**. Cadastre limites mensais ou semanais por categoria para acompanhar seu ritmo de gastos.")
		} else {
			b.WriteString("Situação atual dos seus **Orçamentos**:\n")
			for _, bg := range snap.Budgets {
				ciclo := "mensal"
				if bg.Period == "weekly" {
					ciclo = "semanal"
				}
				statusIcon := "🟢"
				if bg.Status == "yellow" {
					statusIcon = "🟡"
				} else if bg.Status == "red" {
					statusIcon = "🔴"
				}
				b.WriteString(fmt.Sprintf("- %s **%s** (%s): %s / %s (%.1f%% • restante: %s)\n",
					statusIcon, bg.Category, ciclo, formatBRL(bg.SpentAmount), formatBRL(bg.LimitAmount), bg.UsedPercentage, formatBRL(bg.RemainingAmount)))
			}
		}

	case containsAny(q, "invest", "carteira", "ativo", "patrim"):
		if len(snap.Investments) == 0 {
			b.WriteString(fmt.Sprintf("Você ainda não possui ativos cadastrados em **Investimentos**. Neste mês, você registrou %s em movimentações de investimento.", formatBRL(snap.Summary.MonthInvestment)))
		} else {
			b.WriteString(fmt.Sprintf("Sua carteira cadastrada soma **%s** distribuídos em %d ativo(s):\n", formatBRL(snap.Summary.TotalInvestedAssets), len(snap.Investments)))
			limit := min(6, len(snap.Investments))
			for i := 0; i < limit; i++ {
				inv := snap.Investments[i]
				label := inv.Name
				if inv.Ticker != "" {
					label = inv.Ticker + " (" + inv.Name + ")"
				}
				b.WriteString(fmt.Sprintf("- **%s**: %s\n", label, formatBRL(inv.TotalValue)))
			}
		}

	case containsAny(q, "gasto", "gastei", "despesa", "categoria", "resumo", "saldo", "mês", "mes", "conta"):
		b.WriteString(fmt.Sprintf("**Resumo do mês atual (%s):**\n", snap.ReferenceDate[:7]))
		b.WriteString(fmt.Sprintf("- Receitas: **%s**\n", formatBRL(snap.Summary.MonthIncome)))
		b.WriteString(fmt.Sprintf("- Despesas: **%s**\n", formatBRL(snap.Summary.MonthExpense)))
		b.WriteString(fmt.Sprintf("- Investimentos: **%s**\n", formatBRL(snap.Summary.MonthInvestment)))
		b.WriteString(fmt.Sprintf("- Resultado do mês: **%s**\n", formatBRL(snap.Summary.MonthBalance)))
		b.WriteString(fmt.Sprintf("- Saldo total em contas: **%s**\n", formatBRL(snap.Summary.TotalAccountsBalance)))
		if len(snap.CategoryExpenses) > 0 {
			b.WriteString("\n**Maiores categorias de saída no mês:**\n")
			limit := min(5, len(snap.CategoryExpenses))
			for i := 0; i < limit; i++ {
				c := snap.CategoryExpenses[i]
				b.WriteString(fmt.Sprintf("- %s: %s (%d lanç.)\n", c.Category, formatBRL(c.Total), c.Count))
			}
		}

	default:
		b.WriteString(fmt.Sprintf("Resumo rápido das suas finanças hoje: receitas do mês **%s**, despesas **%s**, saldo do mês **%s** e saldo total em contas **%s**.\n",
			formatBRL(snap.Summary.MonthIncome), formatBRL(snap.Summary.MonthExpense),
			formatBRL(snap.Summary.MonthBalance), formatBRL(snap.Summary.TotalAccountsBalance)))
		if len(snap.Budgets) > 0 {
			b.WriteString(fmt.Sprintf("Você tem **%d orçamento(s)** ativo(s) e **%d meta(s)** cadastrada(s).\n", len(snap.Budgets), len(snap.Goals)))
		}
		b.WriteString("\nPara conversas livres mais inteligentes sobre qualquer pergunta, clique em **⚙ Configurar IA** no topo e adicione uma chave gratuita do **Google Gemini** ou **Groq**.")
	}

	return strings.TrimSpace(b.String())
}

// ── Multi-Provider LLM Calls ─────────────────────────────────

func (s *Service) callLLMChat(
	ctx context.Context,
	creds resolvedAICredentials,
	systemPrompt string,
	history []domain.AssistantChatMessageDTO,
	userMessage string,
) (string, error) {
	if creds.Provider == ProviderGemini {
		return s.callGeminiChat(ctx, creds, systemPrompt, history, userMessage, false)
	}
	return s.callOpenAICompatibleChat(ctx, creds, systemPrompt, history, userMessage, false)
}

func (s *Service) callLLMEvaluateSpend(
	ctx context.Context,
	creds resolvedAICredentials,
	snap postgres.UserFinancialSnapshot,
	description string,
	amount float64,
	category string,
	matchedBudget *domain.AssistantBudgetStatusDTO,
) (llmVerdictPayload, error) {
	sysPrompt := buildSpendEvaluationSystemPrompt(snap, matchedBudget)
	userPrompt := fmt.Sprintf(
		"Quero gastar %s em \"%s\" na categoria \"%s\". Avalie com base nos meus dados reais e responda estritamente no JSON solicitado.",
		formatBRL(amount), description, category,
	)

	var rawText string
	var err error
	if creds.Provider == ProviderGemini {
		rawText, err = s.callGeminiChat(ctx, creds, sysPrompt, nil, userPrompt, true)
	} else {
		rawText, err = s.callOpenAICompatibleChat(ctx, creds, sysPrompt, nil, userPrompt, true)
	}
	if err != nil {
		return llmVerdictPayload{}, err
	}

	cleaned := stripMarkdownJSON(rawText)
	var parsed llmVerdictPayload
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		return llmVerdictPayload{}, err
	}
	return parsed, nil
}

func (s *Service) callGeminiChat(
	ctx context.Context,
	creds resolvedAICredentials,
	systemPrompt string,
	history []domain.AssistantChatMessageDTO,
	userMessage string,
	jsonMode bool,
) (string, error) {
	model := creds.Model
	if model == "" {
		model = DefaultModelForProvider(ProviderGemini)
	}

	contents := make([]map[string]any, 0, len(history)+1)
	for _, m := range history {
		role := "user"
		if m.Role == "assistant" {
			role = "model"
		}
		contents = append(contents, map[string]any{
			"role":  role,
			"parts": []map[string]string{{"text": m.Content}},
		})
	}
	contents = append(contents, map[string]any{
		"role":  "user",
		"parts": []map[string]string{{"text": userMessage}},
	})

	genCfg := map[string]any{
		"temperature": 0.5,
	}
	if jsonMode {
		genCfg["responseMimeType"] = "application/json"
	}

	reqBody := map[string]any{
		"system_instruction": map[string]any{
			"parts": []map[string]string{{"text": systemPrompt}},
		},
		"contents":         contents,
		"generationConfig": genCfg,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	endpoint := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, creds.APIKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("gemini retornou HTTP %d: %s", resp.StatusCode, extractProviderError(respBytes))
	}

	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("resposta vazia do Gemini")
	}

	var out strings.Builder
	for _, p := range parsed.Candidates[0].Content.Parts {
		out.WriteString(p.Text)
	}
	return out.String(), nil
}

func (s *Service) callOpenAICompatibleChat(
	ctx context.Context,
	creds resolvedAICredentials,
	systemPrompt string,
	history []domain.AssistantChatMessageDTO,
	userMessage string,
	jsonMode bool,
) (string, error) {
	baseURL := "https://api.openai.com/v1/chat/completions"
	switch creds.Provider {
	case ProviderGroq:
		baseURL = "https://api.groq.com/openai/v1/chat/completions"
	case ProviderOpenRouter:
		baseURL = "https://openrouter.ai/api/v1/chat/completions"
	}

	model := creds.Model
	if model == "" {
		model = DefaultModelForProvider(creds.Provider)
	}

	messages := make([]map[string]string, 0, len(history)+2)
	messages = append(messages, map[string]string{"role": "system", "content": systemPrompt})
	for _, m := range history {
		role := "user"
		if m.Role == "assistant" {
			role = "assistant"
		}
		messages = append(messages, map[string]string{"role": role, "content": m.Content})
	}
	messages = append(messages, map[string]string{"role": "user", "content": userMessage})

	reqBody := map[string]any{
		"model":       model,
		"messages":    messages,
		"temperature": 0.5,
	}
	if jsonMode {
		reqBody["response_format"] = map[string]string{"type": "json_object"}
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+creds.APIKey)
	if creds.Provider == ProviderOpenRouter {
		req.Header.Set("HTTP-Referer", "https://gofund.app")
		req.Header.Set("X-Title", "GoFund Assistente Financeiro")
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("%s retornou HTTP %d: %s", creds.Provider, resp.StatusCode, extractProviderError(respBytes))
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("resposta vazia de %s", creds.Provider)
	}
	return parsed.Choices[0].Message.Content, nil
}

// ── Helpers ──────────────────────────────────────────────────

func normalizeVerdict(v string) string {
	switch strings.ToUpper(strings.TrimSpace(v)) {
	case "APPROVED", "WARNING", "DENIED":
		return strings.ToUpper(strings.TrimSpace(v))
	default:
		return "WARNING"
	}
}

func stripMarkdownJSON(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}

func extractProviderError(body []byte) string {
	var parsed struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &parsed); err == nil && parsed.Error.Message != "" {
		return parsed.Error.Message
	}
	txt := strings.TrimSpace(string(body))
	if len(txt) > 180 {
		return txt[:180]
	}
	return txt
}

func containsAny(s string, keywords ...string) bool {
	for _, kw := range keywords {
		if strings.Contains(s, kw) {
			return true
		}
	}
	return false
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func formatBRL(value float64) string {
	neg := value < 0
	if neg {
		value = -value
	}
	intPart := int64(math.Floor(value))
	decPart := int64(math.Round((value - float64(intPart)) * 100))
	if decPart >= 100 {
		intPart++
		decPart -= 100
	}

	intStr := fmt.Sprintf("%d", intPart)
	var grouped strings.Builder
	rem := len(intStr) % 3
	if rem > 0 {
		grouped.WriteString(intStr[:rem])
	}
	for i := rem; i < len(intStr); i += 3 {
		if grouped.Len() > 0 {
			grouped.WriteByte('.')
		}
		grouped.WriteString(intStr[i : i+3])
	}

	prefix := "R$ "
	if neg {
		prefix = "-R$ "
	}
	return fmt.Sprintf("%s%s,%02d", prefix, grouped.String(), decPart)
}
