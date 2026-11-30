package utils

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func withKeenableServer(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	original := keenableSearchURL
	keenableSearchURL = server.URL
	t.Cleanup(func() { keenableSearchURL = original })
}

func TestSearchViaKeenableFormatsResults(t *testing.T) {
	var gotKey string
	var gotBody map[string]interface{}
	withKeenableServer(t, func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("X-API-Key")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"results":[{"title":"T1","url":"https://a.example","snippet":"S1"},{"title":"T2","url":"https://b.example","snippet":"S2"}]}`))
	})

	result, err := SearchViaKeenable("ever17", "keen_test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotKey != "keen_test" {
		t.Errorf("X-API-Key = %q", gotKey)
	}
	if gotBody["query"] != "ever17" || gotBody["mode"] != "realtime" {
		t.Errorf("request body = %v", gotBody)
	}
	for _, want := range []string{"来源: Keenable", "ever17", "- T1\n  S1\n  https://a.example", "- T2"} {
		if !strings.Contains(result, want) {
			t.Errorf("result missing %q:\n%s", want, result)
		}
	}
}

func TestSearchViaKeenableReturnsErrorOnHTTPFailure(t *testing.T) {
	withKeenableServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`invalid key`))
	})

	_, err := SearchViaKeenable("q", "bad")
	if err == nil || !strings.Contains(err.Error(), "HTTP 401") {
		t.Fatalf("expected HTTP 401 error, got %v", err)
	}
}

func TestSearchViaKeenableReturnsErrorOnEmptyResults(t *testing.T) {
	withKeenableServer(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"results":[]}`))
	})

	if _, err := SearchViaKeenable("q", "k"); err == nil {
		t.Fatal("expected an error for empty results so the caller falls back")
	}
}
