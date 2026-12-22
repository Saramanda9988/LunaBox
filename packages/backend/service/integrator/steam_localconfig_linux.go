package integrator

import (
	"fmt"
	"sort"
	"strings"

	"lunabox/backend/models"
)

// Keep byte ranges: serializing localconfig.vdf as a map loses comments,
// casing and duplicate keys from unrelated parts of Steam's user profile.
type localField struct {
	start, end int                    // scalar token including quotes, or the opening/closing braces
	children   map[string]*localField // nil for a scalar; nil map value for a duplicate key
}

type localParser struct {
	text string
	pos  int
}

func (p *localParser) token() (string, int, error) {
	for p.pos < len(p.text) {
		start := p.pos
		switch p.text[start] {
		case ' ', '\r', '\t', '\n':
			p.pos++
			continue
		case '{', '}':
			p.pos++
			return p.text[start:p.pos], start, nil
		case '"':
			p.pos++
			for p.pos < len(p.text) {
				ch := p.text[p.pos]
				p.pos++
				if ch == '"' {
					return p.text[start:p.pos], start, nil
				}
				if ch == '\\' {
					p.pos++
				}
			}
			return "", start, fmt.Errorf("unterminated Steam config string at %d", start)
		}
		if strings.HasPrefix(p.text[start:], "//") {
			for p.pos < len(p.text) && p.text[p.pos] != '\n' {
				p.pos++
			}
			continue
		}
		for p.pos < len(p.text) && !strings.ContainsRune(" \t\r\n{}\"", rune(p.text[p.pos])) {
			p.pos++
		}
		return p.text[start:p.pos], start, nil
	}
	return "", p.pos, nil
}

var unescapeLocalString = strings.NewReplacer(`\\`, `\`, `\"`, `"`)

func localString(token string) string {
	if strings.HasPrefix(token, `"`) {
		return unescapeLocalString.Replace(token[1 : len(token)-1])
	}
	return token
}

func (p *localParser) object(start, depth int) (*localField, error) {
	if depth > 128 {
		return nil, fmt.Errorf("Steam config nesting too deep")
	}
	obj := &localField{start: start, children: map[string]*localField{}}
	for {
		key, pos, err := p.token()
		if err != nil {
			return nil, err
		}
		if (depth == 0 && key == "") || (depth > 0 && key == "}") {
			obj.end = pos
			return obj, nil
		}
		if key == "" || key == "{" || key == "}" {
			return nil, fmt.Errorf("invalid Steam config key at %d", pos)
		}
		value, pos, err := p.token()
		if err != nil {
			return nil, err
		}
		field := &localField{start: pos, end: p.pos}
		switch value {
		case "", "}":
			return nil, fmt.Errorf("missing Steam config value at %d", pos)
		case "{":
			field, err = p.object(pos, depth+1)
			if err != nil {
				return nil, err
			}
		}
		name := strings.ToLower(localString(key))
		if _, exists := obj.children[name]; exists {
			field = nil
		}
		obj.children[name] = field
	}
}

type configEdit struct {
	start, end int
	text       string
}

// Preserve the original VDF bytes on either side of the replacement. Re-escaping
// the whole value could change a player's literal backslashes (e.g. Wine paths).
func editLaunchValue(raw, old, next string) string {
	if !strings.HasPrefix(raw, `"`) {
		return `"` + escapeSteamVDFString(next) + `"`
	}
	left := 0
	for left < len(old) && left < len(next) && old[left] == next[left] {
		left++
	}
	right := 0
	for right < len(old)-left && right < len(next)-left && old[len(old)-1-right] == next[len(next)-1-right] {
		right++
	}
	offset := func(n int) int {
		pos := 1
		for range n {
			if raw[pos] == '\\' && (raw[pos+1] == '"' || raw[pos+1] == '\\') {
				pos++
			}
			pos++
		}
		return pos
	}
	return raw[:offset(left)] + escapeSteamVDFString(next[left:len(next)-right]) + raw[offset(len(old)-right):]
}

// editNativeTiming updates only Software/Valve/Steam/apps/<appid>/LaunchOptions.
// All offsets refer to the initial snapshot, even when adding several new app IDs.
func editNativeTiming(text, cli string, targets []timingTarget, result *SteamTimingResult, protected map[string]bool) (string, []string, error) {
	p := localParser{text: text, pos: len(text) - len(strings.TrimPrefix(text, "\ufeff"))}
	root, err := p.object(0, 0)
	if err != nil {
		return "", nil, err
	}
	path := []string{"UserLocalConfigStore", "Software", "Valve", "Steam", "apps"}
	apps := root
	missing := len(path)
	for i, key := range path {
		child, exists := apps.children[strings.ToLower(key)]
		if !exists && i > 0 {
			missing = i
			break
		}
		if child == nil || child.children == nil {
			return "", nil, fmt.Errorf("invalid or ambiguous Steam config section: %s", key)
		}
		apps = child
	}
	var edits []configEdit
	var names []string
	var newApps strings.Builder
	// On reimport, clean orphans too. Ambiguous, uninstalled and other-user
	// associations are protected even when they weren't eligible for an update.
	if protected != nil && missing == len(path) {
		for id, app := range apps.children {
			if protected[id] || app == nil || id == "" || steamCompatibilityNativeAppID(id) != id {
				continue
			}
			if field := app.children["launchoptions"]; field == nil || field.children != nil {
				continue
			}
			targets = append(targets, timingTarget{appID: id, game: models.Game{Name: id}, rebuild: true, remove: true})
		}
	}
	for _, target := range targets {
		app, exists := apps.children[target.appID]
		exists = exists && missing == len(path)
		if exists && (app == nil || app.children == nil) {
			result.fail(target.game, "ambiguous Steam app entry")
			continue
		}
		var field *localField
		var old string
		if exists {
			var found bool
			field, found = app.children["launchoptions"]
			if found && (field == nil || field.children != nil) {
				result.fail(target.game, "invalid LaunchOptions")
				continue
			}
			if found {
				old = localString(text[field.start:field.end])
			}
		}
		next, change := target.options(cli, old, result)
		if !change {
			continue
		}
		quoted := `"` + escapeSteamVDFString(next) + `"`
		switch {
		case field != nil:
			edits = append(edits, configEdit{field.start, field.end, editLaunchValue(text[field.start:field.end], old, next)})
		case exists:
			edits = append(edits, configEdit{app.start + 1, app.start + 1, "\n\t\t\t\t\t\t\"LaunchOptions\"\t\t" + quoted + "\n"})
		default:
			fmt.Fprintf(&newApps, "\n\t\t\t\t\t\"%s\"\n\t\t\t\t\t{\n\t\t\t\t\t\t\"LaunchOptions\"\t\t%s\n\t\t\t\t\t}\n", target.appID, quoted)
		}
		names = append(names, target.game.Name)
	}
	if newApps.Len() > 0 {
		insert := newApps.String()
		for i := len(path) - 1; i >= missing; i-- {
			insert = "\n\"" + path[i] + "\"\n{" + insert + "}\n"
		}
		edits = append(edits, configEdit{apps.start + 1, apps.start + 1, insert})
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].start < edits[j].start })
	var b strings.Builder
	offset := 0
	for _, e := range edits {
		b.WriteString(text[offset:e.start])
		b.WriteString(e.text)
		offset = e.end
	}
	b.WriteString(text[offset:])
	return b.String(), names, nil
}
