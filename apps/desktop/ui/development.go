package ui

import (
	"strings"

	"github.com/egoist/mygo"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/pluginui"
)

func (a *App) DevelopmentAction(id, method string, action pluginui.DevAction) (*mygo.Window, any, error) {
	return a.plugins.DevelopmentAction(id, method, action)
}

func (a *App) RefreshDevelopment() { a.env.Win.Invalidate() }

// ConfigureDevelopment changes only the running view. Restore the previous
// settings on detach, leaving user navigation after the preview intact.
func (a *App) ConfigureDevelopment(route, state, theme, lang string, width, height int) func() {
	w := a.env.Win
	oldTheme, oldLang := mygo.Theme.Source(), mygo.App.Locale()
	oldRoute, oldTab := a.router.Location(), a.detail.Tab()
	sidebarOpen := a.sidebar.Open
	bounds, maximized := w.Bounds(), w.IsMaximized()
	resize := width != 0 || height != 0
	if resize {
		if maximized {
			w.Unmaximize()
		}
		if width == 0 {
			width = bounds.Width
		}
		if height == 0 {
			height = bounds.Height
		}
		w.SetSize(width, height)
	}
	if theme != "" {
		env.ApplyTheme(theme)
	}
	if lang != "" {
		env.ApplyLanguage(lang)
	}
	if route != "" && route != oldRoute {
		a.router.Replace(route)
	}
	if state != "" {
		a.SetDebugState(state)
	}
	w.Invalidate()
	return func() {
		if theme != "" {
			mygo.Theme.SetSource(oldTheme)
		}
		if lang != "" {
			env.ApplyLanguage(oldLang)
		}
		switch {
		case strings.HasPrefix(state, "tab:"):
			a.detail.SetTab(oldTab)
		case strings.HasPrefix(state, "settings:"):
			a.settings.SetDebugState("")
		case state == "collapsed":
			a.sidebar.SetOpen(sidebarOpen)
		case state == "picker":
			a.home.SetDebugState("")
		}
		if route != "" && a.router.Location() == route && route != oldRoute {
			a.router.Replace(oldRoute)
		}
		if resize {
			w.SetBounds(bounds)
			if maximized {
				w.Maximize()
			}
		}
		w.Invalidate()
	}
}
