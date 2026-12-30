package metadata

import (
	"io"
	"lunabox/backend/common/enums"
	"lunabox/backend/version"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type hikarinagiRoundTripFunc func(*http.Request) (*http.Response, error)

func (fn hikarinagiRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestHikarinagiGetterUsesClientCredentialsAndCachesToken(t *testing.T) {
	previousClientID := version.HikarinagiOAuthClientID
	previousClientSecret := version.HikarinagiOAuthClientSecret
	previousLimiter := sharedMetadataRateLimiter
	t.Cleanup(func() {
		version.HikarinagiOAuthClientID = previousClientID
		version.HikarinagiOAuthClientSecret = previousClientSecret
		sharedMetadataRateLimiter = previousLimiter
		resetHikarinagiTokenCacheForTest()
	})
	version.HikarinagiOAuthClientID = "client-id"
	version.HikarinagiOAuthClientSecret = "client-secret"
	sharedMetadataRateLimiter = newMetadataRateLimiter(map[MetadataSource]MetadataRateLimitPolicy{})
	resetHikarinagiTokenCacheForTest()

	var tokenRequests int32
	client := &http.Client{Transport: hikarinagiRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		response := func(body string) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    req,
			}, nil
		}

		switch {
		case req.URL.String() == hikarinagiTokenURL:
			atomic.AddInt32(&tokenRequests, 1)
			if req.Method != http.MethodPost {
				t.Fatalf("token method = %s", req.Method)
			}
			clientID, clientSecret, ok := req.BasicAuth()
			if !ok || clientID != "client-id" || clientSecret != "client-secret" {
				t.Fatalf("unexpected token basic auth: %q %q %v", clientID, clientSecret, ok)
			}
			if err := req.ParseForm(); err != nil {
				t.Fatalf("parse token form: %v", err)
			}
			if req.Form.Get("grant_type") != "client_credentials" || req.Form.Get("scope") != hikarinagiScope {
				t.Fatalf("unexpected token form: %#v", req.Form)
			}
			return response(`{"access_token":"test-access-token","token_type":"Bearer","expires_in":3600,"scope":"catalog:full"}`)
		case strings.Contains(req.URL.Path, "/v4/search"):
			assertHikarinagiBearerToken(t, req)
			if req.URL.Query().Get("q") != "CLANNAD" || req.URL.Query().Get("types") != "GALGAME" {
				t.Fatalf("unexpected search query: %s", req.URL.RawQuery)
			}
			return response(`{"success":true,"data":{"items":[{"type":"GALGAME","id":371,"title":{"original":"CLANNAD","chinese":null},"cover":null,"date":{"date":"2004-04-28","precision":"DAY"},"makers":[{"name":"Key","person_id":null,"producer_id":1}],"nsfw":false,"otome":false}],"meta":{"page":1,"page_size":1,"total_items":1,"item_count":1,"total_pages":1}},"request_id":"req-search"}`)
		case strings.HasSuffix(req.URL.Path, "/v4/galgames/371"):
			assertHikarinagiBearerToken(t, req)
			return response(`{"success":true,"data":{"type":"GALGAME","id":371,"title":{"original":"CLANNAD","chinese":"克兰娜德","reading":null,"english":"CLANNAD"},"aliases":[],"developers":[{"name":"Key","person_id":null,"producer_id":1}],"covers":[{"url":"https://example.com/low.jpg","width":600,"height":800,"sexual":0,"violence":0,"votes":1},{"url":"https://example.com/best.jpg","width":600,"height":800,"sexual":null,"violence":null,"votes":9}],"release":{"date":"2004-04-28","precision":"DAY","status":null},"intro":{"original":"origin","chinese":"translated","chinese_machine_translated":false},"nsfw":false,"tags":[{"id":1,"name":"泣きゲー","likes":20},{"id":2,"name":"学园","likes":10}],"rating":{"average":9.1,"count":6,"distribution":[{"score":10,"count":1},{"score":9,"count":5}]}},"request_id":"req-detail"}`)
		default:
			t.Fatalf("unexpected request: %s", req.URL.String())
			return nil, nil
		}
	})}

	getter := NewHikarinagiInfoGetter(WithHTTPClient(client), WithTagLimit(2))
	result, err := getter.FetchMetadataByName("CLANNAD", "")
	if err != nil {
		t.Fatalf("FetchMetadataByName returned error: %v", err)
	}
	if result.Game.Name != "克兰娜德" || result.Game.Company != "Key" {
		t.Fatalf("unexpected game identity: %#v", result.Game)
	}
	if result.Game.CoverURL != "https://example.com/best.jpg" || result.Game.ReleaseDate != "2004-04-28" {
		t.Fatalf("unexpected cover/date: %#v", result.Game)
	}
	if result.Game.Rating != 9.1 {
		t.Fatalf("Rating = %v", result.Game.Rating)
	}
	if result.Game.SourceType != enums.Hikarinagi || result.Game.SourceID != "371" {
		t.Fatalf("unexpected source: %#v", result.Game)
	}
	if len(result.Tags) != 2 || result.Tags[0].Name != "泣きゲー" || result.Tags[1].Weight != 0.5 {
		t.Fatalf("unexpected tags: %#v", result.Tags)
	}
	if atomic.LoadInt32(&tokenRequests) != 1 {
		t.Fatalf("token requests = %d, want 1", tokenRequests)
	}
}

