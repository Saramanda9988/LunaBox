package metadata

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"lunabox/backend/common/enums"
	"lunabox/backend/models"
	"lunabox/backend/version"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type BangumiInfoGetter struct {
	client      *http.Client
	ctx         context.Context
	tagLimit    int
	coverSource enums.MetadataCoverSource
}

func NewBangumiInfoGetter(options ...GetterOption) *BangumiInfoGetter {
	config := newGetterConfig(options)
	return &BangumiInfoGetter{
		client:      config.client,
		ctx:         config.ctx,
		tagLimit:    config.tagLimit,
		coverSource: config.bangumiCoverSource,
	}
}

var _ Getter = (*BangumiInfoGetter)(nil)
var _ ListSearcher = (*BangumiInfoGetter)(nil)
var _ CandidateListGetter = (*BangumiInfoGetter)(nil)

const bangumiIDQueryAPIURL = "https://api.bgm.tv/v0/subjects"

var ErrBangumiUnauthorized = errors.New("bangumi unauthorized")

func IsBangumiUnauthorizedError(err error) bool {
	return errors.Is(err, ErrBangumiUnauthorized)
}

type bangumiImages struct {
	Large  string `json:"large"`
	Common string `json:"common"`
	Medium string `json:"medium"`
	Small  string `json:"small"`
	Grid   string `json:"grid"`
}

type bangumiInfoboxItem struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}

type bangumiRating struct {
	Rank  int            `json:"rank"`
	Total int            `json:"total"`
	Count map[string]int `json:"count"`
	Score float64        `json:"score"`
}

type bangumiCollection struct {
	Wish    int `json:"wish"`
	Collect int `json:"collect"`
	Doing   int `json:"doing"`
	OnHold  int `json:"on_hold"`
	Dropped int `json:"dropped"`
}

type bangumiTag struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type bangumiResponse struct {
	ID            int                  `json:"id"`
	Type          int                  `json:"type"`
	Name          string               `json:"name"`
	NameCN        string               `json:"name_cn"`
	Summary       string               `json:"summary"`
	Series        bool                 `json:"series"`
	NSFW          bool                 `json:"nsfw"`
	Locked        bool                 `json:"locked"`
	Date          string               `json:"date"`
	Platform      string               `json:"platform"`
	Images        bangumiImages        `json:"images"`
	Infobox       []bangumiInfoboxItem `json:"infobox"`
	Volumes       int                  `json:"volumes"`
	Eps           int                  `json:"eps"`
	TotalEpisodes int                  `json:"total_episodes"`
	Rating        bangumiRating        `json:"rating"`
	Collection    bangumiCollection    `json:"collection"`
	MetaTags      []string             `json:"meta_tags"`
	Tags          []bangumiTag         `json:"tags"`
}

