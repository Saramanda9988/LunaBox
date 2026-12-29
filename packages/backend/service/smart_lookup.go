package service

import (
	"cmp"
	"context"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"lunabox/backend/common/enums"
	"lunabox/backend/common/vo"
	"lunabox/backend/service/gamehelper"
	"lunabox/backend/service/importer"
)

const (
	maxSearchTerms  = 4
	autoMatchScore  = 0.82
	earlyStopScore  = 0.90
	ambiguityMargin = 0.08
)

var (
	noise       = regexp.MustCompile(`(?i)kirikiri|unity player|scripting platform|script[ -]?engine|general interpreter|^avg\d+[/／]|rpg maker|ren'py|launcher|uninstall|注册表|汉化(?:补丁|v[0-9])|チェックツール|compression|^7z|^lz[0-9]+$|^汉化|游戏手册|汉化组|^siglus|^(?:game|setup|reg|china|start|main|application|cmvs\d*|nexas|cs2|ethornell|adam|7zsfx|longinus start exe|ゲームアプリケーション)$`)
	tail        = regexp.MustCompile(`(?i)\s*(?:for windows|[(（]english edition[)）]|v\d+(?:\.\d+)*|[-_ ](?:cn|chs|cht|jp|en)|《[^》]+》)\s*$`)
	kana        = regexp.MustCompile(`[ぁ-ヿ]`)
	bracket     = regexp.MustCompile(`[（(「『]([^()（）「」『』]+)[）)」』]`)
	configTitle = regexp.MustCompile(`(?m)^\s*define\s+config\.name\s*=\s*(?:_\()?"([^"\r\n]+)"`)
)

type clues struct {
	terms          []string
	company, steam string
	verified       string
	weak           map[string]bool
}

func (h *clues) add(t string, weak bool) {
	t = strings.Trim(tail.ReplaceAllString(strings.TrimSpace(t), ""), "「」『』［］ ")
	if len(t) > 240 || strings.ContainsAny(t, "\\/\n\r") || noise.MatchString(t) || utf8.RuneCountInString(normalizeImportMetadataName(t)) < 2 {
		return
	}
	for _, v := range h.terms {
		if strings.EqualFold(v, t) {
			return
		}
	}
	if len(h.terms) < 8 {
		h.terms = append(h.terms, t)
		h.weak[t] = weak
	}
}

func smallText(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || !st.Mode().IsRegular() {
		return ""
	}
	b, _ := io.ReadAll(io.LimitReader(f, 32768))
	return strings.TrimSpace(string(b))
}

func localClues(path string) clues {
	h := clues{weak: map[string]bool{}}
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".exe") {
		return h
	}
	if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() {
		return h
	}
	dir := filepath.Dir(path)
	exe := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	p, d, co := importer.ExecutableInfo(path)
	if !noise.MatchString(p) && !noise.MatchString(d) && co != "Microsoft Corporation" {
		h.company = co
	}
	for _, v := range []string{p, d} {
		if strings.Contains(v, "」") {
			v = strings.Split(v, "」")[0]
		}
		if strings.Contains(v, "（") && strings.Contains(v, "］") {
			h.add(strings.Split(v, "（")[0], true)
		}
		if !strings.Contains(v, "_") {
			h.add(v, false)
			if strings.EqualFold(v, exe) && slices.Contains(h.terms, v) {
				h.verified = v
			}
		}
	}
	for _, match := range bracket.FindAllStringSubmatch(filepath.Base(dir), -1) {
		if kana.MatchString(match[1]) {
			h.add(strings.Split(match[1], "～")[0], false)
		}
	}
	if m := configTitle.FindStringSubmatch(smallText(filepath.Join(dir, "game", "options.rpy"))); len(m) > 0 {
		for _, s := range strings.Split(m[1], "～")[1:] {
			h.add(s, true)
		}
		h.add(m[1], false)
	}
	// A localized launcher can sit beside the original executable. Only suggest
	// a unique Japanese title; never auto-bind based on a neighbour alone.
	if f, err := os.Open(dir); err == nil {
		files, _ := f.ReadDir(128)
		f.Close()
		other := ""
		for _, entry := range files {
			n := entry.Name()
			if entry.IsDir() || !strings.EqualFold(filepath.Ext(n), ".exe") || strings.EqualFold(n, filepath.Base(path)) || !kana.MatchString(n) || noise.MatchString(n) {
				continue
			}
			if other != "" {
				other = ""
				break
			}
			other = strings.TrimSuffix(n, filepath.Ext(n))
		}
		h.add(other, true)
	}
	folder := filepath.Base(dir)
	if !strings.Contains(folder, "_") {
		h.add(folder, false)
	}
	if !strings.Contains(exe, "_") || tail.MatchString(exe) {
		if t := tail.ReplaceAllString(exe, ""); !strings.Contains(t, "_") {
			h.add(exe, false)
		}
	}
	if id := smallText(filepath.Join(dir, "steam_appid.txt")); gamehelper.IsSteamAppID(id) {
		h.steam = id
	}
	return h
}

