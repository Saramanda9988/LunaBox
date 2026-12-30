package metadata

import (
	"encoding/json"
	"io"
	"lunabox/backend/common/enums"
	"net/http"
	"strings"
	"testing"
)

func withNoMetadataRateLimit(t *testing.T) {
	t.Helper()
	prev := sharedMetadataRateLimiter
	sharedMetadataRateLimiter = newMetadataRateLimiter(map[MetadataSource]MetadataRateLimitPolicy{})
	t.Cleanup(func() {
		sharedMetadataRateLimiter = prev
	})
}

func mockHTTPResponse(req *http.Request, status int, contentType string, body string) *http.Response {
	h := make(http.Header)
	if contentType != "" {
		h.Set("Content-Type", contentType)
	}
	return &http.Response{
		StatusCode: status,
		Header:     h,
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}
}

func TestBangumiSearchMetadataListReturnsAllGamesWithFullPayload(t *testing.T) {
	withNoMetadataRateLimit(t)
	client := &http.Client{Transport: metadataRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Query().Get("limit") != "20" {
			t.Fatalf("limit = %q, want 20", req.URL.Query().Get("limit"))
		}
		return mockHTTPResponse(req, http.StatusOK, "application/json", `{
			"data": [
				{"id": 101, "type": 4, "name": "Senren Banka", "name_cn": "千恋＊万花", "date": "2016-07-29", "infobox": [{"key": "开发商", "value": "ゆずソフト"}], "images": {"large": "https://img/101.jpg"}},
				{"id": 102, "type": 2, "name": "Anime Entry", "name_cn": "动画条目"},
				{"id": 103, "type": 4, "name": "Sabbat of the Witch", "name_cn": "魔女的夜宴", "date": "2015-02-27"}
			]
		}`), nil
	})}

	items, err := NewBangumiInfoGetter(WithHTTPClient(client)).SearchMetadataList("千恋", "token", 20)
	if err != nil {
		t.Fatalf("SearchMetadataList failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2: %+v", len(items), items)
	}
	if items[0].SourceID != "101" || items[0].Name != "千恋＊万花" || items[0].SubName != "Senren Banka" || items[0].Company != "ゆずソフト" || items[0].ReleaseDate != "2016-07-29" || items[0].Full == nil {
		t.Fatalf("unexpected first item: %+v", items[0])
	}
	if items[1].SourceID != "103" || items[1].Full == nil {
		t.Fatalf("unexpected second item: %+v", items[1])
	}
}