func (b BangumiInfoGetter) FetchMetadata(id string, token string) (MetadataResult, error) {
	if token == "" {
		return MetadataResult{}, errors.New("bangumi API requires Bearer token")
	}

	reqURL := fmt.Sprintf("%s/%s", bangumiIDQueryAPIURL, id)
	req, err := http.NewRequestWithContext(metadataContext(b.ctx), "GET", reqURL, nil)
	if err != nil {
		return MetadataResult{}, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Header.Set("User-Agent", version.UserAgent())

	resp, err := doLimitedMetadataRequest(b.client, req, enums.Bangumi)
	if err != nil {
		return MetadataResult{}, err
	}
	defer closeResponseBody(resp.Body)

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		if resp.StatusCode == http.StatusUnauthorized {
			return MetadataResult{}, fmt.Errorf("%w: %s", ErrBangumiUnauthorized, strings.TrimSpace(string(bodyBytes)))
		}
		return MetadataResult{}, fmt.Errorf("bangumi API returned status: %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var bangumiResp bangumiResponse
	if err := json.NewDecoder(resp.Body).Decode(&bangumiResp); err != nil {
		return MetadataResult{}, err
	}

	if bangumiResp.Type != 4 { // 4 代表游戏
		return MetadataResult{}, errors.New("the provided ID does not correspond to a game")
	}

	return b.metadataResultFromResponse(bangumiResp), nil
}

func (b BangumiInfoGetter) FetchMetadataByName(name string, token string) (MetadataResult, error) {
	results, err := b.FetchMetadataCandidatesByName(name, token)
	if err != nil {
		return MetadataResult{}, err
	}
	return results[0], nil
}

func (b BangumiInfoGetter) FetchMetadataCandidatesByName(name string, token string) ([]MetadataResult, error) {
	gameCandidates, err := b.searchSubjects(name, token, metadataSearchCandidateLimit)
	if err != nil {
		return nil, err
	}
	if len(gameCandidates) == 0 {
		return nil, errors.New("no results found")
	}

	candidateNames := make([][]string, len(gameCandidates))
	for i, item := range gameCandidates {
		candidateNames[i] = []string{item.NameCN, item.Name}
	}
	indexes := exactMetadataCandidateIndexes(name, candidateNames)
	if len(indexes) == 0 {
		indexes = []int{0}
	}

	results := make([]MetadataResult, 0, len(indexes))
	for _, index := range indexes {
		results = append(results, b.metadataResultFromResponse(gameCandidates[index]))
	}
	return results, nil
}

func (b BangumiInfoGetter) SearchMetadataList(name string, token string, limit int) ([]SearchListItem, error) {
	keyword := strings.TrimSpace(name)
	if keyword == "" {
		return nil, errors.New("bangumi search keyword is empty")
	}
	limit = clampSearchListLimit(limit)
	gameCandidates, err := b.searchSubjects(keyword, token, limit)
	if err != nil {
		return nil, err
	}
	return b.searchListItemsFromSubjects(gameCandidates), nil
}

func (b BangumiInfoGetter) FetchMetadataCandidatesWithList(name string, token string, listLimit int) ([]MetadataResult, []SearchListItem, error) {
	keyword := strings.TrimSpace(name)
	if keyword == "" {
		return nil, nil, errors.New("bangumi search keyword is empty")
	}
	limit := clampSearchListLimit(listLimit)
	gameCandidates, err := b.searchSubjects(keyword, token, limit)
	if err != nil {
		return nil, nil, err
	}
	listItems := b.searchListItemsFromSubjects(gameCandidates)
	if len(gameCandidates) == 0 {
		return nil, listItems, nil
	}

	top := min(len(gameCandidates), metadataSearchCandidateLimit)
	candidateNames := make([][]string, top)
	for i := 0; i < top; i++ {
		candidateNames[i] = []string{gameCandidates[i].NameCN, gameCandidates[i].Name}
	}
	indexes := exactMetadataCandidateIndexes(keyword, candidateNames)
	if len(indexes) == 0 {
		indexes = []int{0}
	}
	results := make([]MetadataResult, 0, len(indexes))
	for _, index := range indexes {
		results = append(results, b.metadataResultFromResponse(gameCandidates[index]))
	}
	return results, listItems, nil
}

func (b BangumiInfoGetter) searchListItemsFromSubjects(gameCandidates []bangumiResponse) []SearchListItem {
	items := make([]SearchListItem, 0, len(gameCandidates))
	seen := make(map[int]struct{}, len(gameCandidates))
	for _, subject := range gameCandidates {
		if subject.ID <= 0 {
			continue
		}
		if _, ok := seen[subject.ID]; ok {
			continue
		}
		seen[subject.ID] = struct{}{}
		res := b.metadataResultFromResponse(subject)
		items = append(items, SearchListItem{
			Source:      enums.Bangumi,
			SourceID:    res.Game.SourceID,
			Name:        res.Game.Name,
			SubName:     distinctSubName(res.Game.Name, subject.Name),
			Company:     res.Game.Company,
			ReleaseDate: res.Game.ReleaseDate,
			CoverURL:    res.Game.CoverURL,
			Full:        &res,
		})
	}
	return items
}

func (b BangumiInfoGetter) searchSubjects(name string, token string, limit int) ([]bangumiResponse, error) {
	if token == "" {
		return nil, errors.New("bangumi API requires Bearer token")
	}

	searchURL := "https://api.bgm.tv/v0/search/subjects"

	params := url.Values{}
	params.Add("limit", strconv.Itoa(limit))
	params.Add("offset", "0")
	fullURL := fmt.Sprintf("%s?%s", searchURL, params.Encode())

	reqBody := map[string]interface{}{
		"keyword": name,
		"sort":    "rank",
		"filter": map[string]interface{}{
			"type": []int{4},
			"nsfw": true,
		},
	}
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(metadataContext(b.ctx), "POST", fullURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Header.Set("User-Agent", version.UserAgent())
	req.Header.Set("Content-Type", "application/json")

	resp, err := doLimitedMetadataRequest(b.client, req, enums.Bangumi)
	if err != nil {
		return nil, err
	}
	defer closeResponseBody(resp.Body)

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		if resp.StatusCode == http.StatusUnauthorized {
			return nil, fmt.Errorf("%w: %s", ErrBangumiUnauthorized, strings.TrimSpace(string(bodyBytes)))
		}
		return nil, fmt.Errorf("bangumi search API returned status: %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var searchResp struct {
		Data []bangumiResponse `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return nil, err
	}

	gameCandidates := make([]bangumiResponse, 0, min(len(searchResp.Data), limit))
	for _, item := range searchResp.Data {
		if len(gameCandidates) >= limit {
			break
		}
		if item.Type != 4 {
			continue
		}
		gameCandidates = append(gameCandidates, item)
	}
	return gameCandidates, nil
}

func (b BangumiInfoGetter) metadataResultFromResponse(bangumiResp bangumiResponse) MetadataResult {
	company := b.extractCompanyFromInfobox(bangumiResp.Infobox)
	gameName := strings.TrimSpace(bangumiResp.NameCN)
	if gameName == "" {
		gameName = strings.TrimSpace(bangumiResp.Name)
	}
	coverURL := bangumiResp.Images.Large
	if coverURL == "" {
		coverURL = bangumiResp.Images.Common
	}
	coverURL = resolveMetadataCoverURL(enums.Bangumi, b.coverSource, coverURL)

	return MetadataResult{
		Game: models.Game{
			Name:           gameName,
			Aliases:        buildBangumiAliases(bangumiResp, gameName),
			CoverURL:       coverURL,
			CoverSourceURL: coverURL,
			Company:        company,
			Summary:        bangumiResp.Summary,
			Rating:         normalizeTenPointRating(bangumiResp.Rating.Score),
			ReleaseDate:    strings.TrimSpace(bangumiResp.Date),
			IsNSFW:         bangumiResp.NSFW,
			SourceType:     enums.Bangumi,
			SourceID:       strconv.Itoa(bangumiResp.ID),
			CachedAt:       time.Now(),
		},
		Tags: extractBangumiTags(bangumiResp.Tags, b.tagLimit),
	}
}

func buildBangumiAliases(subject bangumiResponse, displayName string) []string {
	titles := []string{subject.Name, subject.NameCN}
	return normalizeMetadataAliases(displayName, titles, extractBangumiInfoboxAliases(subject.Infobox))
}

func extractBangumiInfoboxAliases(infobox []bangumiInfoboxItem) []string {
	aliases := make([]string, 0)
	for _, item := range infobox {
		key := strings.ToLower(strings.TrimSpace(item.Key))
		if !strings.Contains(key, "别名") &&
			!strings.Contains(key, "別名") &&
			key != "alias" && key != "aliases" {
			continue
		}
		aliases = append(aliases, bangumiInfoboxStrings(item.Value)...)
	}
	return aliases
}

func bangumiInfoboxStrings(value interface{}) []string {
	switch typed := value.(type) {
	case string:
		return []string{typed}
	case []interface{}:
		values := make([]string, 0, len(typed))
		for _, item := range typed {
			values = append(values, bangumiInfoboxStrings(item)...)
		}
		return values
	case map[string]interface{}:
		if nested, exists := typed["v"]; exists {
			return bangumiInfoboxStrings(nested)
		}
	}
	return nil
}

// extractBangumiTags 从 Bangumi tag 列表中提取 TagItem。
// 规则：保留全部非空 tag，按 count 降序，weight = count/max(count)。
func extractBangumiTags(tags []bangumiTag, limit int) []TagItem {
	if limit == 0 {
		return nil
	}

	var filtered []bangumiTag
	for _, t := range tags {
		if strings.TrimSpace(t.Name) == "" {
			continue
		}
		filtered = append(filtered, t)
	}
	if len(filtered) == 0 {
		return nil
	}

	// 按 count 降序排序
	for i := 0; i < len(filtered)-1; i++ {
		for j := i + 1; j < len(filtered); j++ {
			if filtered[j].Count > filtered[i].Count {
				filtered[i], filtered[j] = filtered[j], filtered[i]
			}
		}
	}

	filtered = filtered[:tagItemsCapacity(len(filtered), limit)]

	maxCount := filtered[0].Count
	result := make([]TagItem, 0, len(filtered))
	for _, t := range filtered {
		weight := 1.0
		if maxCount > 0 {
			weight = float64(t.Count) / float64(maxCount)
		}
		result = append(result, TagItem{
			Name:      t.Name,
			Source:    "bangumi",
			Weight:    weight,
			IsSpoiler: false,
		})
		if hasReachedTagLimit(len(result), limit) {
			break
		}
	}
	return result
}

// extractCompanyFromInfobox 从 infobox 中提取开发商信息
func (b BangumiInfoGetter) extractCompanyFromInfobox(infobox []bangumiInfoboxItem) string {
	for _, item := range infobox {
		// 查找开发商相关的字段
		if strings.Contains(item.Key, "开发商") || strings.Contains(item.Key, "开发") {
			switch v := item.Value.(type) {
			case string:
				return v
			case []interface{}:
				// 如果是数组，尝试提取第一个值
				if len(v) > 0 {
					if str, ok := v[0].(string); ok {
						return str
					}
					// 处理可能的对象格式 {"v": "value"}
					if obj, ok := v[0].(map[string]interface{}); ok {
						if val, exists := obj["v"]; exists {
							if str, ok := val.(string); ok {
								return str
							}
						}
					}
				}
			}
		}
	}
	return ""
}
