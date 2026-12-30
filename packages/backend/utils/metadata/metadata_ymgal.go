package metadata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"lunabox/backend/common/enums"
	"lunabox/backend/models"
	"lunabox/backend/version"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// YmgalInfoGetter 获取月幕 Galgame 信息。
type YmgalInfoGetter struct {
	client *http.Client
	ctx    context.Context
}

func NewYmgalInfoGetter(options ...GetterOption) *YmgalInfoGetter {
	config := newGetterConfig(options)
	return &YmgalInfoGetter{client: config.client, ctx: config.ctx}
}

var _ Getter = (*YmgalInfoGetter)(nil)
var _ ListSearcher = (*YmgalInfoGetter)(nil)

const (
	ymgalAPIURL       = "https://www.ymgal.games/open/archive"
	ymgalTokenURL     = "https://www.ymgal.games/oauth/token"
	ymgalClientID     = "ymgal"
	ymgalClientSecret = "luna0327"
)

var ymgalTokenCache struct {
	token     string
	expiresAt time.Time
	mu        sync.Mutex
}

type ymgalTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	Scope       string `json:"scope"`
}

type ymgalGame struct {
	Gid          int64       `json:"gid"`
	Name         string      `json:"name"`
	ChineseName  string      `json:"chineseName"`
	Introduction string      `json:"introduction"`
	MainImg      string      `json:"mainImg"`
	ReleaseDate  string      `json:"releaseDate"`
	Score        interface{} `json:"score"`
	DeveloperID  int64       `json:"developerId"`
}

type ymgalResponse struct {
	Data    *ymgalData `json:"data"`
	Success *bool      `json:"success"`
	Code    int        `json:"code"`
	Msg     string     `json:"msg"`
}

type ymgalData struct {
	Game *ymgalGame `json:"game"`
}

type ymgalListItem struct {
	ID          json.Number `json:"id"`
	Name        string      `json:"name"`
	ChineseName string      `json:"chineseName"`
	ReleaseDate string      `json:"releaseDate"`
	OrgName     string      `json:"orgName"`
	MainImg     string      `json:"mainImg"`
}

type ymgalListData struct {
	Result []ymgalListItem `json:"result"`
}

type ymgalListResponse struct {
	Data    *ymgalListData `json:"data"`
	Success *bool          `json:"success"`
	Code    int            `json:"code"`
	Msg     string         `json:"msg"`
}

