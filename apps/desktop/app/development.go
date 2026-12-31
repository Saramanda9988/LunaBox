package app

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"image/png"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"lunabox/backend/plugin"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/pluginui"
)

// One local development session per desktop. Never expose its token in the
// ordinary CLI port file, which can live in a shared temporary directory.
type pluginDevelopment struct {
	app           *app
	persist       func(bool) error
	mu            sync.Mutex
	port          int
	local         *http.Server
	access        atomic.Pointer[devEndpoint]
	project       atomic.Pointer[string]
	session       string
	lang          string
	expiry        *time.Timer
	base, variant func()
}

type devEndpoint struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
	file  string
}

func (d *pluginDevelopment) bind(mux *http.ServeMux, port int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.port = port
	mux.Handle("/plugin-dev", d)
}

func (d *pluginDevelopment) Enabled() bool { return d.access.Load() != nil }
func (d *pluginDevelopment) PluginID() string {
	if id := d.project.Load(); id != nil {
		return *id
	}
	return ""
}

func (d *pluginDevelopment) SetEnabled(on bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	prev := d.Enabled()
	if on != prev {
		if err := d.setRuntimeEnabled(on); err != nil {
			return err
		}
	}
	if err := d.saveEnabled(on); err != nil {
		if on != prev {
			_ = d.setRuntimeEnabled(prev)
		}
		return err
	}
	return nil
}

// restoreFromConfig 在应用启动完成、IPC 就绪后按持久化设置恢复开发者模式运行态。
func (d *pluginDevelopment) restoreFromConfig() error {
	if d.app == nil || d.app.core == nil || d.app.core.Config == nil || !d.app.core.Config.PluginDeveloperMode {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.setRuntimeEnabled(true)
}

// close 在应用退出时清理本次运行的临时连接文件与本地监听，不修改持久化设置。
func (d *pluginDevelopment) close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.revoke()
	d.detach()
	if d.local != nil {
		d.local.Close()
		d.local = nil
	}
}

func (d *pluginDevelopment) setRuntimeEnabled(on bool) error {
	if on == d.Enabled() {
		return nil
	}
	if !on {
		d.revoke()
		d.detach()
		if d.local != nil {
			d.local.Close()
			d.local = nil
		}
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".lunabox")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	ep := &devEndpoint{Port: d.port, Token: rand.Text(), file: filepath.Join(dir, "plugin-dev.json")}
	// Isolated (go run / mygo dev) builds omit the regular CLI server.
	if ep.Port == 0 {
		if d.app == nil || !d.app.o.Dev {
			return fmt.Errorf("LunaBox IPC is unavailable")
		}
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
		ep.Port = ln.Addr().(*net.TCPAddr).Port
		d.local = &http.Server{Handler: d, ReadHeaderTimeout: 5 * time.Second}
		go d.local.Serve(ln)
	}
	err = publishEndpoint(ep)
	if err != nil {
		if d.local != nil {
			d.local.Close()
			d.local = nil
		}
		return err
	}
	d.access.Store(ep)
	return nil
}

func (d *pluginDevelopment) saveEnabled(on bool) error {
	if d.persist != nil {
		return d.persist(on)
	}
	if d.app == nil || d.app.core == nil || d.app.core.Services == nil || d.app.core.Services.Config == nil {
		return nil
	}
	configSvc := d.app.core.Services.Config
	cfg, err := configSvc.GetAppConfig()
	if err != nil {
		return err
	}
	if cfg.PluginDeveloperMode == on {
		return nil
	}
	cfg.PluginDeveloperMode = on
	return configSvc.UpdateAppConfig(cfg)
}

func publishEndpoint(ep *devEndpoint) error {
	f, err := os.CreateTemp(filepath.Dir(ep.file), "plugin-dev-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = json.NewEncoder(f).Encode(ep); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), ep.file)
}

func (d *pluginDevelopment) revoke() {
	if ep := d.access.Swap(nil); ep != nil {
		var current devEndpoint
		b, err := os.ReadFile(ep.file)
		if err == nil && json.Unmarshal(b, &current) == nil && ep.Token == current.Token {
			os.Remove(ep.file)
		}
	}
}

type devSettings struct {
	Route  string `json:"route"`
	State  string `json:"state"`
	Theme  string `json:"theme"`
	Lang   string `json:"lang"`
	Width  int    `json:"width,string"`
	Height int    `json:"height,string"`
}

type devRequest struct {
	Session  string
	Method   string
	Project  string
	Settings devSettings
	Params   pluginui.DevAction
}

func (d *pluginDevelopment) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ep := d.access.Load()
	if ep == nil || r.Method != "POST" || r.URL.Path != "/plugin-dev" || r.Header.Get("Origin") != "" ||
		r.Header.Get("Authorization") != "Bearer "+ep.Token {
		http.NotFound(w, r)
		return
	}
	var req devRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil || req.Session == "" {
		http.Error(w, "Invalid plugin request", 400)
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if ep != d.access.Load() {
		http.NotFound(w, r)
		return
	}
	result, err := d.execute(req)
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"result": result})
}

