package app

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPluginDevelopmentGate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	d := &pluginDevelopment{}
	mux := http.NewServeMux()
	d.bind(mux, 56789)
	check := func(token, origin string, want int) {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "/plugin-dev", bytes.NewBufferString("{}"))
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("got %d, want %d", w.Code, want)
		}
	}
	check("", "", 404)
	if err := d.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	ep := d.access.Load()
	if ep == nil || ep.Port != 56789 || ep.Token == "" || ep.file != filepath.Join(home, ".lunabox", "plugin-dev.json") {
		t.Fatal("missing private endpoint")
	}
	if info, err := os.Stat(ep.file); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatal("wrong endpoint permissions")
	}
	check("wrong", "", 404)
	check(ep.Token, "https://example.com", 404)
	check(ep.Token, "", 400) // Authenticated, but no session in the request.
	if err := d.SetEnabled(false); err != nil {
		t.Fatal(err)
	}
	check(ep.Token, "", 404)
	if _, err := os.Stat(ep.file); !os.IsNotExist(err) {
		t.Fatal("endpoint survived disable")
	}
	if err := d.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	defer d.revoke()
	check(ep.Token, "", 404)
}
