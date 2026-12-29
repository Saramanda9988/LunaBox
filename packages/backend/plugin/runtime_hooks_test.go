package plugin

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func mountHookPage(t *testing.T, code string) (*Manager, func() UITreeUpdate) {
	t.Helper()
	mgr := startTestManager(t, map[string]string{"hooks": code + `
export function apply(ctx) {
  ctx.ui.slot('sidebar.page', { id: 'page', title: 'Hooks', render });
}`}, []string{"hooks"})
	enableTestPlugin(t, mgr, "hooks")
	updates := make(chan UITreeUpdate, 8)
	t.Cleanup(mgr.UI().SubscribeTreeUpdates(func(u UITreeUpdate) { updates <- u }))
	mgr.MountSlot("hooks-page", "hooks", SlotSidebarPage, "page", nil)
	return mgr, func() UITreeUpdate {
		t.Helper()
		select {
		case u := <-updates:
			if u.Error != "" || u.Tree == nil {
				t.Fatalf("render failed: %+v", u)
			}
			return u
		case <-time.After(3 * time.Second):
			t.Fatal("timed out waiting for tree")
			return UITreeUpdate{}
		}
	}
}

func pressHookButton(t *testing.T, mgr *Manager, u UITreeUpdate, button *UINode) {
	t.Helper()
	if button.Events["press"] == "" {
		t.Fatalf("missing press handler: %+v", button)
	}
	mgr.DispatchEvent(UIEvent{InstanceID: u.InstanceID, PluginID: u.PluginID, Version: u.Version, HandlerID: button.Events["press"]})
}

func TestRuntimeCallbackAndReducer(t *testing.T) {
	mgr, next := mountHookPage(t, `
import { Button, useCallback, useReducer } from 'lunabox';
let initializations = 0, firstDispatch, lastCallback;
function render({ factor = 1 }) {
  const [count, dispatch] = useReducer((n, delta) => n + factor * delta, 2);
  const [lazy, add] = useReducer((n, delta) => n + delta, '10', s => {
    initializations++;
    return Number(s);
  });
  if (!firstDispatch) firstDispatch = dispatch;
  const callback = useCallback(() => { firstDispatch(2); add(1); }, [factor]);
  const label = [count, lazy, initializations, dispatch === firstDispatch, callback === lastCallback].join(',');
  lastCallback = callback;
  return Button({ label, onPress: callback });
}`)
	check := func(want string) UITreeUpdate {
		t.Helper()
		u := next()
		if got := u.Tree.Props["label"]; got != want {
			t.Fatalf("got %v, want %s", got, want)
		}
		return u
	}
	u := check("2,10,1,true,false")
	pressHookButton(t, mgr, u, u.Tree)
	check("4,11,1,true,true")
	mgr.UpdateSlot("hooks-page", "hooks", SlotSidebarPage, "page", map[string]int{"factor": 3})
	u = check("4,11,1,true,false")
	pressHookButton(t, mgr, u, u.Tree)
	check("10,12,1,true,true")
}

func TestRuntimeContextScopes(t *testing.T) {
	_, next := mountHookPage(t, `
import { Column, Fragment, h, createContext, useContext } from 'lunabox';
const Theme = createContext('default'), Locale = createContext('en');
function Read() { return useContext(Theme) + ':' + useContext(Locale); }
function render() {
  return h(Locale.Provider, { value: 'fr' }, h(Column, null,
    h(Read),
    h(Theme.Provider, { value: 'outer' },
      h(Column, null, h(Read)),
      h(Fragment, null, h(Theme.Provider, { value: 'inner' }, h(Read)), h(Read))),
    h(Read)));
}`)
	kids := next().Tree.Children
	if len(kids) != 5 || len(kids[1].Children) != 1 {
		t.Fatalf("unexpected provider wrappers: %+v", kids)
	}
	for i, want := range []string{"default:fr", "outer:fr", "inner:fr", "outer:fr", "default:fr"} {
		node := kids[i]
		if i == 1 {
			node = node.Children[0]
		}
		if got := node.Props["text"]; got != want {
			t.Errorf("child %d: got %v, want %s", i, got, want)
		}
	}
}

