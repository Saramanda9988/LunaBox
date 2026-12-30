package service

import (
	"context"
	"errors"
	"lunabox/backend/appconf"
	"lunabox/backend/common/enums"
	"lunabox/backend/common/vo"
	"lunabox/backend/models"
	"lunabox/backend/utils/metadata"
	"strings"
	"testing"
)

type stubExternalSearchSource struct {
	source        enums.SourceType
	results       []metadata.MetadataResult
	fetchByID     map[string]metadata.MetadataResult
	normalizeIDFn func(string) (string, bool)
	fetchCalls    []string
	searchCalls   []string
	limit         int
}

func (s *stubExternalSearchSource) FetchMetadata(string, string) (metadata.MetadataResult, error) {
	return metadata.MetadataResult{}, nil
}
func (s *stubExternalSearchSource) FetchMetadataByName(string, string) (metadata.MetadataResult, error) {
	return metadata.MetadataResult{}, nil
}
func (s *stubExternalSearchSource) FetchMetadataCandidatesByName(string, string) ([]metadata.MetadataResult, error) {
	return s.results, nil
}
func (s *stubExternalSearchSource) FetchMetadataBatch([]string, string) (map[string]metadata.MetadataResult, error) {
	return nil, nil
}
func (s *stubExternalSearchSource) Meta() metadata.ExternalSourceMeta {
	return metadata.ExternalSourceMeta{Source: s.source, PerSecond: 100}
}
func (s *stubExternalSearchSource) NormalizeID(input string) (string, bool) {
	if s.normalizeIDFn != nil {
		return s.normalizeIDFn(input)
	}
	return input, true
}
func (s *stubExternalSearchSource) Link(string) string { return "" }
func (s *stubExternalSearchSource) FetchContext(_ context.Context, id string, _ string) (metadata.MetadataResult, error) {
	s.fetchCalls = append(s.fetchCalls, id)
	if res, ok := s.fetchByID[id]; ok {
		return res, nil
	}
	return metadata.MetadataResult{}, errors.New("not found")
}
func (s *stubExternalSearchSource) SearchContext(_ context.Context, name string, _ string, limit int) ([]metadata.MetadataResult, error) {
	s.searchCalls = append(s.searchCalls, name)
	s.limit = limit
	return s.results, nil
}
func (s *stubExternalSearchSource) FetchBatchContext(context.Context, []string, string) (map[string]metadata.MetadataResult, error) {
	return nil, nil
}

func TestSearchMetadataListBySourceContextExternalPluginSource(t *testing.T) {
	src := enums.SourceType("plugin:demo/catalog")
	stub := &stubExternalSearchSource{
		source: src,
		results: []metadata.MetadataResult{
			{Game: models.Game{Name: "Alpha", SourceID: "a1", Company: "DevA", ReleaseDate: "2024-01-01"}},
			{Game: models.Game{Name: "Beta", SourceID: "b2", Company: "DevB", ReleaseDate: "2025-02-02"}},
		},
	}
	dispose := metadata.RegisterExternal(src, stub)
	t.Cleanup(dispose)

	gs := &GameService{ctx: context.Background(), config: &appconf.AppConfig{Language: "zh-CN"}}
	items, err := gs.SearchMetadataListBySourceContext(context.Background(), src, "Alpha", 20)
	if err != nil {
		t.Fatalf("SearchMetadataListBySourceContext failed: %v", err)
	}
	if stub.limit != 20 || len(items) != 2 {
		t.Fatalf("limit=%d items=%+v", stub.limit, items)
	}
	if items[0].Source != src || items[0].SourceID != "a1" || items[0].Name != "Alpha" || items[0].Full == nil || items[0].Full.Game.Name != "Alpha" {
		t.Fatalf("unexpected first item: %+v", items[0])
	}
	if _, err := gs.SearchMetadataListBySourceContext(context.Background(), enums.Local, "Alpha", 20); err == nil {
		t.Fatal("expected error for local source")
	}
	if _, err := gs.SearchMetadataListBySourceContext(context.Background(), src, "   ", 20); err == nil {
		t.Fatal("expected error for empty keyword")
	}

	// 首次并发搜索同时返回候选卡片和各源完整列表。
	gs.config.MetadataSources = []string{string(src)}
	combined, err := gs.FetchMetadataByNameWithListsContext(context.Background(), "Alpha")
	if err != nil {
		t.Fatalf("FetchMetadataByNameWithListsContext failed: %v", err)
	}
	if len(combined.Candidates) != 2 || len(combined.SourceLists[src]) != 2 {
		t.Fatalf("unexpected combined result: candidates=%d list=%d", len(combined.Candidates), len(combined.SourceLists[src]))
	}
}

