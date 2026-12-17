package metadata

import (
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"testing"
)

func TestClientCacheReusesConnectionsUntilProxyChanges(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	var cache ClientCache
	client := func(mode, url string) *http.Client {
		return newGetterConfig([]GetterOption{cache.WithProxy(mode, url)}).client
	}
	for i := range 2 {
		reused := false
		trace := &httptrace.ClientTrace{GotConn: func(info httptrace.GotConnInfo) { reused = info.Reused }}
		req, err := http.NewRequestWithContext(httptrace.WithClientTrace(t.Context(), trace), http.MethodGet, server.URL, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client("direct", "").Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if reused != (i == 1) {
			t.Fatalf("request %d: reused = %v", i+1, reused)
		}
	}
	direct := client("direct", server.URL)
	manual := client("manual", server.URL)
	if direct == manual || manual == client("manual", "http://127.0.0.1:8888") {
		t.Fatal("proxy changes must replace the client")
	}
}
