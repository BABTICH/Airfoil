// Package rerank scores candidate story clusters against a relevance query
// using OpenRouter's /rerank endpoint.
package rerank

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/papitsho/airfoil/internal/config"
)

const requestTimeout = 60 * time.Second

// Reranker scores documents against a query, returning one relevance score per
// document in the input order.
type Reranker interface {
	Rerank(ctx context.Context, query string, documents []string) ([]float64, error)
	Name() string
}

// New builds the OpenRouter reranker from cfg.
func New(cfg *config.Config) (Reranker, error) {
	if cfg.Rerank.APIKey == "" {
		return nil, fmt.Errorf("rerank: OPENROUTER_API_KEY is not set")
	}
	if cfg.Rerank.Model == "" {
		return nil, fmt.Errorf("rerank: OPENROUTER_RERANK_MODEL is not set")
	}
	client := &http.Client{Timeout: requestTimeout}
	return newOpenRouterReranker(client, cfg.Rerank.BaseURL, cfg.Rerank.APIKey, cfg.Rerank.Model), nil
}

type openRouterReranker struct {
	client  *http.Client
	baseURL string
	apiKey  string
	model   string
}

func newOpenRouterReranker(client *http.Client, baseURL, apiKey, model string) *openRouterReranker {
	return &openRouterReranker{
		client:  client,
		baseURL: strings.TrimSuffix(baseURL, "/"),
		apiKey:  apiKey,
		model:   model,
	}
}

func (r *openRouterReranker) Name() string { return "openrouter:" + r.model }

func (r *openRouterReranker) Rerank(ctx context.Context, query string, documents []string) ([]float64, error) {
	if len(documents) == 0 {
		return nil, nil
	}

	payload, err := json.Marshal(map[string]any{
		"model":     r.model,
		"query":     query,
		"documents": documents,
	})
	if err != nil {
		return nil, fmt.Errorf("openrouter rerank: encode request: %w", err)
	}

	url := r.baseURL + "/rerank"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("openrouter rerank: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+r.apiKey)
	req.Header.Set("HTTP-Referer", "https://github.com/papitsho/airfoil")
	req.Header.Set("X-Title", "Airfoil")

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("openrouter rerank: post %s: %w", url, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, fmt.Errorf("openrouter rerank: read %s: %w", url, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openrouter rerank: post %s: %s: %s", url, resp.Status, snippet(raw))
	}

	var parsed struct {
		Results []struct {
			Index          int     `json:"index"`
			RelevanceScore float64 `json:"relevance_score"`
		} `json:"results"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("openrouter rerank: decode %s: %w", url, err)
	}
	if len(parsed.Results) != len(documents) {
		return nil, fmt.Errorf("openrouter rerank: got %d results for %d documents", len(parsed.Results), len(documents))
	}

	scores := make([]float64, len(documents))
	seen := make([]bool, len(documents))
	for _, res := range parsed.Results {
		if res.Index < 0 || res.Index >= len(documents) {
			return nil, fmt.Errorf("openrouter rerank: response index %d out of range", res.Index)
		}
		if seen[res.Index] {
			return nil, fmt.Errorf("openrouter rerank: duplicate index %d", res.Index)
		}
		seen[res.Index] = true
		scores[res.Index] = res.RelevanceScore
	}
	return scores, nil
}

func snippet(b []byte) string {
	const max = 200
	s := strings.TrimSpace(string(b))
	if len(s) > max {
		s = s[:max] + "…"
	}
	return s
}