func TestFetchImportMetadataSourceReturnsEverySameNameCandidate(t *testing.T) {
	source := metadataSearchSource{
		source: enums.VNDB,
		fetchCandidatesByName: func(string) ([]metadata.MetadataResult, error) {
			return []metadata.MetadataResult{
				{Game: models.Game{Name: "同名游戏", SourceID: "v1"}},
				{Game: models.Game{Name: "同名游戏", SourceID: "v2"}},
			}, nil
		},
	}

	matches, sourceErr := fetchImportMetadataSource(source, "同名游戏")
	if sourceErr != nil {
		t.Fatalf("unexpected source error: %v", sourceErr)
	}
	if len(matches) != 2 {
		t.Fatalf("expected two candidates, got %d", len(matches))
	}
	if matches[0].Game.SourceID != "v1" || matches[1].Game.SourceID != "v2" {
		t.Fatalf("unexpected candidate IDs: %q, %q", matches[0].Game.SourceID, matches[1].Game.SourceID)
	}
}

func TestNormalizedImportMetadataNameSimilarityIgnoresCaseAndSymbols(t *testing.T) {
	if score := normalizedImportMetadataNameSimilarity("SEQUEL blight", "sequel-blight!!"); score != 1 {
		t.Fatalf("expected exact normalized match, got %f", score)
	}
	if score := normalizedImportMetadataNameSimilarity("SEQUEL blight", "VenusBlood HOLLOW"); score >= importMetadataNameSimilarityThreshold {
		t.Fatalf("expected unrelated title below threshold, got %f", score)
	}
}

func TestSelectBestImportMetadataMatchUsesAliases(t *testing.T) {
	matches := []vo.GameMetadataFromWebVO{
		{
			Source: enums.Bangumi,
			Game: models.Game{
				Name:     "调零余波",
				Aliases:  []string{"SEQUEL blight"},
				SourceID: "bgm-1",
			},
		},
		{
			Source: enums.Bangumi,
			Game: models.Game{
				Name:     "VenusBlood HOLLOW",
				SourceID: "bgm-2",
			},
		},
	}

	selected, ok := selectBestImportMetadataMatch(matches, []string{"SEQUEL awake"}, importMetadataNameSimilarityThreshold)
	if ok {
		t.Fatalf("unexpected match for a materially different normalized title: %+v", selected.Game)
	}

	selected, ok = selectBestImportMetadataMatch(matches, []string{"SEQUEL-blight"}, importMetadataNameSimilarityThreshold)
	if !ok || selected.Game.SourceID != "bgm-1" {
		t.Fatalf("expected alias match bgm-1, got ok=%v game=%+v", ok, selected.Game)
	}
}

func TestAttachImportMetadataSourcesAddsEverySelectedProvider(t *testing.T) {
	matches := []vo.GameMetadataFromWebVO{
		{Source: enums.Bangumi, Game: models.Game{Name: "Game", SourceID: "101"}},
		{Source: enums.VNDB, Game: models.Game{Name: "Game", SourceID: "v202"}},
		{Source: enums.Steam, Game: models.Game{Name: "Game"}},
	}

	attached := attachImportMetadataSources(matches)
	for _, match := range attached {
		if len(match.Game.MetadataSources) != 2 {
			t.Fatalf("expected two valid metadata sources, got %+v", match.Game.MetadataSources)
		}
		if match.Game.MetadataSources[0].SourceType != enums.Bangumi || match.Game.MetadataSources[0].SourceID != "101" {
			t.Fatalf("unexpected first metadata source: %+v", match.Game.MetadataSources[0])
		}
		if match.Game.MetadataSources[1].SourceType != enums.VNDB || match.Game.MetadataSources[1].SourceID != "v202" {
			t.Fatalf("unexpected second metadata source: %+v", match.Game.MetadataSources[1])
		}
	}
}