func TestVNDBSearchMetadataListReturnsAllResultsWithFullPayload(t *testing.T) {
	withNoMetadataRateLimit(t)
	client := &http.Client{Transport: metadataRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		var body vndbRequest
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body.Results != 25 {
			t.Fatalf("results = %d, want 25", body.Results)
		}
		return mockHTTPResponse(req, http.StatusOK, "application/json", `{
			"results": [
				{"id": "v14231", "title": "Ano Harewataru Sora yori Takaku", "titles": [{"lang": "zh-Hans", "title": "冲破万里晴空之上", "main": true}], "released": "2014-09-26", "developers": [{"name": "ChuableSoft"}]},
				{"id": "v19073", "title": "Senren * Banka", "titles": [{"lang": "zh-Hans", "title": "千恋＊万花", "main": true}], "released": "2016-07-29", "developers": [{"name": "Yuzusoft"}]}
			]
		}`), nil
	})}

	items, err := NewVNDBInfoGetterWithLanguage("zh-CN", WithHTTPClient(client)).SearchMetadataList("晴空", "", 25)
	if err != nil {
		t.Fatalf("SearchMetadataList failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}
	if items[0].SourceID != "v14231" || items[0].Name != "冲破万里晴空之上" || items[0].SubName != "Ano Harewataru Sora yori Takaku" || items[0].Company != "ChuableSoft" || items[0].Full == nil {
		t.Fatalf("unexpected first item: %+v", items[0])
	}
}

func TestYmgalSearchMetadataListUsesListMode(t *testing.T) {
	withNoMetadataRateLimit(t)
	ymgalTokenCache.mu.Lock()
	prevToken, prevExp := ymgalTokenCache.token, ymgalTokenCache.expiresAt
	ymgalTokenCache.token = ""
	ymgalTokenCache.mu.Unlock()
	t.Cleanup(func() {
		ymgalTokenCache.mu.Lock()
		ymgalTokenCache.token, ymgalTokenCache.expiresAt = prevToken, prevExp
		ymgalTokenCache.mu.Unlock()
	})

	client := &http.Client{Transport: metadataRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		switch {
		case strings.Contains(req.URL.Path, "/oauth/token"):
			return mockHTTPResponse(req, http.StatusOK, "application/json", `{"access_token":"ym-tok","expires_in":3600}`), nil
		case strings.Contains(req.URL.Path, "/open/archive/search-game"):
			q := req.URL.Query()
			if q.Get("mode") != "list" || q.Get("pageNum") != "1" || q.Get("pageSize") != "15" {
				t.Fatalf("unexpected query: %s", req.URL.RawQuery)
			}
			return mockHTTPResponse(req, http.StatusOK, "application/json", `{
				"success": true,
				"code": 0,
				"data": {
					"result": [
						{"id": 15832, "name": "千恋＊万花", "chineseName": "千恋万花", "releaseDate": "2016-07-29", "orgName": "柚子社", "mainImg": "https://img/ym1.jpg"},
						{"id": 15833, "name": "Only Orig", "releaseDate": "2017-01-01", "orgName": "Studio"}
					]
				}
			}`), nil
		default:
			t.Fatalf("unexpected request: %s", req.URL.String())
			return nil, nil
		}
	})}

	items, err := NewYmgalInfoGetter(WithHTTPClient(client)).SearchMetadataList("千恋", "", 15)
	if err != nil {
		t.Fatalf("SearchMetadataList failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}
	if items[0].Source != enums.Ymgal || items[0].SourceID != "15832" || items[0].Name != "千恋万花" || items[0].SubName != "千恋＊万花" || items[0].Company != "柚子社" || items[0].ReleaseDate != "2016-07-29" || items[0].Full != nil {
		t.Fatalf("unexpected first item: %+v", items[0])
	}
	if items[1].SourceID != "15833" || items[1].Name != "Only Orig" || items[1].SubName != "" {
		t.Fatalf("unexpected second item: %+v", items[1])
	}
}

func TestSteamSearchMetadataListSkipsAppDetails(t *testing.T) {
	withNoMetadataRateLimit(t)
	client := &http.Client{Transport: metadataRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path != "/api/storesearch/" {
			t.Fatalf("unexpected request (must not call appdetails): %s", req.URL.String())
		}
		return mockHTTPResponse(req, http.StatusOK, "application/json", `{
			"total": 2,
			"items": [
				{"id": 1144400, "name": "Senren*Banka", "tiny_image": "https://img/1.jpg"},
				{"id": 1144401, "name": "Senren*Banka Soundtrack", "tiny_image": "https://img/2.jpg"}
			]
		}`), nil
	})}

	items, err := NewSteamInfoGetterWithLanguage("zh-CN", WithHTTPClient(client)).SearchMetadataList("Senren", "", 20)
	if err != nil {
		t.Fatalf("SearchMetadataList failed: %v", err)
	}
	if len(items) != 2 || items[0].SourceID != "1144400" || items[0].CoverURL != "https://img/1.jpg" || items[1].SourceID != "1144401" {
		t.Fatalf("unexpected steam items: %+v", items)
	}
}

func TestDLsiteSearchMetadataListExtractsMakerAndSkipsWorkPages(t *testing.T) {
	withNoMetadataRateLimit(t)
	client := &http.Client{Transport: metadataRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if !strings.Contains(req.URL.Path, "/fsr/") {
			t.Fatalf("unexpected request (must not fetch work page): %s", req.URL.String())
		}
		html := `
			<div class="search_result_img_box_inner" data-list_item_product_id="RJ123456">
				<img data-src="//img.dlsite.jp/modpub/a.jpg" />
				<div class="work_name"><a title="Game A">Game A</a></div>
				<div class="maker_name"><a>Circle A</a></div>
			</div>
			<div class="search_result_img_box_inner" data-list_item_product_id="RJ654321">
				<div class="work_name"><a>Game B</a></div>
				<div class="maker_name"><a>Circle B</a></div>
			</div>`
		return mockHTTPResponse(req, http.StatusOK, "text/html", html), nil
	})}

	items, err := NewDLsiteInfoGetter(WithHTTPClient(client)).SearchMetadataList("Game", "", 20)
	if err != nil {
		t.Fatalf("SearchMetadataList failed: %v", err)
	}
	if len(items) != 2 || items[0].SourceID != "RJ123456" || items[0].Company != "Circle A" || items[0].CoverURL != "https://img.dlsite.jp/modpub/a.jpg" || items[1].SourceID != "RJ654321" {
		t.Fatalf("unexpected dlsite items: %+v", items)
	}
}

