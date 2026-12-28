package service

import (
	"context"
	"lunabox/backend/appconf"
	"lunabox/backend/common/enums"
	"lunabox/backend/common/vo"
	"lunabox/backend/models"
	"lunabox/backend/utils/metadata"
	"testing"
)

type stubExternalSearchSource struct {
	source  enums.SourceType
	results []metadata.MetadataResult
	limit   int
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
func (s *stubExternalSearchSource) NormalizeID(input string) (string, bool) { return input, true }
func (s *stubExternalSearchSource) Link(string) string                      { return "" }
func (s *stubExternalSearchSource) FetchContext(context.Context, string, string) (metadata.MetadataResult, error) {
	return metadata.MetadataResult{}, nil
}
func (s *stubExternalSearchSource) SearchContext(_ context.Context, _ string, _ string, limit int) ([]metadata.MetadataResult, error) {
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
