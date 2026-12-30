package service

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"lunabox/backend/common/enums"
	"lunabox/backend/common/vo"
	"lunabox/backend/models"
	"lunabox/backend/utils/metadata"
)

func TestSmartLookupTieredPerSource(t *testing.T) {
	type hit = vo.GameMetadataFromWebVO
	candidate := func(src enums.SourceType, name, id string) hit {
		return hit{Source: src, Game: models.Game{Name: name, SourceID: id}}
	}
	withCompany := func(src enums.SourceType, name, id, co string) hit {
		x := candidate(src, name, id)
		x.Game.Company = co
		return x
	}

	t.Run("stage1_fast_path_skips_clues_and_fallback", func(t *testing.T) {
		clueReads := 0
		lazy := &lazyClues{load: func() clues {
			clueReads++
			return clues{terms: []string{"Fallback"}, company: "Studio"}
		}}
		calls := 0
		out := resolveSource(t.Context(), enums.VNDB, "Sky", lazy, sourceLookupOptions{allowFallback: true}, func(q string) sourceFetchResult {
			calls++
			return sourceFetchResult{matches: []hit{withCompany(enums.VNDB, "Sky", "v1", "Other")}}
		})
		if calls != 1 || clueReads != 0 || out.best == nil || out.best.Game.SourceID != "v1" {
			t.Fatalf("expected stage1 fast path: calls=%d clueReads=%d out=%+v", calls, clueReads, out)
		}
	})

	t.Run("stage1_prefix_subtitle_tolerance", func(t *testing.T) {
		calls := 0
		lazy := newStaticClues(clues{terms: []string{"Other"}, company: "VISUAL ARTS"})
		out := resolveSource(t.Context(), enums.VNDB, "CLANNAD", lazy, sourceLookupOptions{allowFallback: true}, func(q string) sourceFetchResult {
			calls++
			return sourceFetchResult{matches: []hit{withCompany(enums.VNDB, "CLANNAD FULL VOICE", "v4", "Key")}}
		})
		if calls != 1 || out.best == nil || out.best.Game.SourceID != "v4" {
			t.Fatalf("prefix subtitle should match in stage1 without company penalty: calls=%d out=%+v", calls, out)
		}
	})

	t.Run("cross_language_company_does_not_penalize_exact_title", func(t *testing.T) {
		calls := 0
		lazy := newStaticClues(clues{company: "Frontwing", terms: []string{"Other"}})
		out := resolveSource(t.Context(), enums.Bangumi, "KANADE", lazy, sourceLookupOptions{allowFallback: true}, func(q string) sourceFetchResult {
			calls++
			return sourceFetchResult{matches: []hit{withCompany(enums.Bangumi, "KANADE", "5001", "フロントウイング")}}
		})
		if calls != 1 || out.best == nil || out.best.Game.SourceID != "5001" {
			t.Fatalf("cross-language company should not penalize exact match: calls=%d out=%+v", calls, out)
		}
	})

	t.Run("stage2_zero_network_company_disambiguation", func(t *testing.T) {
		calls := 0
		purple := withCompany(enums.VNDB, "KANADE", "v2002", "Purple software")
		frontwing := withCompany(enums.VNDB, "KANADE", "v2025", "Frontwing")
		lazy := newStaticClues(clues{company: "Frontwing", terms: []string{"Backup"}})
		out := resolveSource(t.Context(), enums.VNDB, "KANADE", lazy, sourceLookupOptions{allowFallback: true}, func(q string) sourceFetchResult {
			calls++
			return sourceFetchResult{matches: []hit{purple, frontwing}}
		})
		if calls != 1 || !out.disambiguated || out.best == nil || out.best.Game.SourceID != "v2025" {
			t.Fatalf("expected stage2 zero-network disambiguation: calls=%d out=%+v", calls, out)
		}
		if ic := out.interactiveCandidates(); len(ic) != 1 || ic[0].Game.SourceID != "v2025" {
			t.Fatalf("interactive candidates should narrow to disambiguated winner, got %+v", ic)
		}
	})

	t.Run("unresolved_homonyms_stay_manual", func(t *testing.T) {
		lazy := newStaticClues(clues{company: "Frontwing"})
		out := resolveSource(t.Context(), enums.VNDB, "KANADE", lazy, sourceLookupOptions{allowFallback: true}, func(q string) sourceFetchResult {
			return sourceFetchResult{matches: []hit{
				withCompany(enums.VNDB, "KANADE", "v2002", "パープルソフトウェア"),
				withCompany(enums.VNDB, "KANADE", "v2025", "フロントウイング"),
			}}
		})
		if !out.ambiguous || out.best != nil || len(out.candidates) != 2 {
			t.Fatalf("unresolved homonyms should stay manual: %+v", out)
		}
		if len(out.interactiveCandidates()) != 2 {
			t.Fatalf("interactive mode should keep both tied homonyms for user removal")
		}
	})

	t.Run("stage3_fallback_bounded_and_early_stops", func(t *testing.T) {
		var calls []string
		other := candidate(enums.VNDB, "Music Collection", "v1")
		right := candidate(enums.VNDB, "Night Sky", "v2")
		lazy := newStaticClues(clues{terms: []string{"Night Sky", "Third", "Fourth"}})
		out := resolveSource(t.Context(), enums.VNDB, "Star", lazy, sourceLookupOptions{allowFallback: true}, func(q string) sourceFetchResult {
			calls = append(calls, q)
			if q == "Star" {
				return sourceFetchResult{matches: []hit{other}}
			}
			return sourceFetchResult{matches: []hit{other, right}}
		})
		if !slices.Equal(calls, []string{"Star", "Night Sky"}) || !out.fallbackWon || out.best == nil || out.best.Game.SourceID != "v2" {
			t.Fatalf("unexpected fallback behavior: calls=%v out=%+v", calls, out)
		}
	})

	t.Run("stage3_max_two_fallback_terms_and_cancellable", func(t *testing.T) {
		lazy := newStaticClues(clues{terms: []string{"a1", "b2", "c3", "d4"}})
		calls := 0
		resolveSource(t.Context(), enums.VNDB, "x", lazy, sourceLookupOptions{allowFallback: true}, func(string) sourceFetchResult {
			calls++
			return sourceFetchResult{}
		})
		if calls != 1+maxFallbackSearchTerms {
			t.Fatalf("calls = %d, want %d", calls, 1+maxFallbackSearchTerms)
		}

		ctx, cancel := context.WithCancel(t.Context())
		calls = 0
		resolveSource(ctx, enums.VNDB, "x", lazy, sourceLookupOptions{allowFallback: true}, func(string) sourceFetchResult {
			calls++
			cancel()
			return sourceFetchResult{}
		})
		if calls != 1 || ctx.Err() != context.Canceled {
			t.Fatalf("cancel should stop immediately: calls=%d err=%v", calls, ctx.Err())
		}
	})

	t.Run("rate_limit_stops_fallback", func(t *testing.T) {
		calls := 0
		lazy := newStaticClues(clues{terms: []string{"Other"}})
		out := resolveSource(t.Context(), enums.VNDB, "Sky", lazy, sourceLookupOptions{allowFallback: true}, func(string) sourceFetchResult {
			calls++
			return sourceFetchResult{sourceErr: &vo.BatchImportMetadataSourceError{Source: enums.VNDB, RateLimited: true, Error: "429"}}
		})
		if calls != 1 || !out.rateLimited || out.sourceErr == nil {
			t.Fatalf("rate limit should stop fallback: calls=%d out=%+v", calls, out)
		}
	})

	t.Run("weak_clue_only_hint_and_never_causes_ambiguity", func(t *testing.T) {
		// 只有弱线索命中时：保留候选供手动选，不自动绑定。
		lazyWeak := newStaticClues(clues{terms: []string{"Other"}, weak: map[string]bool{"Other": true}})
		out := resolveSource(t.Context(), enums.VNDB, "Something", lazyWeak, sourceLookupOptions{allowFallback: true}, func(q string) sourceFetchResult {
			if q == "Other" {
				return sourceFetchResult{matches: []hit{candidate(enums.VNDB, "Other", "v9")}}
			}
			return sourceFetchResult{}
		})
		if out.best != nil || len(out.candidates) != 1 {
			t.Fatalf("weak clue must not auto-bind: %+v", out)
		}

		// 弱线索和强线索同分时：弱线索不得把强命中判成歧义。
		lazyMixed := newStaticClues(clues{terms: []string{"Real", "Neighbor"}, weak: map[string]bool{"Neighbor": true}})
		out2 := resolveSource(t.Context(), enums.VNDB, "Unknown", lazyMixed, sourceLookupOptions{allowFallback: true}, func(q string) sourceFetchResult {
			if q == "Unknown" {
				return sourceFetchResult{}
			}
			return sourceFetchResult{matches: []hit{candidate(enums.VNDB, q, "v-"+q)}}
		})
		if out2.best == nil || out2.best.Game.Name != "Real" || out2.ambiguous {
			t.Fatalf("strong clue should win cleanly over weak clue: %+v", out2)
		}
	})

	t.Run("steam_appid_direct_lookup_in_stage3", func(t *testing.T) {
		steamCalls := 0
		nameCalls := 0
		lazy := newStaticClues(clues{steam: "1144400", terms: []string{"Fallback"}})
		out := resolveSource(t.Context(), enums.Steam, "abbrev", lazy, sourceLookupOptions{
			allowFallback: true,
			fetchSteamByID: func(appID string) (hit, bool) {
				steamCalls++
				return candidate(enums.Steam, "Steam Game", appID), true
			},
		}, func(q string) sourceFetchResult {
			nameCalls++
			return sourceFetchResult{}
		})
		if steamCalls != 1 || nameCalls != 1 || out.best == nil || out.best.Game.SourceID != "1144400" {
			t.Fatalf("steam appid should resolve directly: steamCalls=%d nameCalls=%d out=%+v", steamCalls, nameCalls, out)
		}
	})

	t.Run("authoritative_preferred_source_preserves_unambiguous_pass0_when_fallback_empty", func(t *testing.T) {
		lazy := newStaticClues(clues{terms: []string{"Backup"}})
		out := resolveSource(t.Context(), enums.VNDB, "千恋万花", lazy, sourceLookupOptions{
			authoritative: true,
			allowFallback: true,
		}, func(q string) sourceFetchResult {
			if q == "千恋万花" {
				return sourceFetchResult{matches: []hit{candidate(enums.VNDB, "Senren * Banka", "v19073")}}
			}
			return sourceFetchResult{}
		})
		if out.best == nil || out.best.Game.SourceID != "v19073" {
			t.Fatalf("authoritative preferred source should keep unambiguous pass0 hit: %+v", out)
		}
	})

	t.Run("interactive_verify_old_wrong_title_vs_exe_title", func(t *testing.T) {
		var calls []string
		lazy := newStaticClues(clues{terms: []string{"Other", "SKY"}, verified: "SKY"})
		out := resolveSource(t.Context(), enums.VNDB, "Old Sky", lazy, sourceLookupOptions{
			allowVerify:   true,
			allowFallback: true,
		}, func(q string) sourceFetchResult {
			calls = append(calls, q)
			if q == "SKY" {
				return sourceFetchResult{matches: []hit{candidate(enums.VNDB, "SKY", "v2"), candidate(enums.VNDB, "Old Sky", "v1")}}
			}
			return sourceFetchResult{matches: []hit{candidate(enums.VNDB, "Old Sky", "v1")}}
		})
		if !slices.Equal(calls, []string{"Old Sky", "SKY"}) || out.best == nil || out.best.Game.SourceID != "v2" {
			t.Fatalf("interactive verify should prioritize verified exe title: calls=%v out=%+v", calls, out)
		}
	})

	t.Run("interactive_fast_path_gate_skips_fallback_for_missed_sources", func(t *testing.T) {
		sources := []metadataSearchSource{{source: enums.Bangumi}, {source: enums.VNDB}, {source: enums.Steam}}
		lazy := newStaticClues(clues{terms: []string{"Senren * Banka", "sora"}})
		callsBySource := map[enums.SourceType][]string{}
		var mu sync.Mutex
		outcomes, err := resolveSourcesInteractive(t.Context(), sources, "千恋万花", lazy, nil, func(src metadataSearchSource, q string) sourceFetchResult {
			mu.Lock()
			callsBySource[src.source] = append(callsBySource[src.source], q)
			mu.Unlock()
			if src.source == enums.Bangumi && q == "千恋万花" {
				return sourceFetchResult{matches: []hit{candidate(enums.Bangumi, "千恋＊万花", "160559")}}
			}
			if src.source == enums.Steam && q == "sora" {
				return sourceFetchResult{matches: []hit{candidate(enums.Steam, "Unrelated Soundtrack", "411400")}}
			}
			return sourceFetchResult{}
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, src := range []enums.SourceType{enums.Bangumi, enums.VNDB, enums.Steam} {
			if len(callsBySource[src]) != 1 {
				t.Fatalf("%s must not run fallback when pass0 already matched: %v", src, callsBySource[src])
			}
		}
		got, err := collectInteractiveCandidates(outcomes)
		if err != nil || len(got) != 1 || got[0].Source != enums.Bangumi {
			t.Fatalf("expected clean pass0 hit without steam garbage: got=%+v err=%v", got, err)
		}
	})

	t.Run("interactive_total_miss_runs_fallback", func(t *testing.T) {
		sources := []metadataSearchSource{{source: enums.Bangumi}, {source: enums.VNDB}}
		lazy := newStaticClues(clues{terms: []string{"KANADE"}})
		callsBySource := map[enums.SourceType][]string{}
		var mu sync.Mutex
		outcomes, err := resolveSourcesInteractive(t.Context(), sources, "knd", lazy, nil, func(src metadataSearchSource, q string) sourceFetchResult {
			mu.Lock()
			callsBySource[src.source] = append(callsBySource[src.source], q)
			mu.Unlock()
			if q == "KANADE" {
				return sourceFetchResult{matches: []hit{candidate(src.source, "KANADE", string(src.source)+"-1")}}
			}
			return sourceFetchResult{}
		})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(callsBySource[enums.VNDB], []string{"knd", "KANADE"}) {
			t.Fatalf("expected fallback on total miss: %v", callsBySource[enums.VNDB])
		}
		got, err := collectInteractiveCandidates(outcomes)
		if err != nil || len(got) != 2 {
			t.Fatalf("expected fallback hits from both sources: got=%+v err=%v", got, err)
		}
	})

	t.Run("interactive_verify_runs_single_verified_pass_only", func(t *testing.T) {
		sources := []metadataSearchSource{{source: enums.VNDB}}
		lazy := newStaticClues(clues{terms: []string{"Other", "SKY"}, verified: "SKY"})
		var calls []string
		outcomes, err := resolveSourcesInteractive(t.Context(), sources, "Old Sky", lazy, nil, func(src metadataSearchSource, q string) sourceFetchResult {
			calls = append(calls, q)
			if q == "SKY" {
				return sourceFetchResult{matches: []hit{candidate(enums.VNDB, "SKY", "v2")}}
			}
			return sourceFetchResult{matches: []hit{candidate(enums.VNDB, "Old Sky", "v1")}}
		})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(calls, []string{"Old Sky", "SKY"}) {
			t.Fatalf("verify should only run 1 verified pass, got calls=%v", calls)
		}
		got, err := collectInteractiveCandidates(outcomes)
		if err != nil || len(got) != 1 || got[0].Game.SourceID != "v2" {
			t.Fatalf("expected verified title to win: got=%+v err=%v", got, err)
		}
	})

	t.Run("failed_provider_and_empty_success", func(t *testing.T) {
		gs := NewGameService()
		res := gs.fetchSourceCandidates(t.Context(), metadataSearchSource{
			source: enums.VNDB,
			fetchCandidatesByName: func(string) ([]metadata.MetadataResult, error) {
				return nil, io.EOF
			},
		}, "Sky", 0)
		if _, err := collectInteractiveCandidates([]sourceLookupOutcome{{source: enums.VNDB, sourceErr: res.sourceErr}}); err == nil {
			t.Fatal("EOF became empty success")
		}
		if items, err := collectInteractiveCandidates([]sourceLookupOutcome{
			{source: enums.VNDB, sourceErr: res.sourceErr},
			{source: enums.Bangumi, candidates: []hit{candidate(enums.Bangumi, "Sky", "1")}},
		}); err != nil || len(items) != 1 {
			t.Fatalf("partial result should remain usable: items=%+v err=%v", items, err)
		}
		if items, err := collectInteractiveCandidates(nil); items == nil || len(items) != 0 || err != nil {
			t.Fatalf("empty success must return non-nil slice: items=%#v err=%v", items, err)
		}
	})
}

func TestNearbyTitle(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"game.exe", "星の空.exe", "アンインストール.txt"} {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	h := localClues(filepath.Join(dir, "game.exe"))
	if !slices.Contains(h.terms, "星の空") || !h.weak["星の空"] {
		t.Fatal(h)
	}
}