func TestErogameScapeSearchMetadataListExtractsBrandAndDate(t *testing.T) {
	withNoMetadataRateLimit(t)
	client := &http.Client{Transport: metadataRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if !strings.HasSuffix(req.URL.Path, "/kensaku.php") {
			t.Fatalf("unexpected request (must not fetch game.php): %s", req.URL.String())
		}
		html := `<table id="result">
			<tr><th>ゲーム名</th><th>ブランド名</th><th>発売日</th></tr>
			<tr><td><a href="game.php?game=22414">千恋＊万花</a></td><td>ゆずソフト</td><td>2016-07-29</td></tr>
			<tr><td><a href="game.php?game=22415">千恋＊万花 初回版</a></td><td>ゆずソフト</td><td>2016/07/29</td></tr>
		</table>`
		return mockHTTPResponse(req, http.StatusOK, "text/html", html), nil
	})}

	items, err := NewErogameScapeInfoGetter(WithHTTPClient(client)).SearchMetadataList("千恋", "", 20)
	if err != nil {
		t.Fatalf("SearchMetadataList failed: %v", err)
	}
	if len(items) != 2 || items[0].SourceID != "22414" || items[0].Company != "ゆずソフト" || items[0].ReleaseDate != "2016-07-29" || items[1].ReleaseDate != "2016-07-29" {
		t.Fatalf("unexpected erogamescape items: %+v", items)
	}
}

func TestHikarinagiSearchMetadataListSkipsDetailFetch(t *testing.T) {
	withNoMetadataRateLimit(t)
	client := &http.Client{Transport: metadataRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if !strings.Contains(req.URL.Path, "/v4/search") {
			t.Fatalf("unexpected request: %s", req.URL.String())
		}
		if req.URL.Query().Get("types") != "GALGAME" {
			t.Fatalf("types = %q, want GALGAME", req.URL.Query().Get("types"))
		}
		if req.URL.Query().Get("page_size") != "20" {
			t.Fatalf("page_size = %q, want 20", req.URL.Query().Get("page_size"))
		}
		return mockHTTPResponse(req, http.StatusOK, "application/json", `{
			"success": true,
			"data": {
				"items": [
					{"type": "GALGAME", "id": 371, "title": {"original": "クラナド", "chinese": "CLANNAD"}, "makers": [{"name": "Key"}], "date": {"date": "2004-04-28", "precision": "DAY"}, "cover": {"url": "https://img/371.jpg"}},
					{"type": "PERSON", "id": 999, "name": {"original": "Ignore Me", "chinese": null}},
					{"type": "GALGAME", "id": 372, "title": {"original": "CLANNAD After Story", "chinese": null}, "makers": [{"name": "Key"}]}
				]
			}
		}`), nil
	})}

	items, err := NewHikarinagiInfoGetter(WithHTTPClient(client)).SearchMetadataList("CLANNAD", "tok", 20)
	if err != nil {
		t.Fatalf("SearchMetadataList failed: %v", err)
	}
	if len(items) != 2 || items[0].SourceID != "371" || items[0].Name != "CLANNAD" || items[0].SubName != "クラナド" || items[0].Company != "Key" || items[0].ReleaseDate != "2004-04-28" || items[0].CoverURL != "https://img/371.jpg" || items[1].SourceID != "372" || items[1].Name != "CLANNAD After Story" {
		t.Fatalf("unexpected hikarinagi items: %+v", items)
	}
}

