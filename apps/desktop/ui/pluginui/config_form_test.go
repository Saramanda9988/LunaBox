package pluginui

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/api"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

type configFormStub struct {
	api.PluginService
	values       map[string]any
	pickedFile   string
	pickedDir    string
	fileCalls    int
	dirCalls     int
	lastFilters  []plugin.ConfigFileFilter
	lastFilePath string
	lastDirPath  string
}

func (s *configFormStub) GetConfigValues(string) map[string]any {
	out := make(map[string]any, len(s.values))
	for k, v := range s.values {
		out[k] = v
	}
	return out
}

func (s *configFormStub) SetConfigValues(_ string, next map[string]any) error {
	if s.values == nil {
		s.values = make(map[string]any)
	}
	for k, v := range next {
		s.values[k] = v
	}
	return nil
}

func (s *configFormStub) OpenConfigFileDialog(_, currentPath string, filters []plugin.ConfigFileFilter) (string, error) {
	s.fileCalls++
	s.lastFilePath = currentPath
	s.lastFilters = filters
	return s.pickedFile, nil
}

func (s *configFormStub) OpenConfigDirectoryDialog(_, currentPath string) (string, error) {
	s.dirCalls++
	s.lastDirPath = currentPath
	return s.pickedDir, nil
}

func TestConfigFormFileAndDirectoryFields(t *testing.T) {
	t.Run("file field browse, type, and clear", func(t *testing.T) {
		stub := &configFormStub{
			values:     map[string]any{"exe": ""},
			pickedFile: "/opt/tool/app.exe",
		}
		e := &env.Env{Svc: &api.Services{Plugin: stub}}
		schema := &plugin.ConfigSchema{
			Fields: []plugin.ConfigFieldSchema{
				{
					Key:         "exe",
					Type:        "file",
					Label:       "Tool Binary",
					Placeholder: "Select binary",
					Filters:     []plugin.ConfigFileFilter{{Name: "Executables", Extensions: []string{"exe"}}},
				},
			},
		}

		th := theme.New(false, 1)
		tt := ui.NewTester(func(c *ui.Context) {
			RenderConfigSchemaForm(c, th, e, "demo", schema)
		}, 640, 320)
		tt.Frame()
		tt.Frame()

		// Browse button picks file and persists it.
		if err := tt.Click(locales.CommonSelect()); err != nil {
			t.Fatalf("click file browse: %v", err)
		}
		tt.Frame()
		if stub.fileCalls != 1 || stub.values["exe"] != "/opt/tool/app.exe" {
			t.Fatalf("file browse failed: calls=%d values=%#v", stub.fileCalls, stub.values)
		}
		if len(stub.lastFilters) != 1 || stub.lastFilters[0].Name != "Executables" {
			t.Fatalf("unexpected file filters: %+v", stub.lastFilters)
		}

		// Clear button appears when file path is non-empty and clears value.
		if err := tt.Click(locales.SettingsAppearanceClearBtn()); err != nil {
			t.Fatalf("click file clear: %v", err)
		}
		tt.Frame()
		if stub.values["exe"] != "" {
			t.Fatalf("expected cleared file value, got %#v", stub.values["exe"])
		}
	})

	t.Run("directory field browse and clear", func(t *testing.T) {
		stub := &configFormStub{
			values:    map[string]any{"dir": "/initial/dir"},
			pickedDir: "/opt/workspace",
		}
		e := &env.Env{Svc: &api.Services{Plugin: stub}}
		schema := &plugin.ConfigSchema{
			Fields: []plugin.ConfigFieldSchema{
				{
					Key:         "dir",
					Type:        "directory",
					Label:       "Output Folder",
					Placeholder: "Select folder",
				},
			},
		}

		th := theme.New(false, 1)
		tt := ui.NewTester(func(c *ui.Context) {
			RenderConfigSchemaForm(c, th, e, "demo", schema)
		}, 640, 320)
		tt.Frame()
		tt.Frame()

		if err := tt.Click(locales.CommonSelect()); err != nil {
			t.Fatalf("click dir browse: %v", err)
		}
		tt.Frame()
		if stub.dirCalls != 1 || stub.lastDirPath != "/initial/dir" || stub.values["dir"] != "/opt/workspace" {
			t.Fatalf("dir browse failed: calls=%d last=%q values=%#v", stub.dirCalls, stub.lastDirPath, stub.values)
		}

		if err := tt.Click(locales.SettingsAppearanceClearBtn()); err != nil {
			t.Fatalf("click dir clear: %v", err)
		}
		tt.Frame()
		if stub.values["dir"] != "" {
			t.Fatalf("expected cleared dir value, got %#v", stub.values["dir"])
		}
	})
}

