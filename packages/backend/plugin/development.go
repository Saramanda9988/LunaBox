package plugin

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// AttachDevelopment loads a CLI project for this session only. Reuse a manually
// registered directory, but never replace another plugin or disable it on attach.
func (m *Manager) AttachDevelopment(dir, lang string) (string, error) {
	if !m.Started() || !filepath.IsAbs(dir) {
		return "", fmt.Errorf("wait for startup and specify an absolute plugin directory")
	}
	manifest, err := LoadManifest(dir)
	if err != nil {
		return "", err
	}
	if err := manifest.Validate(m.hostVersion); err != nil {
		return "", err
	}
	id := manifest.ID
	m.mu.Lock()
	if existing := m.plugins[id]; existing != nil {
		old, dev, enabled := existing.dir, existing.isDev, existing.enabled
		m.mu.Unlock()
		a, errA := os.Stat(dir)
		b, errB := os.Stat(old)
		if !dev || errA != nil || errB != nil || !os.SameFile(a, b) {
			return "", fmt.Errorf("plugin %s is registered from a different location", id)
		}
		if !enabled {
			return "", fmt.Errorf("enable %s in LunaBox first", id)
		}
		if err := m.SetDevelopmentLanguage(id, lang); err != nil {
			m.DetachDevelopment(id)
			return "", err
		}
		return id, nil
	}
	m.plugins[id] = &managedPlugin{
		id: id, dir: dir, dataDir: filepath.Join(m.PluginsDataDir(), id), manifest: manifest,
		isDev: true, temporary: true, devLang: lang, enabled: true, status: StatusDiscovered,
	}
	m.order = append(m.order, id)
	m.mu.Unlock()
	if err := m.loadPlugin(id); err != nil {
		m.DetachDevelopment(id)
		return "", err
	}
	m.notifyDevDirs()
	return id, nil
}

func (m *Manager) DetachDevelopment(id string) {
	m.reloadMu.Lock()
	defer m.reloadMu.Unlock()
	m.mu.Lock()
	mp := m.plugins[id]
	if mp == nil || !mp.temporary {
		reset := mp != nil && mp.devLang != ""
		if reset {
			mp.devLang = ""
		}
		m.mu.Unlock()
		if reset {
			_ = m.reload(id)
		}
		return
	}
	m.mu.Unlock()
	m.unloadPlugin(id)
	m.mu.Lock()
	if m.plugins[id] == mp {
		delete(m.plugins, id)
		m.order = slices.DeleteFunc(m.order, func(item string) bool { return item == id })
	}
	m.mu.Unlock()
	m.notifyDevDirs()
	m.notifyState()
}

// A preview language belongs only to the attached runtime, never the saved config.
func (p *Plugin) language() string {
	if p.devLang != "" {
		return p.devLang
	}
	return p.manager.currentLanguage()
}

func (m *Manager) SetDevelopmentLanguage(id, lang string) error {
	m.reloadMu.Lock()
	defer m.reloadMu.Unlock()
	m.mu.Lock()
	mp := m.plugins[id]
	if mp == nil || !mp.isDev {
		m.mu.Unlock()
		return fmt.Errorf("plugin %s is not registered for development", id)
	}
	mp.devLang = lang
	m.mu.Unlock()
	return m.reload(id)
}