func TestHikarinagiGetterFetchMetadataUsesDetailDeveloper(t *testing.T) {
	previousLimiter := sharedMetadataRateLimiter
	t.Cleanup(func() {
		sharedMetadataRateLimiter = previousLimiter
	})
	sharedMetadataRateLimiter = newMetadataRateLimiter(map[MetadataSource]MetadataRateLimitPolicy{})

	client := &http.Client{Transport: hikarinagiRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		response := func(body string) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    req,
			}, nil
		}

		switch {
		case strings.HasSuffix(req.URL.Path, "/v4/galgames/14792"):
			if got := req.Header.Get("Authorization"); got != "Bearer user-access-token" {
				t.Fatalf("Authorization = %q", got)
			}
			return response(`{"success":true,"data":{"type":"GALGAME","id":14792,"title":{"original":"デート・ア・ライブ 蓮ディストピア","chinese":"约会大作战：莲反乌托邦","reading":null,"english":null},"aliases":[],"developers":[{"name":" 株式会社コンパイルハート ","person_id":null,"producer_id":10},{"name":"STING","person_id":null,"producer_id":11}],"covers":[],"release":{"date":"2020-09","precision":"MONTH","status":null},"intro":{"original":"intro","chinese":null,"chinese_machine_translated":false},"nsfw":false,"tags":[],"rating":{"average":8.4,"count":12,"distribution":[]}}}`)
		default:
			t.Fatalf("unexpected request: %s", req.URL.String())
			return nil, nil
		}
	})}

	result, err := NewHikarinagiInfoGetter(WithHTTPClient(client)).FetchMetadata("14792", "user-access-token")
	if err != nil {
		t.Fatalf("FetchMetadata returned error: %v", err)
	}
	if result.Game.Company != "株式会社コンパイルハート, STING" {
		t.Fatalf("Company = %q", result.Game.Company)
	}
	if result.Game.ReleaseDate != "2020-09" {
		t.Fatalf("ReleaseDate = %q", result.Game.ReleaseDate)
	}
	if result.Game.Rating != 8.4 {
		t.Fatalf("Rating = %v", result.Game.Rating)
	}
}

func TestHikarinagiGetterFollowsMergedResource(t *testing.T) {
	previousLimiter := sharedMetadataRateLimiter
	t.Cleanup(func() {
		sharedMetadataRateLimiter = previousLimiter
	})
	sharedMetadataRateLimiter = newMetadataRateLimiter(map[MetadataSource]MetadataRateLimitPolicy{})

	client := &http.Client{Transport: hikarinagiRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch {
		case strings.HasSuffix(req.URL.Path, "/v4/galgames/100"):
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(`{"success":false,"error":{"code":"WIKI_RESOURCE_MERGED","message":"resource merged","details":{"merged_into":200}}}`)),
				Request:    req,
			}, nil
		case strings.HasSuffix(req.URL.Path, "/v4/galgames/200"):
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(`{"success":true,"data":{"type":"GALGAME","id":200,"title":{"original":"Merged Title","chinese":"合并后标题"},"aliases":[],"developers":[{"name":"Key"}],"covers":[],"release":{"date":"2016","precision":"YEAR","status":null},"intro":{"original":null,"chinese":null,"chinese_machine_translated":false},"nsfw":false,"tags":[],"rating":{"average":null,"count":0,"distribution":[]}}}`)),
				Request:    req,
			}, nil
		default:
			t.Fatalf("unexpected request: %s", req.URL.String())
			return nil, nil
		}
	})}

	result, err := NewHikarinagiInfoGetter(WithHTTPClient(client)).FetchMetadata("100", "user-access-token")
	if err != nil {
		t.Fatalf("FetchMetadata returned error: %v", err)
	}
	if result.Game.SourceID != "200" || result.Game.Name != "合并后标题" || result.Game.ReleaseDate != "2016" {
		t.Fatalf("unexpected merged game result: %#v", result.Game)
	}
}

func TestHikarinagiGetterRequiresInjectedCredentials(t *testing.T) {
	previousClientID := version.HikarinagiOAuthClientID
	previousClientSecret := version.HikarinagiOAuthClientSecret
	t.Cleanup(func() {
		version.HikarinagiOAuthClientID = previousClientID
		version.HikarinagiOAuthClientSecret = previousClientSecret
		resetHikarinagiTokenCacheForTest()
	})
	version.HikarinagiOAuthClientID = ""
	version.HikarinagiOAuthClientSecret = ""
	resetHikarinagiTokenCacheForTest()

	_, err := NewHikarinagiInfoGetter().FetchMetadata("1", "")
	if err == nil || !strings.Contains(err.Error(), "requires injected OAuth client credentials") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func assertHikarinagiBearerToken(t *testing.T, req *http.Request) {
	t.Helper()
	if got := req.Header.Get("Authorization"); got != "Bearer test-access-token" {
		t.Fatalf("Authorization = %q", got)
	}
}

func resetHikarinagiTokenCacheForTest() {
	hikarinagiTokenCache.mu.Lock()
	defer hikarinagiTokenCache.mu.Unlock()
	hikarinagiTokenCache.clientID = ""
	hikarinagiTokenCache.clientSecret = ""
	hikarinagiTokenCache.token = ""
	hikarinagiTokenCache.expiresAt = time.Time{}
}