func TestNormalizeMetadataRequestID(t *testing.T) {
	tests := []struct {
		source enums.SourceType
		input  string
		wantID string
		wantOK bool
	}{
		{enums.Bangumi, "160559", "160559", true},
		{enums.Bangumi, "https://bgm.tv/subject/160559", "160559", true},
		{enums.VNDB, "v14231", "v14231", true},
		{enums.VNDB, "V14231", "v14231", true},
		{enums.VNDB, "https://vndb.org/v14231", "v14231", true},
		{enums.VNDB, "14231", "", false},
		{enums.Ymgal, "ga15832", "ga15832", true},
		{enums.Ymgal, "https://www.ymgal.games/ga/15832", "ga15832", true},
		{enums.Ymgal, "15832", "15832", true},
		{enums.Steam, "1144400", "1144400", true},
		{enums.Steam, "https://store.steampowered.com/app/1144400/SenrenBanka/", "1144400", true},
		{enums.Steam, "steam://rungameid/620", "620", true},
		{enums.DLsite, "rj123456", "RJ123456", true},
		{enums.DLsite, "https://www.dlsite.com/maniax/work/=/product_id/RJ123456.html", "RJ123456", true},
		{enums.ErogameScape, "20400", "20400", true},
		{enums.ErogameScape, "https://erogamescape.org/~ap2/ero/toukei_kaiseki/game.php?game=20400", "20400", true},
		{enums.TouchGal, "aB3dE6gH", "aB3dE6gH", true},
		{enums.TouchGal, "https://www.touchgal.ink/aB3dE6gH", "aB3dE6gH", true},
		{enums.Hikarinagi, "9876", "9876", true},
		{enums.Hikarinagi, "https://www.hikarinagi.org/galgames/9876", "9876", true},
		{enums.Kungal, "42", "42", true},
		{enums.Kungal, "https://www.kungal.com/galgame/42", "42", true},
	}
	for _, tc := range tests {
		gotID, gotOK := normalizeMetadataRequestID(tc.source, tc.input)
		if gotID != tc.wantID || gotOK != tc.wantOK {
			t.Errorf("normalizeMetadataRequestID(%s, %q) = (%q, %v), want (%q, %v)",
				tc.source, tc.input, gotID, gotOK, tc.wantID, tc.wantOK)
		}
	}
}

func TestSearchAndFetchMetadataExternalPluginSourceModes(t *testing.T) {
	src := enums.SourceType("plugin:demo/strict-id")
	stub := &stubExternalSearchSource{
		source: src,
		normalizeIDFn: func(input string) (string, bool) {
			trimmed := strings.TrimSpace(strings.ToLower(input))
			if strings.HasPrefix(trimmed, "id-") && len(trimmed) > 3 {
				return trimmed, true
			}
			return "", false
		},
		fetchByID: map[string]metadata.MetadataResult{
			"id-42": {
				Game: models.Game{
					Name:        "Exact Game",
					Aliases:     []string{"Exact Alias"},
					SourceID:    "id-42",
					Company:     "Exact Studio",
					ReleaseDate: "2024-05-01",
				},
			},
		},
		results: []metadata.MetadataResult{
			{Game: models.Game{Name: "Name Match", SourceID: "id-99", Company: "Fallback Studio"}},
		},
	}
	dispose := metadata.RegisterExternal(src, stub)
	t.Cleanup(dispose)

	gs := &GameService{ctx: context.Background(), config: &appconf.AppConfig{Language: "zh-CN"}}

	// 按名称搜索始终走 SearchContext，即使输入形似 ID。
	items, err := gs.SearchMetadataListBySourceContext(context.Background(), src, "ID-42", 20)
	if err != nil {
		t.Fatalf("name search failed: %v", err)
	}
	if len(items) != 1 || items[0].SourceID != "id-99" || len(stub.fetchCalls) != 0 || len(stub.searchCalls) != 1 {
		t.Fatalf("unexpected name search state: items=%+v fetch=%v search=%v", items, stub.fetchCalls, stub.searchCalls)
	}

	// 按 ID 精确拉取走 FetchContext 并规范化 ID。
	meta, err := gs.FetchMetadataFromWebContext(context.Background(), vo.MetadataRequest{Source: src, ID: "ID-42"})
	if err != nil {
		t.Fatalf("ID fetch failed: %v", err)
	}
	if meta.Game.SourceID != "id-42" || meta.Game.Name != "Exact Game" || len(stub.fetchCalls) != 1 {
		t.Fatalf("unexpected ID fetch result: meta=%+v fetch=%v", meta, stub.fetchCalls)
	}
}