func TestRuntimeErrorBoundaryRecovery(t *testing.T) {
	mgr, next := mountHookPage(t, `
import { Button, Column, ErrorBoundary, h, createContext, useContext, useState, useEffect } from 'lunabox';
const Scope = createContext('outside');
let errors = 0, attempts = 0, effects = 0, repaired = false;
function Child({ fail }) {
  useState('child');
  useEffect(() => { effects++; }, []);
  attempts++;
  if (fail && !repaired) throw new Error(useContext(Scope));
  return 'ready';
}
function Sibling() {
  const [count, setCount] = useState(0);
  return Button({ label: [useContext(Scope), count, errors, attempts, effects].join(','),
    onPress: () => setCount(count + 1) });
}
function render({ id = 1, fail = true }) {
  return h(Column, null,
    h(ErrorBoundary, {
      resetKeys: [id],
      onError(error) { if (error.message === 'inside') errors++; },
      fallback: (error, reset) => Button({
        label: error.message + ':' + useContext(Scope),
        onPress() { repaired = true; reset(); },
      }),
    }, 'partial', h(Scope.Provider, { value: 'inside' }, h(Column, null, h(Child, { fail })))),
    h(Sibling));
}`)
	check := func(failed bool, want string) UITreeUpdate {
		t.Helper()
		u := next()
		kids := u.Tree.Children
		if failed {
			if len(kids) != 2 || kids[0].Props["label"] != "inside:outside" {
				t.Fatalf("expected isolated fallback, got %+v", kids)
			}
		} else if len(kids) != 3 || kids[0].Props["text"] != "partial" || len(kids[1].Children) != 1 || kids[1].Children[0].Props["text"] != "ready" {
			t.Fatalf("expected recovered children, got %+v", kids)
		}
		if got := kids[len(kids)-1].Props["label"]; got != want {
			t.Fatalf("sibling label = %v, want %s", got, want)
		}
		return u
	}
	u := check(true, "outside,0,1,1,0")
	pressHookButton(t, mgr, u, u.Tree.Children[1])
	u = check(true, "outside,1,1,1,0")
	pressHookButton(t, mgr, u, u.Tree.Children[0])
	u = check(false, "outside,1,1,2,0")
	pressHookButton(t, mgr, u, u.Tree.Children[2])
	check(false, "outside,2,1,3,1")
}

func TestRuntimeErrorBoundaryResetKeys(t *testing.T) {
	mgr, next := mountHookPage(t, `
import { ErrorBoundary, Text, h } from 'lunabox';
function BadProps() {
  return Text({ text: { toJSON() { throw new Error('serialize'); } } });
}
function render({ id = 1, fail = true }) {
  return h(ErrorBoundary, { resetKeys: [id], fallback: Text({ text: 'outer' }) },
    h(ErrorBoundary, { fallback: () => { throw new Error('fallback'); } },
      fail ? h(BadProps) : 'ready'));
}`)
	for i, want := range []string{"outer", "outer", "ready"} {
		if i > 0 {
			mgr.UpdateSlot("hooks-page", "hooks", SlotSidebarPage, "page", map[string]any{"id": i, "fail": false})
		}
		if got := next().Tree.Props["text"]; got != want {
			t.Fatalf("render %d: got %v, want %s", i, got, want)
		}
	}
}

func TestRuntimeUITreeStringLimit(t *testing.T) {
	for _, size := range []int{128 * 1024, 512 * 1024, 512*1024 + 1} {
		raw := fmt.Sprintf(`{"t":"Markdown","p":{"text":"%s"}}`, strings.Repeat("x", size))
		_, err := DecodeAndValidateUITree([]byte(raw))
		if size <= 512*1024 && err != nil {
			t.Errorf("%d bytes: %v", size, err)
		} else if size > 512*1024 && (err == nil || !strings.Contains(err.Error(), "512 KiB")) {
			t.Errorf("expected 512 KiB error, got %v", err)
		}
	}
}