func TestConfigFormTextareaColorAndMultiEnumFields(t *testing.T) {
	stub := &configFormStub{
		values: map[string]any{
			"notes":         "",
			"accent":        "#112233",
			"fallbackColor": "",
			"sources":       []any{"bangumi"},
		},
	}
	e := &env.Env{Svc: &api.Services{Plugin: stub}}
	schema := &plugin.ConfigSchema{
		Fields: []plugin.ConfigFieldSchema{
			{
				Key:         "notes",
				Type:        "textarea",
				Label:       "System Prompt",
				Placeholder: "Write prompt",
				Rows:        4,
			},
			{
				Key:     "accent",
				Type:    "color",
				Label:   "Accent Color",
				Presets: []string{"#ff0000", "#00ff00"},
			},
			{
				Key:   "fallbackColor",
				Type:  "color",
				Label: "Default Palette Color",
			},
			{
				Key:   "sources",
				Type:  "multi-enum",
				Label: "Metadata Sources",
				Options: []plugin.ConfigFieldOption{
					{Value: "bangumi", Label: "Bangumi"},
					{Value: "vndb", Label: "VNDB"},
					{Value: "steam", Label: "Steam"},
				},
			},
		},
	}

	th := theme.New(true, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		RenderConfigSchemaForm(c, th, e, "demo", schema)
	}, 720, 760)
	tt.Frame()
	tt.Frame()

	// Textarea typing persists value.
	r, ok := tt.Find("System Prompt")
	if !ok {
		t.Fatalf("missing textarea label in %q", tt.Texts())
	}
	tt.ClickAt(r.X+24, r.Y+r.H+24)
	tt.Frame()
	tt.Type("Hello world")
	tt.Frame()
	if stub.values["notes"] != "Hello world" {
		t.Fatalf("textarea value = %#v, want %q", stub.values["notes"], "Hello world")
	}

	// Clicking a custom color preset updates and persists hex value.
	if err := tt.Click("#00ff00"); err != nil {
		t.Fatalf("click color preset: %v", err)
	}
	tt.Frame()
	if stub.values["accent"] != "#00ff00" {
		t.Fatalf("color preset value = %#v, want #00ff00", stub.values["accent"])
	}

	// Clicking a default palette swatch when Presets is omitted persists that color.
	if err := tt.Click(defaultColorPresets[0]); err != nil {
		t.Fatalf("click default color preset: %v", err)
	}
	tt.Frame()
	if stub.values["fallbackColor"] != defaultColorPresets[0] {
		t.Fatalf("default palette value = %#v, want %q", stub.values["fallbackColor"], defaultColorPresets[0])
	}

	// Multi-enum: select VNDB -> ["bangumi", "vndb"], then unselect Bangumi -> ["vndb"].
	if err := tt.Click("VNDB"); err != nil {
		t.Fatalf("click VNDB chip: %v", err)
	}
	tt.Frame()
	if got, ok := stub.values["sources"].([]string); !ok || !reflect.DeepEqual(got, []string{"bangumi", "vndb"}) {
		t.Fatalf("multi-enum after add = %#v", stub.values["sources"])
	}

	if err := tt.Click("Bangumi"); err != nil {
		t.Fatalf("click Bangumi chip: %v", err)
	}
	tt.Frame()
	if got, ok := stub.values["sources"].([]string); !ok || !reflect.DeepEqual(got, []string{"vndb"}) {
		t.Fatalf("multi-enum after remove = %#v", stub.values["sources"])
	}
}