func (y YmgalInfoGetter) getAccessToken() (string, error) {
	ymgalTokenCache.mu.Lock()
	defer ymgalTokenCache.mu.Unlock()

	if ymgalTokenCache.token != "" && time.Now().UTC().Before(ymgalTokenCache.expiresAt) {
		return ymgalTokenCache.token, nil
	}

	params := url.Values{}
	params.Add("grant_type", "client_credentials")
	params.Add("client_id", ymgalClientID)
	params.Add("client_secret", ymgalClientSecret)
	params.Add("scope", "public")

	reqURL := fmt.Sprintf("%s?%s", ymgalTokenURL, params.Encode())
	req, err := http.NewRequestWithContext(metadataContext(y.ctx), "GET", reqURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", version.UserAgent())

	resp, err := doLimitedMetadataRequest(y.client, req, enums.Ymgal)
	if err != nil {
		return "", err
	}
	defer closeResponseBody(resp.Body)

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("ymgal token API returned status: %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var tokenResp ymgalTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", err
	}

	ymgalTokenCache.token = tokenResp.AccessToken
	ymgalTokenCache.expiresAt = time.Now().UTC().Add(time.Duration(tokenResp.ExpiresIn)*time.Second - 60*time.Second)
	return ymgalTokenCache.token, nil
}

func (y YmgalInfoGetter) invalidateToken() {
	ymgalTokenCache.mu.Lock()
	defer ymgalTokenCache.mu.Unlock()
	ymgalTokenCache.token = ""
	ymgalTokenCache.expiresAt = time.Time{}
}

func (y YmgalInfoGetter) FetchMetadata(id string, token string) (MetadataResult, error) {
	accessToken, err := y.getAccessToken()
	if err != nil {
		return MetadataResult{}, fmt.Errorf("failed to get access token: %w", err)
	}

	reqURL := fmt.Sprintf("%s?gid=%s", ymgalAPIURL, id)
	req, err := http.NewRequestWithContext(metadataContext(y.ctx), "GET", reqURL, nil)
	if err != nil {
		return MetadataResult{}, err
	}

	req.Header.Set("User-Agent", version.UserAgent())
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("version", "1")
	req.Header.Set("Accept", "application/json;charset=utf-8")

	bodyBytes, err := y.doAuthorizedRequest(req)
	if err != nil {
		return MetadataResult{}, err
	}

	var ymgalResp ymgalResponse
	if err := json.Unmarshal(bodyBytes, &ymgalResp); err != nil {
		return MetadataResult{}, err
	}
	if ymgalResp.Success != nil && !*ymgalResp.Success {
		return MetadataResult{}, fmt.Errorf("ymgal API error: %s (code: %d)", ymgalResp.Msg, ymgalResp.Code)
	}
	if ymgalResp.Data == nil || ymgalResp.Data.Game == nil {
		return MetadataResult{}, fmt.Errorf("ymgal API returned no game data, body: %s", string(bodyBytes))
	}

	game, err := y.convertToModel(ymgalResp.Data.Game)
	if err != nil {
		return MetadataResult{}, err
	}
	return MetadataResult{Game: game}, nil
}

func (y YmgalInfoGetter) FetchMetadataByName(name string, token string) (MetadataResult, error) {
	accessToken, err := y.getAccessToken()
	if err != nil {
		return MetadataResult{}, fmt.Errorf("failed to get access token: %w", err)
	}

	searchURL := fmt.Sprintf("%s/search-game", ymgalAPIURL)
	params := url.Values{}
	params.Add("mode", "accurate")
	params.Add("keyword", name)
	params.Add("similarity", "70")

	req, err := http.NewRequestWithContext(metadataContext(y.ctx), "GET", fmt.Sprintf("%s?%s", searchURL, params.Encode()), nil)
	if err != nil {
		return MetadataResult{}, err
	}
	req.Header.Set("User-Agent", version.UserAgent())
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("version", "1")
	req.Header.Set("Accept", "application/json;charset=utf-8")

	bodyBytes, err := y.doAuthorizedRequest(req)
	if err != nil {
		return MetadataResult{}, err
	}

	var ymgalResp ymgalResponse
	if err := json.Unmarshal(bodyBytes, &ymgalResp); err != nil {
		return MetadataResult{}, err
	}
	if ymgalResp.Success != nil && !*ymgalResp.Success {
		return MetadataResult{}, fmt.Errorf("ymgal API error: %s (code: %d)", ymgalResp.Msg, ymgalResp.Code)
	}
	if ymgalResp.Data == nil || ymgalResp.Data.Game == nil {
		return MetadataResult{}, fmt.Errorf("ymgal API returned no game data, body: %s", string(bodyBytes))
	}

	game, err := y.convertToModel(ymgalResp.Data.Game)
	if err != nil {
		return MetadataResult{}, err
	}
	return MetadataResult{Game: game}, nil
}

func (y YmgalInfoGetter) SearchMetadataList(name string, token string, limit int) ([]SearchListItem, error) {
	keyword := strings.TrimSpace(name)
	if keyword == "" {
		return nil, fmt.Errorf("ymgal search keyword is empty")
	}
	limit = clampSearchListLimit(limit)

	accessToken, err := y.getAccessToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get access token: %w", err)
	}

	searchURL := fmt.Sprintf("%s/search-game", ymgalAPIURL)
	params := url.Values{}
	params.Add("mode", "list")
	params.Add("keyword", keyword)
	params.Add("pageNum", "1")
	params.Add("pageSize", strconv.Itoa(limit))

	req, err := http.NewRequestWithContext(metadataContext(y.ctx), "GET", fmt.Sprintf("%s?%s", searchURL, params.Encode()), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", version.UserAgent())
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("version", "1")
	req.Header.Set("Accept", "application/json;charset=utf-8")

	bodyBytes, err := y.doAuthorizedRequest(req)
	if err != nil {
		return nil, err
	}

	var listResp ymgalListResponse
	if err := json.Unmarshal(bodyBytes, &listResp); err != nil {
		return nil, err
	}
	if listResp.Success != nil && !*listResp.Success {
		return nil, fmt.Errorf("ymgal API error: %s (code: %d)", listResp.Msg, listResp.Code)
	}
	if listResp.Data == nil || len(listResp.Data.Result) == 0 {
		return []SearchListItem{}, nil
	}

	items := make([]SearchListItem, 0, len(listResp.Data.Result))
	seen := make(map[string]struct{}, len(listResp.Data.Result))
	for _, entry := range listResp.Data.Result {
		id := strings.TrimSpace(entry.ID.String())
		if id == "" || id == "0" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		displayName := strings.TrimSpace(entry.ChineseName)
		if displayName == "" {
			displayName = strings.TrimSpace(entry.Name)
		}
		if displayName == "" {
			continue
		}
		items = append(items, SearchListItem{
			Source:      enums.Ymgal,
			SourceID:    id,
			Name:        displayName,
			SubName:     distinctSubName(displayName, entry.Name),
			Company:     strings.TrimSpace(entry.OrgName),
			ReleaseDate: strings.TrimSpace(entry.ReleaseDate),
			CoverURL:    strings.TrimSpace(entry.MainImg),
		})
		if len(items) >= limit {
			break
		}
	}
	return items, nil
}

func (y YmgalInfoGetter) doAuthorizedRequest(req *http.Request) ([]byte, error) {
	currentReq := req
	authRefreshed := false
	rateRetried := false

	for {
		statusCode, _, bodyBytes, err := doLimitedMetadataRequestBody(y.client, currentReq, enums.Ymgal)
		if err != nil {
			return nil, err
		}

		if statusCode == http.StatusUnauthorized && !authRefreshed {
			y.invalidateToken()

			accessToken, err := y.getAccessToken()
			if err != nil {
				return nil, fmt.Errorf("failed to refresh access token: %w", err)
			}

			retryReq, err := cloneMetadataRequest(currentReq)
			if err != nil {
				return nil, err
			}
			retryReq.Header.Set("Authorization", "Bearer "+accessToken)
			currentReq = retryReq
			authRefreshed = true
			continue
		}

		if statusCode != http.StatusOK {
			return nil, fmt.Errorf("ymgal API returned status: %d, body: %s", statusCode, string(bodyBytes))
		}

		if isYMGalRateLimitBody(bodyBytes) {
			if rateRetried {
				return nil, fmt.Errorf("ymgal API remained rate limited after retry, body: %s", strings.TrimSpace(string(bodyBytes)))
			}
			if err := waitForMetadataRateLimitRetry(currentReq.Context(), enums.Ymgal, ""); err != nil {
				return nil, err
			}
			retryReq, err := cloneMetadataRequest(currentReq)
			if err != nil {
				return nil, err
			}
			currentReq = retryReq
			rateRetried = true
			continue
		}

		return bodyBytes, nil
	}
}

func isYMGalRateLimitBody(bodyBytes []byte) bool {
	var resp struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(bodyBytes, &resp); err != nil {
		return false
	}
	return resp.Code == http.StatusTooManyRequests
}

func (y YmgalInfoGetter) convertToModel(g *ymgalGame) (models.Game, error) {
	name := g.ChineseName
	if name == "" {
		name = g.Name
	}

	return models.Game{
		Name:           name,
		Aliases:        normalizeMetadataAliases(name, []string{g.Name, g.ChineseName}),
		CoverURL:       g.MainImg,
		CoverSourceURL: g.MainImg,
		Company:        "",
		Summary:        g.Introduction,
		Rating:         normalizeTenPointRating(parseYmgalScore(g.Score)),
		ReleaseDate:    strings.TrimSpace(g.ReleaseDate),
		SourceType:     enums.Ymgal,
		SourceID:       strconv.FormatInt(g.Gid, 10),
		CachedAt:       time.Now(),
	}, nil
}

func parseYmgalScore(raw interface{}) float64 {
	switch v := raw.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case json.Number:
		if score, err := v.Float64(); err == nil {
			return score
		}
	case string:
		if score, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
			return score
		}
	}
	return 0
}