func TestRuntimeFetchBinaryBodies(t *testing.T) {
	want := []byte{0, 0xff, 0x80, 13, 10, 42}
	checkBytes := func(name string, r io.Reader) {
		data, err := io.ReadAll(r)
		if err != nil || !bytes.Equal(data, want) {
			t.Errorf("%s: got %x, want %x, err=%v", name, data, want, err)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType := r.Header.Get("Content-Type")
		if r.Method != "POST" {
			t.Errorf("unexpected method: %s", r.Method)
		}
		switch r.URL.Path {
		case "/form", "/custom":
			if r.URL.Path == "/form" && !strings.HasPrefix(contentType, "multipart/form-data; boundary=----LunaBoxFormBoundary") {
				t.Errorf("unexpected generated content type %q", contentType)
			}
			if r.URL.Path == "/custom" && contentType != "multipart/form-data; boundary=custom" {
				t.Errorf("overwrote explicit boundary: %q", contentType)
			}
			if err := r.ParseMultipartForm(1024); err != nil {
				t.Errorf("parse multipart: %v", err)
				return
			}
			defer r.MultipartForm.RemoveAll()
			if got := r.MultipartForm.Value["title"]; len(got) != 2 || got[0] != "月光" || got[1] != "part two" {
				t.Errorf("unexpected text fields: %q", got)
			}
			for _, part := range []struct{ field, filename, mime string }{
				{"file", "data.bin", "application/x-test"},
				{"blob", "blob", "application/octet-stream"},
				{"named", "copy.bin", "application/x-copy"},
			} {
				file, header, err := r.FormFile(part.field)
				if err != nil {
					t.Errorf("missing %s: %v", part.field, err)
					continue
				}
				if header.Filename != part.filename || header.Header.Get("Content-Type") != part.mime {
					t.Errorf("unexpected %s headers: %v", part.field, header.Header)
				}
				checkBytes(part.field, file)
				file.Close()
			}
		case "/typed", "/buffer", "/blob", "/override":
			if r.URL.Path == "/blob" && contentType != "application/x-test" {
				t.Errorf("missing blob content type: %q", contentType)
			}
			if r.URL.Path == "/override" && contentType != "application/custom" {
				t.Errorf("overwrote explicit content type: %q", contentType)
			}
			checkBytes(r.URL.Path, r.Body)
		default:
			t.Errorf("unexpected URL: %s", r.URL)
		}
		fmt.Fprint(w, r.URL.Path)
	}))
	defer server.Close()
	mgr := startTestManager(t, map[string]string{"upload": fmt.Sprintf(`
export async function apply(ctx) {
  const bytes = new Uint8Array([0, 255, 128, 13, 10, 42]);
  const blob = new Blob([bytes], { type: 'application/x-test' });
  const form = new FormData();
  form.append('title', '月光');
  form.append('title', 'part two');
  form.append('file', new File([blob], 'data.bin', { type: blob.type }));
  form.append('blob', new Blob([bytes]));
  form.append('named', new Blob([bytes], { type: 'application/x-copy' }), 'copy.bin');
  const headers = new Headers();
  const results = [];
  for (const [path, body, h] of [
    ['/form', form, headers],
    ['/custom', form, { 'content-type': 'multipart/form-data; boundary=custom' }],
    ['/blob', blob],
    ['/override', blob, [['Content-Type', 'application/custom']]],
    ['/typed', new Uint8Array([8, ...bytes, 9]).subarray(1, 7)],
    ['/buffer', bytes.buffer],
  ]) {
    const response = await fetch(%q + path, { method: 'POST', body, headers: h });
    results.push(await response.text());
  }
  if (headers.has('Content-Type')) throw new Error('mutated caller headers');
  ctx.storage.set('results', results);
}`, server.URL)}, []string{"upload"})
	enableTestPlugin(t, mgr, "upload")
	if got := string(waitStorage(t, mgr, "upload", "results")); got != `["/form","/custom","/blob","/override","/typed","/buffer"]` {
		t.Fatalf("unexpected upload results: %s", got)
	}
}
