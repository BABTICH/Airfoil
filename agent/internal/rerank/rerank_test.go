package rerank

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpenRouterReranker(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rerank" {
			t.Errorf("path = %q, want /rerank", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer or-key" {
			t.Errorf("Authorization = %q, want Bearer or-key", got)
		}
		if got := r.Header.Get("HTTP-Referer"); got != "https://github.com/papitsho/airfoil" {
			t.Errorf("HTTP-Referer = %q", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(`{"results":[
			{"index":1,"relevance_score":0.92},
			{"index":0,"relevance_score":0.15}
		]}`))
	}))
	defer srv.Close()

	rr := newOpenRouterReranker(srv.Client(), srv.URL, "or-key", "mongodb/rerank-2.5-lite")
	scores, err := rr.Rerank(context.Background(), "AI tooling", []string{"doc A", "doc B"})
	if err != nil {
		t.Fatalf("Rerank() = %v", err)
	}
	if len(scores) != 2 {
		t.Fatalf("got %d scores, want 2", len(scores))
	}
	if scores[0] != 0.15 || scores[1] != 0.92 {
		t.Errorf("scores = %v, want [0.15 0.92]", scores)
	}
	if body["model"] != "mongodb/rerank-2.5-lite" {
		t.Errorf("model = %v", body["model"])
	}
}

func TestOpenRouterRerankerEmptyInput(t *testing.T) {
	rr := newOpenRouterReranker(http.DefaultClient, "https://example.test", "k", "m")
	scores, err := rr.Rerank(context.Background(), "query", nil)
	if err != nil || scores != nil {
		t.Errorf("Rerank(nil) = %v, %v; want nil, nil", scores, err)
	}
}

func TestOpenRouterRerankerSurfacesHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"invalid api key"}`))
	}))
	defer srv.Close()

	rr := newOpenRouterReranker(srv.Client(), srv.URL, "bad", "m")
	_, err := rr.Rerank(context.Background(), "q", []string{"doc"})
	if err == nil {
		t.Fatal("Rerank() = nil, want error")
	}
	if !strings.Contains(err.Error(), "401") {
		t.Errorf("error = %v, want 401", err)
	}
}
