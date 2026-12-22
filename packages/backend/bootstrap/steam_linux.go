package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"lunabox/backend/applog"
	"lunabox/backend/utils/apputils"
	"lunabox/backend/utils/steamutils"
)

type steamHost struct {
	app   *App
	retry sync.Mutex
}

func (h *steamHost) flush() error {
	if !h.retry.TryLock() {
		return nil
	}
	defer h.retry.Unlock()
	return h.app.Services.Start.RetrySteamUploads(h.app.Services.CloudSync)
}

func (h *steamHost) handle(c net.Conn) {
	defer c.Close()
	d, e := json.NewDecoder(c), json.NewEncoder(c)
	reply := func(err error) bool {
		r := steamutils.SessionReply{}
		if err != nil {
			r.Error = err.Error()
			h.app.logger.Warning("Steam: " + r.Error)
		}
		return e.Encode(r) == nil && err == nil
	}
	var m steamutils.SessionMessage
	if err := d.Decode(&m); err != nil {
		return
	}
	if m.Op == "retry" {
		reply(h.flush())
		return
	}
	if m.Op != "prepare" {
		reply(errors.New("expected prepare"))
		return
	}
	s := h.app.Services
	game, err := s.Integration.ResolveSteamSession(m.Game, m.AppID, m.Executable)
	if err != nil || game == "" || steamutils.DesktopOwnsLaunch(game) {
		// Lookup is strictly before acquiring a session and touching any saves.
		// Missing/ambiguous identities must never stop Steam's original command.
		r := steamutils.SessionReply{Skip: true}
		if err != nil {
			r.Error = err.Error()
		} else if game == "" {
			r.Error = "Steam game not uniquely matched; skipping tracking"
		}
		if r.Error != "" {
			h.app.logger.Warning("Steam: " + r.Error)
		}
		_ = e.Encode(r)
		return
	}
	unlock, err := steamutils.ReserveWrappedLaunch(game)
	if err != nil {
		reply(err)
		return
	}
	defer func() {
		if unlock != nil {
			unlock()
		}
	}()
	target, err := s.Start.PrepareSteamSession(game)
	if err != nil {
		reply(err)
		return
	}
	if err := e.Encode(steamutils.SessionReply{Process: target}); err != nil {
		return
	}
	if err := d.Decode(&m); err != nil {
		return
	} // exec failed; no session to settle
	if m.Op != "started" || m.At.IsZero() {
		reply(errors.New("expected started"))
		return
	}
	started := time.Now() // Go's Linux monotonic clock excludes suspend.
	id, err := s.Session.CreatePendingSession(game, m.At)
	if !reply(err) {
		return
	}
	stop := make(chan struct{})
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		tick := time.NewTicker(15 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				if err := s.Session.SteamHeartbeat(id, int(time.Since(started)/time.Second)); err != nil {
					h.app.logger.Warning(err.Error())
				}
			}
		}
	}()
	err = d.Decode(&m)
	close(stop)
	<-stopped
	if err != nil || m.Op != "finished" {
		h.app.logger.Warning("Steam wrapper disconnected before game exit: " + game)
		return
	}
	err = s.Start.FinishSteamSession(game, id, m.Seconds)
	unlock()
	unlock = nil // A slow or offline upload must not block a relaunch.
	reply(err)   // The exact local snapshot is durable; Steam can exit now.
	if err := h.flush(); err != nil {
		h.app.logger.Warning("Steam sync deferred: " + err.Error())
	}
}

// Serve the same protocol in the process that owns the database when the GUI
// is already open. User runtime directories are private and the socket is 0600.
func (a *App) serveDesktopSteamSessions() {
	path := steamutils.WrapSocket()
	if path == "" || apputils.IsPortableMode() {
		return
	}
	path += ".gui"
	if c, err := net.Dial("unix", path); err == nil {
		c.Close()
		return
	}
	_ = os.Remove(path) // stale socket after an unclean GUI exit
	l, err := net.Listen("unix", path)
	if err != nil {
		a.logger.Warning(err.Error())
		return
	}
	if err := os.Chmod(path, 0600); err != nil {
		l.Close()
		return
	}
	h := &steamHost{app: a}
	var wg sync.WaitGroup
	acceptDone := make(chan struct{})
	go func() {
		defer close(acceptDone)
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			wg.Add(1)
			go func() { defer wg.Done(); h.handle(c) }()
		}
	}()
	a.OnShutdown("finish Steam sessions", func() { l.Close(); <-acceptDone; wg.Wait() })
}

// RunSteamHost is socket-activated by systemd --user, outside Steam's runtime
// and process group. The manager owns the listening socket across idle exits.
func RunSteamHost() error {
	// StandardInput=socket survives the outer AppImage launcher forking.
	listener, err := net.FileListener(os.Stdin)
	if err != nil {
		return err
	}
	defer listener.Close()
	l, ok := listener.(*net.UnixListener)
	if !ok {
		return errors.New("expected Unix socket")
	}
	logger, err := NewLogger()
	if err != nil {
		return err
	}
	applog.SetLogger(logger)
	a := New(Options{Logger: logger, Isolated: true})
	defer a.Shutdown()
	// Accept the activating request first so startup errors reach Steam instead
	// of leaving an unread connection queued through systemd's restart limit.
	first, err := l.Accept()
	if err != nil {
		return err
	}
	defer first.Close()
	reject := func(err error) error {
		_ = json.NewEncoder(first).Encode(steamutils.SessionReply{Skip: true, Error: err.Error()})
		return err
	}
	if err := a.Open(context.Background()); err != nil {
		return reject(err)
	}
	if err := a.Services.Session.CleanupUnfinishedSessions(); err != nil {
		return reject(err)
	}
	h := &steamHost{app: a}
	var active atomic.Int32
	serve := func(c net.Conn) { active.Add(1); go func() { defer active.Add(-1); h.handle(c) }() }
	serve(first)
	for {
		l.SetDeadline(time.Now().Add(2 * time.Second))
		c, err := l.Accept()
		if e, ok := err.(net.Error); ok && e.Timeout() {
			if active.Load() == 0 {
				return nil
			}
			continue
		}
		if err != nil {
			return err
		}
		serve(c)
	}
}