func TestKungalSearchMetadataListReturnsAllWorksWithFullPayload(t *testing.T) {
	withNoMetadataRateLimit(t)
	client := &http.Client{Transport: metadataRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Query().Get("limit") != "20" {
			t.Fatalf("limit = %q, want 20", req.URL.Query().Get("limit"))
		}
		return mockHTTPResponse(req, http.StatusOK, "application/json", `{
			"items": [
				{"id": "11", "display_name": "Orig A", "localized": {"zh-Hans": {"value": "译名 A"}}, "release_date": "2020-01-01", "companies": [{"display_name": "Dev A", "attribution_role": "developer"}]},
				{"id": "12", "display_name": "Orig B", "release_date": "2021-02-02"}
			]
		}`), nil
	})}

	items, err := NewKungalInfoGetter(WithHTTPClient(client)).SearchMetadataList("Orig", "", 20)
	if err != nil {
		t.Fatalf("SearchMetadataList failed: %v", err)
	}
	if len(items) != 2 || items[0].SourceID != "11" || items[0].Name != "译名 A" || items[0].SubName != "Orig A" || items[0].Company != "Dev A" || items[0].Full == nil {
		t.Fatalf("unexpected kungal items: %+v", items)
	}
}

func TestTouchGalSearchMetadataListSkipsDetailFetch(t *testing.T) {
	withNoMetadataRateLimit(t)
	client := &http.Client{Transport: metadataRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if !strings.HasSuffix(req.URL.Path, "/games/search") {
			t.Fatalf("unexpected request: %s", req.URL.String())
		}
		if req.URL.Query().Get("limit") != "20" {
			t.Fatalf("limit = %q, want 20", req.URL.Query().Get("limit"))
		}
		return mockHTTPResponse(req, http.StatusOK, "application/json", `{
			"success": true,
			"data": {
				"items": [
					{"name": "Game One", "uniqueId": "ABCD1234", "releaseDate": "2022-05-01", "companies": [{"name": "Maker 1"}]},
					{"name": "Game Two", "uniqueId": "EFGH5678"}
				]
			}
		}`), nil
	})}

	items, err := NewTouchGalInfoGetter(WithHTTPClient(client)).SearchMetadataList("Game", "tg-token", 20)
	if err != nil {
		t.Fatalf("SearchMetadataList failed: %v", err)
	}
	if len(items) != 2 || items[0].SourceID != "ABCD1234" || items[0].Company != "Maker 1" || items[0].ReleaseDate != "2022-05-01" || items[1].SourceID != "EFGH5678" {
		t.Fatalf("unexpected touchgal items: %+v", items)
	}
}

func TestFetchMetadataCandidatesWithListReusesSingleSearchRequest(t *testing.T) {
	withNoMetadataRateLimit(t)
	requests := 0
	client := &http.Client{Transport: metadataRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		requests++
		return mockHTTPResponse(req, http.StatusOK, "application/json", `{
			"results": [
				{"id": "v1", "title": "First Title", "titles": [{"lang": "zh-Hans", "title": "第一作", "main": true}], "released": "2020-01-01", "developers": [{"name": "Dev1"}]},
				{"id": "v2", "title": "Second Title", "titles": [{"lang": "zh-Hans", "title": "第二作", "main": true}], "released": "2021-01-01", "developers": [{"name": "Dev2"}]},
				{"id": "v3", "title": "Third Title", "released": "2022-01-01"}
			]
		}`), nil
	})}

	candidates, listItems, err := NewVNDBInfoGetterWithLanguage("zh-CN", WithHTTPClient(client)).FetchMetadataCandidatesWithList("不存在精确同名", "", 25)
	if err != nil {
		t.Fatalf("FetchMetadataCandidatesWithList failed: %v", err)
	}
	if requests != 1 {
		t.Fatalf("expected 1 HTTP request, got %d", requests)
	}
	if len(candidates) != 1 || candidates[0].Game.SourceID != "v1" {
		t.Fatalf("unexpected candidates: %+v", candidates)
	}
	if len(listItems) != 3 || listItems[2].SourceID != "v3" || listItems[0].Full == nil {
		t.Fatalf("unexpected listItems: %+v", listItems)
	}
}