type rankedHit struct {
	item  vo.GameMetadataFromWebVO
	score float64
	weak  bool
	pass  int
}

func (h clues) rank(q string, item vo.GameMetadataFromWebVO) float64 {
	sim := importMetadataGameNameSimilarity([]string{q}, item.Game)
	a, b := normalizeImportMetadataName(h.company), normalizeImportMetadataName(item.Game.Company)
	if a != "" && b != "" {
		if strings.Contains(a, b) || strings.Contains(b, a) {
			sim += 0.24
		} else {
			sim -= 0.4
		}
	}
	for _, name := range importMetadataMatchNames(item) {
		if name == q {
			sim += 0.06
			break
		}
	}
	return sim
}

// A credible direct match takes precedence over a neighbouring executable.
func compareHits(a, b rankedHit) int {
	direct := func(h rankedHit) bool { return !h.weak && h.score >= autoMatchScore }
	if direct(a) != direct(b) {
		if direct(a) {
			return -1
		}
		return 1
	}
	return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.pass, b.pass), cmp.Compare(a.item.Source, b.item.Source), cmp.Compare(a.item.Game.SourceID, b.item.Game.SourceID))
}

type lookup func(string) (vo.BatchImportMetadataMatchResult, error)

// Keep each source/ID once. Only the winning pass may supply the automatic
// match and its provider strategy. Weak hits stay available for manual review.
func smartLookup(ctx context.Context, q string, h clues, pref enums.SourceType, fetch lookup) (vo.BatchImportMetadataMatchResult, error) {
	var passes []vo.BatchImportMetadataMatchResult
	hits := map[string]rankedHit{}
	queries := []string{strings.TrimSpace(q)}
	if h.weak == nil {
		h.weak = map[string]bool{}
	}
	h.add(q, false)
	for _, t := range h.terms {
		if len(queries) >= maxSearchTerms {
			break
		}
		if strings.EqualFold(queries[0], t) || strings.EqualFold(strings.ReplaceAll(t, "_", " "), queries[0]) {
			continue
		}
		queries = append(queries, t)
	}
	// A previous wrong match can reproduce itself exactly. Check a title
	// confirmed by both the executable name and VERSIONINFO before stopping.
	verify := h.verified != "" && !strings.EqualFold(queries[0], h.verified)
	if verify {
		queries = slices.DeleteFunc(queries, func(t string) bool { return strings.EqualFold(t, h.verified) })
		queries = slices.Insert(queries, 1, h.verified)
		queries = queries[:min(maxSearchTerms, len(queries))]
	}
	var failures []vo.BatchImportMetadataSourceError
	best := 0.0
	for i, t := range queries {
		if ctx.Err() != nil {
			return vo.BatchImportMetadataMatchResult{}, ctx.Err()
		}
		r, err := fetch(t)
		if ctx.Err() != nil {
			return r, ctx.Err()
		}
		if err != nil {
			if i == 0 {
				return r, err
			}
			break
		}
		passes = append(passes, r)
		failures = append(failures, r.SourceErrors...)
		weak := i > 0 && h.weak[t]
		pool := r.Candidates
		if len(pool) == 0 {
			pool = r.Matches
		}
		for _, x := range pool {
			if x.Game.SourceID == "" {
				continue
			}
			key := string(x.Source) + "/" + x.Game.SourceID
			score := h.rank(t, x)
			if verify && i == 1 && x.Game.Name == h.verified {
				score += 0.09
			}
			if i > 0 {
				score -= 0.015 * float64(i)
			}
			hit := rankedHit{x, score, weak, i}
			if old, ok := hits[key]; !ok || compareHits(hit, old) < 0 {
				hits[key] = hit
			}
			if !weak && (pref == "" || x.Source == pref) {
				best = max(best, score)
			}
		}
		confident := best >= earlyStopScore && (!verify || i > 0)
		failed := r.PreferredError != "" && !r.PreferredNoResult
		limited := r.PreferredRateLimited || slices.ContainsFunc(r.SourceErrors, func(e vo.BatchImportMetadataSourceError) bool { return e.RateLimited })
		if confident || failed || limited {
			break
		}
	}
	ranked := make([]rankedHit, 0, len(hits))
	for _, x := range hits {
		ranked = append(ranked, x)
	}
	slices.SortFunc(ranked, compareHits)
	result := passes[0]
	if len(ranked) > 0 {
		winner := ranked[0]
		if pref != "" {
			for _, x := range ranked {
				if x.item.Source == pref {
					winner = x
					break
				}
			}
		}
		result = passes[winner.pass]
		x := winner.item
		ambiguous := slices.ContainsFunc(ranked, func(y rankedHit) bool {
			return y.item.Source == x.Source && y.item.Game.SourceID != x.Game.SourceID && winner.score-y.score < ambiguityMargin
		})
		if winner.weak || winner.score < autoMatchScore || ambiguous || pref != "" && x.Source != pref {
			result.Composed = nil
			result.Matches = nil
			result.FieldSources = nil
		} else if pref != "" && !slices.ContainsFunc(result.Matches, func(m vo.GameMetadataFromWebVO) bool { return m.Source == pref && m.Game.SourceID == x.Game.SourceID }) {
			// The mapped IDs and composed fields belong to the previous base.
			result.Matches = attachImportMetadataSources([]vo.GameMetadataFromWebVO{x})
			result.Composed = &result.Matches[0]
			result.FieldSources = nil
		} else if pref == "" || result.Composed == nil || result.Composed.Game.SourceID != x.Game.SourceID {
			// Exclude conflicting source links while keeping manual candidates intact.
			if pref == "" {
				result.Matches = slices.DeleteFunc(slices.Clone(result.Matches), func(m vo.GameMetadataFromWebVO) bool {
					if m.Source == x.Source {
						return m.Game.SourceID != x.Game.SourceID
					}
					return h.rank(queries[winner.pass], m) < autoMatchScore
				})
				result.Matches = attachImportMetadataSources(result.Matches)
			}
			for _, match := range result.Matches {
				if match.Game.SourceID == x.Game.SourceID && match.Source == x.Source {
					x = match
					break
				}
			}
			result.Composed = &x
		}
	}
	result.SearchName = q
	result.SourceErrors = failures
	result.Candidates = nil
	alternatives := len(passes) > 1
	seen := map[enums.SourceType]bool{}
	for _, x := range ranked {
		if seen[x.item.Source] {
			alternatives = true
			break
		}
		seen[x.item.Source] = true
	}
	for _, x := range ranked {
		x.item.Alternative = alternatives
		result.Candidates = append(result.Candidates, x.item)
	}
	return result, nil
}

func (s *GameService) searchClues(ctx context.Context, path string) clues {
	h := localClues(path)
	if h.steam != "" && s != nil && s.isMetadataSourceEnabled(enums.Steam) && len(h.terms) < 2 && ctx.Err() == nil {
		if item, err := s.FetchMetadataFromWebContext(ctx, vo.MetadataRequest{Source: enums.Steam, ID: h.steam}); err == nil {
			h.add(item.Game.Name, false)
		}
	}
	return h
}

// Don't fan a weak query out to every provider on each retry.
func backupSources(sources []metadataSearchSource) []metadataSearchSource {
	if len(sources) < 2 {
		return sources
	}
	if v, ok := findMetadataSearchSource(sources, enums.VNDB); ok {
		return []metadataSearchSource{v}
	}
	return sources[:1]
}
