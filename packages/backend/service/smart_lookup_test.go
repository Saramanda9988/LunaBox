package service

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"lunabox/backend/common/enums"
	"lunabox/backend/common/vo"
	"lunabox/backend/models"
	"lunabox/backend/utils/metadata"
)

func TestSmartLookup(t *testing.T) {
	type result = vo.BatchImportMetadataMatchResult
	type hit = vo.GameMetadataFromWebVO
	candidate := func(name, id string) hit { return hit{Source: enums.VNDB, Game: models.Game{Name: name, SourceID: id}} }
	withCompany := func(name, id, co string) hit { x := candidate(name, id); x.Game.Company = co; return x }
	t.Run("failed_provider", func(t *testing.T) {
		r, e := NewGameService().searchTitles(t.Context(), "Sky", []metadataSearchSource{{source: enums.VNDB, fetchCandidatesByName: func(string) ([]metadata.MetadataResult, error) { return nil, io.EOF }}})
		if _, err := searchResults(r, e); err == nil {
			t.Error("EOF became empty success")
		}
		r.Candidates = []hit{withCompany("Sky", "v1", "")}
		if a, err := searchResults(r, e); err != nil || len(a) != 1 {
			t.Fatal(a, err)
		}
	})
	t.Run("rate limit stops fallback", func(t *testing.T) {
		calls := 0
		r, err := smartLookup(t.Context(), "Sky", clues{terms: []string{"Other"}}, "", func(string) (result, error) {
			calls++
			return result{SourceErrors: []vo.BatchImportMetadataSourceError{{RateLimited: true}}}, nil
		})
		if err != nil || calls != 1 || len(r.SourceErrors) != 1 {
			t.Fatal(calls, r, err)
		}
	})
	t.Run("empty success", func(t *testing.T) {
		if items, err := searchResults(result{}, nil); items == nil || len(items) != 0 || err != nil {
			t.Fatal(items, err)
		}
	})
	t.Run("first_pass", func(t *testing.T) {
		a, b := withCompany("Sky", "v1", "Studio"), withCompany("Sky", "v2", "Other")
		r, _ := smartLookup(t.Context(), "Sky", clues{company: "Studio"}, "", func(string) (result, error) { return result{Candidates: []hit{a, b}}, nil })
		if len(r.Candidates) != 2 || !r.Candidates[0].Alternative {
			t.Error("same source marked combinable")
		}
	})
	t.Run("weak_stop", func(t *testing.T) {
		h := clues{terms: []string{"Neighbor", "Real"}, weak: map[string]bool{"Neighbor": true}}
		r, _ := smartLookup(t.Context(), "Unknown", h, "", func(q string) (result, error) {
			if q == "Unknown" {
				return result{}, nil
			}
			return result{Candidates: []hit{withCompany(q, "v1", "")}}, nil
		})
		if r.Composed == nil || r.Composed.Game.Name != "Real" {
			t.Fatal(r)
		}
	})
	t.Run("wrong_links", func(t *testing.T) {
		a, b := withCompany("Sky", "v1", "Studio"), withCompany("Sky", "v2", "Other")
		c := withCompany("Sky", "42", "Other")
		c.Source = enums.Bangumi
		r, _ := smartLookup(t.Context(), "Sky", clues{company: "Studio"}, enums.VNDB, func(string) (result, error) {
			return result{PreferredMatched: true, Candidates: []hit{b, a, c}, Matches: attachImportMetadataSources([]hit{b, c}), Composed: &b}, nil
		})
		if r.Composed == nil || r.Composed.Game.SourceID != "v1" || len(r.Matches) != 1 || r.Matches[0].Game.SourceID != "v1" || len(r.Composed.Game.MetadataSources) != 1 {
			t.Fatal(r)
		}
	})
	t.Run("unrelated first result and duplicate", func(t *testing.T) {
		calls := 0
		other := candidate("Music Collection", "v1")
		right := candidate("Night Sky", "v2")
		got, err := smartLookup(t.Context(), "Star", clues{terms: []string{"Night Sky", "Third"}}, "", func(q string) (result, error) {
			calls++
			if calls == 1 {
				return result{Candidates: []hit{other}}, nil
			}
			return result{Candidates: []hit{other, right}}, nil
		})
		if err != nil || calls != 2 || len(got.Candidates) != 2 || got.Candidates[0].Game.SourceID != "v2" || got.Composed == nil || !got.Candidates[0].Alternative {
			t.Fatal(got, err, calls)
		}
	})
	t.Run("exclude conflicting source links", func(t *testing.T) {
		a, b := candidate("Sky", "v1"), candidate("Sky", "2")
		a.Game.Company = "Studio"
		b.Source = enums.Steam
		b.Game.Company = "Other"
		got, _ := smartLookup(t.Context(), "Sky", clues{company: "Studio"}, "", func(string) (result, error) {
			return result{Matches: attachImportMetadataSources([]hit{a, b})}, nil
		})
		if got.Composed == nil || len(got.Composed.Game.MetadataSources) != 1 || len(got.Candidates) != 2 {
			t.Fatal(got)
		}
	})
	t.Run("old title must not hide confirmed executable title", func(t *testing.T) {
		var calls []string
		h := clues{terms: []string{"Other", "SKY"}, verified: "SKY"}
		got, err := smartLookup(t.Context(), "Old Sky", h, "", func(q string) (result, error) {
			calls = append(calls, q)
			if q == "SKY" {
				return result{Candidates: []hit{candidate("SKY", "v2"), candidate("Old Sky", "v1")}}, nil
			}
			return result{Candidates: []hit{candidate("Old Sky", "v1")}}, nil
		})
		if err != nil || !slices.Equal(calls, []string{"Old Sky", "SKY"}) || len(got.Candidates) != 2 || got.Candidates[0].Game.SourceID != "v2" || !got.Candidates[0].Alternative {
			t.Fatal(calls, got, err)
		}
	})
	t.Run("homonyms stay manual", func(t *testing.T) {
		got, _ := smartLookup(t.Context(), "SKY", clues{}, "", func(q string) (result, error) {
			return result{Candidates: []hit{candidate("Sky", "v1"), candidate("SKY", "v2")}}, nil
		})
		if got.Composed != nil || len(got.Matches) > 0 || got.Candidates[0].Game.SourceID != "v2" {
			t.Fatal(got)
		}
	})
	t.Run("neighbour is only a hint", func(t *testing.T) {
		h := clues{terms: []string{"Other"}, weak: map[string]bool{"Other": true}}
		got, _ := smartLookup(t.Context(), "Something", h, "", func(q string) (result, error) { return result{Candidates: []hit{candidate("Other", "v9")}}, nil })
		if got.Composed != nil || len(got.Candidates) != 1 {
			t.Fatal(got)
		}
	})
	t.Run("bounded and cancellable", func(t *testing.T) {
		h := clues{terms: []string{"a1", "b2", "c3", "d4"}}
		calls := 0
		smartLookup(t.Context(), "x", h, "", func(string) (result, error) { calls++; return result{}, nil })
		if calls != 4 {
			t.Fatal(calls)
		}
		ctx, cancel := context.WithCancel(t.Context())
		_, err := smartLookup(ctx, "x", h, "", func(string) (result, error) { cancel(); return result{}, nil })
		if err != context.Canceled {
			t.Fatal(err)
		}
	})
	t.Run("conflicting company", func(t *testing.T) {
		wrong := candidate("Sky", "v1")
		wrong.Game.Company = "Other"
		right := candidate("Sky", "v2")
		right.Game.Company = "North"
		got, _ := smartLookup(t.Context(), "Sky", clues{company: "North"}, "", func(string) (result, error) { return result{Candidates: []hit{wrong, right}}, nil })
		if got.Composed == nil || got.Composed.Game.SourceID != "v2" {
			t.Fatal(got)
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
