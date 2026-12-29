package gamehelper

import (
	"context"
	"database/sql"
	"reflect"
	"slices"
	"testing"

	"lunabox/backend/common/enums"
	"lunabox/backend/common/vo"
	"lunabox/backend/migrations"

	_ "lunabox/backend/utils/dbutils/duckdbdriver"
)

func setupGameListQueryTest(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = db.Close()
	})
	if err := migrations.InitSchema(db); err != nil {
		t.Fatalf("initialize test schema: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO games (
			id, name, source_type, source_id, cached_at, created_at, updated_at
		) VALUES
			('legacy-bangumi', 'Legacy Bangumi', 'Bangumi', '101', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('local', 'Local', 'local', '', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('empty-source', 'Empty Source', '', '', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('mixed', 'Mixed Legacy', 'mixed', 'legacy', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('multi', 'Multi Source', 'bangumi', '202', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('steam', 'Steam', 'steam', '303', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);
		INSERT INTO game_metadata_sources (game_id, source_type, source_id)
		VALUES
			('multi', 'bangumi', '202'),
			('multi', 'vndb', 'v202'),
			('steam', 'steam', '303');
	`); err != nil {
		t.Fatalf("insert game list fixtures: %v", err)
	}
	return db
}

func TestQueryGameListFiltersMetadataSources(t *testing.T) {
	db := setupGameListQueryTest(t)
	tests := []struct {
		name   string
		source enums.SourceType
		want   []string
	}{
		{name: "local", source: enums.Local, want: []string{"local"}},
		{name: "legacy remote", source: enums.Bangumi, want: []string{"legacy-bangumi", "multi"}},
		{name: "secondary remote", source: enums.VNDB, want: []string{"multi"}},
		{name: "single remote", source: enums.Steam, want: []string{"steam"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := test.source
			response, err := QueryGameList(context.Background(), db, vo.GameListRequest{
				Limit:          100,
				MetadataSource: &source,
				SortBy:         enums.GameListSortByName,
				SortOrder:      enums.SortOrderAsc,
			}, GameListScope{})
			if err != nil {
				t.Fatalf("query games: %v", err)
			}
			got := make([]string, 0, len(response.Games))
			for _, game := range response.Games {
				got = append(got, game.ID)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("unexpected game IDs: got %v want %v", got, test.want)
			}
			if response.Total != len(test.want) {
				t.Fatalf("unexpected total: got %d want %d", response.Total, len(test.want))
			}
		})
	}
}

func TestQueryGameListExcludesMetadataSource(t *testing.T) {
	db := setupGameListQueryTest(t)
	source := enums.Bangumi
	response, err := QueryGameList(context.Background(), db, vo.GameListRequest{
		Limit:                 100,
		MetadataSource:        &source,
		ExcludeMetadataSource: true,
		SortBy:                enums.GameListSortByName,
		SortOrder:             enums.SortOrderAsc,
	}, GameListScope{})
	if err != nil {
		t.Fatalf("query games: %v", err)
	}
	got := make([]string, 0, len(response.Games))
	for _, game := range response.Games {
		got = append(got, game.ID)
	}
	want := []string{"empty-source", "local", "mixed", "steam"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected excluded game IDs: got %v want %v", got, want)
	}
}

func TestQueryGameListUsesSecondarySort(t *testing.T) {
	db := setupGameListQueryTest(t)
	if _, err := db.Exec(`
		INSERT INTO games (
			id, name, company, rating, source_type, source_id,
			cached_at, created_at, updated_at
		) VALUES
			('alpha-low', 'Secondary Alpha Low', 'Alpha', 3, 'local', '', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('alpha-high', 'Secondary Alpha High', 'Alpha', 9, 'local', '', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('beta-low', 'Secondary Beta Low', 'Beta', 2, 'local', '', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('beta-high', 'Secondary Beta High', 'Beta', 8, 'local', '', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`); err != nil {
		t.Fatalf("insert secondary sorting fixtures: %v", err)
	}

	response, err := QueryGameList(context.Background(), db, vo.GameListRequest{
		Limit:              100,
		SearchQuery:        "Secondary",
		SortBy:             enums.GameListSortByCompany,
		SortOrder:          enums.SortOrderAsc,
		SecondarySortBy:    enums.GameListSortByRating,
		SecondarySortOrder: enums.SortOrderDesc,
	}, GameListScope{})
	if err != nil {
		t.Fatalf("query games with secondary sorting: %v", err)
	}

	got := make([]string, 0, len(response.Games))
	for _, game := range response.Games {
		got = append(got, game.ID)
	}
	want := []string{"alpha-high", "alpha-low", "beta-high", "beta-low"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected secondary sorting: got %v want %v", got, want)
	}
}

func TestNormalizeGameListRequestClearsDuplicateSecondarySort(t *testing.T) {
	req := normalizeGameListRequest(vo.GameListRequest{
		SortBy:             enums.GameListSortByRating,
		SortOrder:          enums.SortOrderDesc,
		SecondarySortBy:    enums.GameListSortByRating,
		SecondarySortOrder: enums.SortOrderAsc,
	})
	if req.SecondarySortBy != "" || req.SecondarySortOrder != "" {
		t.Fatalf("expected duplicate secondary sorting to be cleared: %#v", req)
	}
}

func TestQueryGameListFiltersIDs(t *testing.T) {
	db := setupGameListQueryTest(t)
	resp, err := QueryGameList(context.Background(), db, vo.GameListRequest{
		IDs:       []string{"local", "steam", "local", "not-exist"},
		SortBy:    enums.GameListSortByName,
		SortOrder: enums.SortOrderAsc,
	}, GameListScope{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, g := range resp.Games {
		got = append(got, g.ID)
	}
	if want := []string{"local", "steam"}; resp.Total != 2 || !reflect.DeepEqual(got, want) {
		t.Fatalf("total %d, ids %v, want %v", resp.Total, got, want)
	}
}

func boolPtr(v bool) *bool       { return &v }
func floatPtr(v float64) *float64 { return &v }
func intPtr(v int) *int          { return &v }

func setupRichGameListQueryTest(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() {
		_ = db.Close()
	})
	if err := migrations.InitSchema(db); err != nil {
		t.Fatalf("initialize test schema: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO games (
			id, name, company, summary, rating, release_date,
			path, save_path, cover_url, launch_mode, status,
			source_type, source_id, is_nsfw, cached_at, created_at, updated_at
		) VALUES
			('g1', 'White Album 2', 'Leaf', 'A winter story about music and love.', 9.6, '2011-12-22',
			 '/games/wa2.exe', '/saves/wa2', '/covers/wa2.jpg', 'normal', 'completed',
			 'hikarinagi', 'HK-100', TRUE, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('g2', 'Steins;Gate', '5pb. / Nitroplus', 'Time travel microwave thriller.', 9.4, '2009-10-15',
			 '/games/sg.exe', '', '/covers/sg.jpg', 'steam', 'playing',
			 'vndb', 'v2002', FALSE, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('g3', 'Summer Pockets', 'Key', 'Nostalgic island summer adventure.', 8.5, '2018-06-29',
			 '', '/saves/sp', '', 'compatibility', 'want_to_play',
			 'plugin:custom/kungal', 'KG-42', FALSE, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('g4', 'Legacy Custom', 'Indie Studio', 'Hidden gem without metadata table row.', 7.2, '2024-03-10',
			 '/games/legacy.exe', '', '', '', 'on_hold',
			 'kungal', 'LEGACY-99', TRUE, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('g5', 'Unplayed Local', 'Alpha Works', 'Minimal local entry.', 6.0, '',
			 '', '', '/covers/local.jpg', 'normal', 'not_started',
			 'local', '', FALSE, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

		INSERT INTO game_metadata_sources (game_id, source_type, source_id) VALUES
			('g1', 'hikarinagi', 'HK-100'),
			('g1', 'bangumi', '22290'),
			('g2', 'vndb', 'v2002'),
			('g2', 'steam', '412830'),
			('g3', 'plugin:custom/kungal', 'KG-42');

		INSERT INTO categories (id, name, emoji, is_system) VALUES
			('cat-fav', 'Favorites', '⭐', FALSE),
			('cat-sci', 'Sci-Fi', '🚀', FALSE);

		INSERT INTO game_categories (game_id, category_id) VALUES
			('g1', 'cat-fav'),
			('g2', 'cat-fav'),
			('g2', 'cat-sci'),
			('g3', 'cat-sci');

		INSERT INTO play_sessions (id, game_id, start_time, end_time, duration) VALUES
			('s1', 'g1', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 3600),
			('s2', 'g2', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 1800);

		INSERT INTO game_tags (id, game_id, name, source) VALUES
			('t1', 'g1', 'Romance', 'user'),
			('t2', 'g1', 'Drama', 'user'),
			('t3', 'g2', 'Sci-Fi', 'user'),
			('t4', 'g2', 'Drama', 'user'),
			('t5', 'g3', 'Slice of Life', 'user');
	`); err != nil {
		t.Fatalf("insert rich fixtures: %v", err)
	}
	return db
}

func queryGameIDs(t *testing.T, db *sql.DB, req vo.GameListRequest) []string {
	t.Helper()
	if req.SortBy == "" {
		req.SortBy = enums.GameListSortByName
		req.SortOrder = enums.SortOrderAsc
	}
	resp, err := QueryGameList(context.Background(), db, req, GameListScope{})
	if err != nil {
		t.Fatalf("QueryGameList(%+v): %v", req, err)
	}
	if resp.Total != len(resp.Games) {
		t.Fatalf("total mismatch: total=%d len=%d", resp.Total, len(resp.Games))
	}
	ids := make([]string, 0, len(resp.Games))
	for _, g := range resp.Games {
		ids = append(ids, g.ID)
	}
	slices.Sort(ids)
	return ids
}

func TestQueryGameListExpandedDimensions(t *testing.T) {
	db := setupRichGameListQueryTest(t)

	hikari := enums.SourceType("HIKARINAGI")
	customPlugin := enums.SourceType("plugin:custom/kungal")
	kungal := enums.SourceType("kungal")

	tests := []struct {
		name string
		req  vo.GameListRequest
		want []string
	}{
		{
			name: "custom metadata_source in table",
			req:  vo.GameListRequest{MetadataSource: &hikari},
			want: []string{"g1"},
		},
		{
			name: "plugin metadata_source",
			req:  vo.GameListRequest{MetadataSource: &customPlugin},
			want: []string{"g3"},
		},
		{
			name: "legacy custom metadata_source without table row",
			req:  vo.GameListRequest{MetadataSource: &kungal},
			want: []string{"g4"},
		},
		{
			name: "metadata_sources multi OR",
			req:  vo.GameListRequest{MetadataSources: []enums.SourceType{"hikarinagi", "plugin:custom/kungal"}},
			want: []string{"g1", "g3"},
		},
		{
			name: "metadata_sources negated",
			req: vo.GameListRequest{
				MetadataSources:       []enums.SourceType{"hikarinagi", "vndb"},
				ExcludeMetadataSource: true,
			},
			want: []string{"g3", "g4", "g5"},
		},
		{
			name: "source_id unscoped case-insensitive",
			req:  vo.GameListRequest{SourceID: "hk-100"},
			want: []string{"g1"},
		},
		{
			name: "source_id legacy row",
			req:  vo.GameListRequest{SourceID: "legacy-99"},
			want: []string{"g4"},
		},
		{
			name: "source_id scoped to matching source",
			req:  vo.GameListRequest{MetadataSource: &hikari, SourceID: "hk-100"},
			want: []string{"g1"},
		},
		{
			name: "source_id scoped to wrong source yields empty",
			req:  vo.GameListRequest{MetadataSource: &hikari, SourceID: "22290"},
			want: []string{},
		},
		{
			name: "statuses multi match",
			req:  vo.GameListRequest{Statuses: []enums.GameStatus{enums.StatusCompleted, enums.StatusPlaying}},
			want: []string{"g1", "g2"},
		},
		{
			name: "statuses multi excluded",
			req: vo.GameListRequest{
				Statuses:      []enums.GameStatus{enums.StatusCompleted, enums.StatusPlaying},
				ExcludeStatus: true,
			},
			want: []string{"g3", "g4", "g5"},
		},
		{
			name: "company substring case-insensitive",
			req:  vo.GameListRequest{Company: "nitro"},
			want: []string{"g2"},
		},
		{
			name: "category_id single",
			req:  vo.GameListRequest{CategoryID: "cat-fav"},
			want: []string{"g1", "g2"},
		},
		{
			name: "category_ids multi",
			req:  vo.GameListRequest{CategoryIDs: []string{"cat-fav", "cat-sci"}},
			want: []string{"g1", "g2", "g3"},
		},
		{
			name: "rating range min and max",
			req:  vo.GameListRequest{MinRating: floatPtr(7.0), MaxRating: floatPtr(9.5)},
			want: []string{"g2", "g3", "g4"},
		},
		{
			name: "release_year exact",
			req:  vo.GameListRequest{ReleaseYear: intPtr(2018)},
			want: []string{"g3"},
		},
		{
			name: "release_date_from and release_date_to excludes empty dates",
			req:  vo.GameListRequest{ReleaseDateFrom: "2010-01-01", ReleaseDateTo: "2020-12-31"},
			want: []string{"g1", "g3"},
		},
		{
			name: "release_date_to alone excludes empty release_date",
			req:  vo.GameListRequest{ReleaseDateTo: "2012-01-01"},
			want: []string{"g1", "g2"},
		},
		{
			name: "is_nsfw true",
			req:  vo.GameListRequest{IsNSFW: boolPtr(true)},
			want: []string{"g1", "g4"},
		},
		{
			name: "is_nsfw false",
			req:  vo.GameListRequest{IsNSFW: boolPtr(false)},
			want: []string{"g2", "g3", "g5"},
		},
		{
			name: "has_path true",
			req:  vo.GameListRequest{HasPath: boolPtr(true)},
			want: []string{"g1", "g2", "g4"},
		},
		{
			name: "has_path false",
			req:  vo.GameListRequest{HasPath: boolPtr(false)},
			want: []string{"g3", "g5"},
		},
		{
			name: "has_save_path true",
			req:  vo.GameListRequest{HasSavePath: boolPtr(true)},
			want: []string{"g1", "g3"},
		},
		{
			name: "has_cover true",
			req:  vo.GameListRequest{HasCover: boolPtr(true)},
			want: []string{"g1", "g2", "g5"},
		},
		{
			name: "played true",
			req:  vo.GameListRequest{Played: boolPtr(true)},
			want: []string{"g1", "g2"},
		},
		{
			name: "played false",
			req:  vo.GameListRequest{Played: boolPtr(false)},
			want: []string{"g3", "g4", "g5"},
		},
		{
			name: "launch_mode steam",
			req:  vo.GameListRequest{LaunchMode: "steam"},
			want: []string{"g2"},
		},
		{
			name: "launch_mode normal includes empty",
			req:  vo.GameListRequest{LaunchMode: "normal"},
			want: []string{"g1", "g4", "g5"},
		},
		{
			name: "search_summary false skips summary",
			req:  vo.GameListRequest{SearchQuery: "microwave", SearchSummary: false},
			want: []string{},
		},
		{
			name: "search_summary true matches summary",
			req:  vo.GameListRequest{SearchQuery: "microwave", SearchSummary: true},
			want: []string{"g2"},
		},
		{
			name: "tag_match all default requires all tags",
			req:  vo.GameListRequest{Tags: []string{"romance", "drama"}},
			want: []string{"g1"},
		},
		{
			name: "tag_match any matches at least one tag",
			req:  vo.GameListRequest{Tags: []string{"romance", "sci-fi"}, TagMatch: "any"},
			want: []string{"g1", "g2"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := queryGameIDs(t, db, tc.req)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