func (d *pluginDevelopment) renew() {
	if d.expiry != nil {
		d.expiry.Stop()
	}
	var timer *time.Timer
	timer = time.AfterFunc(30*time.Second, func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.expiry == timer && d.Enabled() {
			d.detach()
		}
	})
	d.expiry = timer
}

func (d *pluginDevelopment) detach() {
	if d.session == "" {
		return
	}
	d.expiry.Stop()
	d.expiry = nil
	if d.variant != nil {
		d.variant()
		d.variant = nil
	}
	if d.base != nil {
		d.base()
		d.base = nil
	}
	id := d.PluginID()
	d.project.Store(nil)
	d.session = ""
	d.lang = ""
	d.app.core.Services.Plugin.DetachDevelopment(id)
	d.app.ui.RefreshDevelopment()
}

func (d *pluginDevelopment) execute(req devRequest) (any, error) {
	manager := d.app.core.Services.Plugin
	if req.Method == "attach" {
		if err := req.Settings.validate(); err != nil {
			return nil, err
		}
		if d.session != "" {
			return nil, fmt.Errorf("another project is attached to this LunaBox window")
		}
		id, err := manager.AttachDevelopment(req.Project, req.Settings.Lang)
		if err != nil {
			return nil, err
		}
		d.project.Store(&id)
		d.session = req.Session
		d.lang = req.Settings.Lang
		d.renew()
		if req.Settings.Route == "" {
			for _, s := range manager.UI().Slots(plugin.SlotSidebarPage) {
				if s.PluginID == id {
					req.Settings.Route = env.PluginPagePath(id, s.ID)
					break
				}
			}
		}
		d.base, err = d.configure(req.Settings)
		if err != nil {
			d.detach()
			return nil, err
		}
		return id, nil
	}
	if req.Session != d.session {
		return nil, fmt.Errorf("preview ended or belongs to another project")
	}
	d.renew()
	switch req.Method {
	case "detach":
		d.detach()
		return true, nil
	case "status":
		for _, info := range manager.List() {
			if info.ID == d.PluginID() {
				return map[string]any{"status": info.Status, "error": info.LastError}, nil
			}
		}
		return nil, fmt.Errorf("plugin was removed")
	case "configure":
		if d.variant != nil {
			return nil, fmt.Errorf("a screenshot override is already active")
		}
		var err error
		d.variant, err = d.configure(req.Settings)
		return true, err
	case "restore":
		if d.variant != nil {
			d.variant()
			d.variant = nil
		}
		return true, nil
	}
	var result any
	var err error
	var win *mygo.Window
	mygo.RunOnMain(func() {
		win, result, err = d.app.ui.DevelopmentAction(d.PluginID(), req.Method, req.Params)
	})
	if err != nil || req.Method != "capture" {
		return result, err
	}
	if win == nil {
		return nil, fmt.Errorf("window is unavailable")
	}
	data, err := win.CapturePage()
	if err != nil {
		return nil, err
	}
	size, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return map[string]any{"png": data, "width": size.Width, "height": size.Height}, nil
}

func (s devSettings) validate() error {
	if !slices.Contains([]string{"", "system", "dark", "light"}, s.Theme) ||
		!slices.Contains([]string{"", "zh-CN", "zh-TW", "en-US", "ja-JP"}, s.Lang) ||
		(s.Width != 0 && (s.Width < 960 || s.Width > 8192)) || (s.Height != 0 && (s.Height < 600 || s.Height > 8192)) ||
		(s.Route != "" && s.Route[0] != '/') {
		return fmt.Errorf("invalid preview settings")
	}
	return nil
}

func (d *pluginDevelopment) configure(s devSettings) (func(), error) {
	if err := s.validate(); err != nil {
		return nil, err
	}
	id := d.PluginID()
	m := d.app.core.Services.Plugin
	var restore func()
	mygo.RunOnMain(func() { restore = d.app.ui.ConfigureDevelopment(s.Route, s.State, s.Theme, s.Lang, s.Width, s.Height) })
	old := d.lang
	undo := func() {
		if restore != nil {
			mygo.RunOnMain(restore)
		}
		if s.Lang != "" && s.Lang != old {
			d.lang = old
			_ = m.SetDevelopmentLanguage(id, old)
		}
	}
	if s.Lang != "" && s.Lang != old {
		d.lang = s.Lang
		if err := m.SetDevelopmentLanguage(id, s.Lang); err != nil {
			undo()
			return nil, err
		}
	}
	return undo, nil
}
