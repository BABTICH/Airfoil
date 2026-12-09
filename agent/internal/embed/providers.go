package embed

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

// postJSON sends body as JSON and decodes the response into out.
func postJSON(ctx context.Context, client *http.Client, url string, headers map[string]string, body, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("post %s: %w", url, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return fmt.Errorf("read %s: %w", url, err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("post %s: %s: %s", url, resp.Status, snippet(raw))
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decode %s: %w", url, err)
	}
	return nil
}

// snippet trims an error body to something loggable.
func snippet(b []byte) string {
	const max = 200
	s := strings.TrimSpace(string(b))
	if len(s) > max {
		s = s[:max] + "…"
	}
	return s
}

// dims records the vector width once the first response arrives.
type dims struct {
	mu sync.Mutex
	n  int
}

func (d *dims) set(n int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.n == 0 {
		d.n = n
	}
}

func (d *dims) get() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.n
}

// --- OpenRouter -------------------------------------------------------------

// openRouterEmbedder uses OpenRouter's OpenAI-compatible embeddings endpoint.
type openRouterEmbedder struct {
	client  *http.Client
	baseURL string
	apiKey  string
	model   string
	dims    dims
}

func newOpenRouterEmbedder(client *http.Client, baseURL, apiKey, model string) *openRouterEmbedder {
	return &openRouterEmbedder{
		client:  client,
		baseURL: strings.TrimSuffix(baseURL, "/"),
		apiKey:  apiKey,
		model:   model,
	}
}

func (o *openRouterEmbedder) Name() string    { return "openrouter:" + o.model }
func (o *openRouterEmbedder) Dimensions() int { return o.dims.get() }

func (o *openRouterEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	return embedBatches(ctx, texts, 32, o.embedBatch)
}

func (o *openRouterEmbedder) embedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	var resp struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}

	err := postJSON(ctx, o.client, o.baseURL+"/embeddings",
		map[string]string{
			"Authorization": "Bearer " + o.apiKey,
			"HTTP-Referer":  "https://github.com/papitsho/airfoil",
			"X-Title":       "Airfoil",
		},
		map[string]any{
			"model":           o.model,
			"input":           texts,
			"encoding_format": "float",
		}, &resp)
	if err != nil {
		return nil, fmt.Errorf("openrouter: %w", err)
	}

	// The API documents an index field; honour it rather than assuming order.
	out := make([][]float32, len(resp.Data))
	for _, d := range resp.Data {
		if d.Index < 0 || d.Index >= len(out) {
			return nil, fmt.Errorf("openrouter: response index %d out of range", d.Index)
		}
		out[d.Index] = d.Embedding
	}
	for i, v := range out {
		if v == nil {
			return nil, fmt.Errorf("openrouter: no vector for input %d", i)
		}
	}
	if len(out) > 0 {
		o.dims.set(len(out[0]))
	}
	return out, nil
}
