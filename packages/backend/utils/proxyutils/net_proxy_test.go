package proxyutils

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testClient(t *testing.T, mode, address string, timeout time.Duration) *http.Client {
	t.Helper()
	c, _, err := NewHTTPClient(timeout, mode, address)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestHTTPClientsShareConnections(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Peer", r.RemoteAddr)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	a := testClient(t, " DIRECT ", "ignored", time.Second)
	b := testClient(t, ProxyModeDirect, "", 2*time.Second)
	if a == b || a.Timeout != time.Second || b.Timeout != 2*time.Second {
		t.Fatal("clients must retain independent timeouts")
	}
	if requestPeer(t, a, server.URL) != requestPeer(t, b, server.URL) {
		t.Fatal("second client did not reuse the first connection")
	}
}

func requestPeer(t *testing.T, c *http.Client, target string) string {
	t.Helper()
	resp, err := c.Get(target)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	peer := resp.Header.Get("Peer")
	if peer == "" {
		t.Fatal("missing peer")
	}
	return peer
}

func TestManualProxySwitch(t *testing.T) {
	proxy := func(name string) string {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Peer", name)
			w.WriteHeader(http.StatusNoContent)
		}))
		t.Cleanup(server.Close)
		return server.URL
	}
	first := proxy("A")
	a := testClient(t, "manual", first, time.Second)
	b := testClient(t, " MANUAL ", " "+strings.TrimPrefix(first, "http://")+" ", time.Second)
	if a.Transport != b.Transport {
		t.Fatal("equivalent proxy addresses should share a transport")
	}
	if _, _, err := NewHTTPClient(time.Second, "manual", "http://"); err == nil {
		t.Fatal("accepted invalid proxy")
	}
	const target = "http://example.invalid/"
	if requestPeer(t, a, target) != "A" {
		t.Fatal("first proxy not used")
	}
	c := testClient(t, "manual", proxy("B"), time.Second)
	if requestPeer(t, c, target) != "B" || requestPeer(t, a, target) != "A" {
		t.Fatal("proxy changed for the wrong client")
	}
}

func TestConcurrentProxyClients(t *testing.T) {
	const n = 16
	results := make(chan http.RoundTripper, n)
	for range n {
		go func() {
			c, _, err := NewHTTPClient(time.Second, ProxyModeManual, "http://user:one@localhost:8080")
			if err != nil {
				t.Error(err)
				results <- nil
				return
			}
			results <- c.Transport
		}()
	}
	first := <-results
	for i := 1; i < n; i++ {
		if <-results != first {
			t.Error("concurrent clients created separate transports")
		}
	}
	if first == testClient(t, "manual", "http://user:two@localhost:8080", time.Second).Transport {
		t.Fatal("different proxy credentials shared a transport")
	}
}
