package metadata

import (
	"context"
	"errors"
	"fmt"
	"io"
	"lunabox/backend/common/enums"
	"lunabox/backend/models"
	"lunabox/backend/version"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type ErogameScapeInfoGetter struct {
	client   *http.Client
	ctx      context.Context
	baseURL  string
	tagLimit int
}

func NewErogameScapeInfoGetter(options ...GetterOption) *ErogameScapeInfoGetter {
	config := newGetterConfig(options)
	return &ErogameScapeInfoGetter{
		client:   config.client,
		ctx:      config.ctx,
		baseURL:  config.erogameScapeBaseURL,
		tagLimit: config.tagLimit,
	}
}

func newErogameScapeInfoGetterWithBaseURL(baseURL string, options ...GetterOption) *ErogameScapeInfoGetter {
	config := newGetterConfig(options)
	return &ErogameScapeInfoGetter{
		client:   config.client,
		ctx:      config.ctx,
		baseURL:  strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		tagLimit: config.tagLimit,
	}
}

var _ Getter = (*ErogameScapeInfoGetter)(nil)
var _ ListSearcher = (*ErogameScapeInfoGetter)(nil)
var _ CandidateListGetter = (*ErogameScapeInfoGetter)(nil)

const DefaultErogameScapeBaseURL = "https://erogamescape.org/~ap2/ero/toukei_kaiseki"

var erogamescapeGameQueryRegex = regexp.MustCompile(`(?i)(?:\?|&|#|/)game=(\d+)`)

type erogamescapeSearchItem struct {
	ID          string
	Name        string
	Company     string
	ReleaseDate string
}

func (e ErogameScapeInfoGetter) FetchMetadata(id string, token string) (MetadataResult, error) {
	normalizedID, ok := NormalizeErogameScapeID(id)
	if !ok {
		return MetadataResult{}, fmt.Errorf("invalid ErogameScape ID format: %s", id)
	}

	doc, err := e.fetchDocument("/game.php", url.Values{"game": {normalizedID}})
	if err != nil {
		return MetadataResult{}, err
	}
	return parseErogameScapeMetadataDocumentWithBaseURL(doc, normalizedID, e.tagLimit, e.resolvedBaseURL())
}

func (e ErogameScapeInfoGetter) FetchMetadataByName(name string, token string) (MetadataResult, error) {
	results, err := e.FetchMetadataCandidatesByName(name, token)
	if err != nil {
		return MetadataResult{}, err
	}
	return results[0], nil
}

func (e ErogameScapeInfoGetter) FetchMetadataCandidatesByName(name string, token string) ([]MetadataResult, error) {
	keyword := strings.TrimSpace(name)
	if keyword == "" {
		return nil, errors.New("erogamescape search name is empty")
	}

	items, err := e.searchByName(keyword)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, errors.New("no results found")
	}

	limit := len(items)
	if limit > metadataSearchCandidateLimit {
		limit = metadataSearchCandidateLimit
	}
	candidateNames := make([][]string, limit)
	for index := 0; index < limit; index++ {
		candidateNames[index] = []string{items[index].Name}
	}
	indexes := exactMetadataCandidateIndexes(keyword, candidateNames)
	if len(indexes) == 0 {
		best := pickBestErogameScapeSearchItem(items[:limit], keyword)
		for index := 0; index < limit; index++ {
			if items[index].ID == best.ID {
				indexes = []int{index}
				break
			}
		}
	}

	results := make([]MetadataResult, 0, len(indexes))
	seenIDs := make(map[string]struct{}, len(indexes))
	var lastErr error
	for _, index := range indexes {
		id := items[index].ID
		if id == "" {
			continue
		}
		if _, exists := seenIDs[id]; exists {
			continue
		}
		result, fetchErr := e.FetchMetadata(id, "")
		if fetchErr != nil {
			lastErr = fetchErr
			continue
		}
		seenIDs[id] = struct{}{}
		results = append(results, result)
	}
	if len(results) > 0 {
		return results, nil
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, errors.New("no results found")
}

func (e ErogameScapeInfoGetter) SearchMetadataList(name string, token string, limit int) ([]SearchListItem, error) {
	keyword := strings.TrimSpace(name)
	if keyword == "" {
		return nil, errors.New("erogamescape search name is empty")
	}
	limit = clampSearchListLimit(limit)

	rawItems, err := e.searchByName(keyword)
	if err != nil {
		return nil, err
	}
	return erogamescapeSearchListItems(rawItems, limit), nil
}

func (e ErogameScapeInfoGetter) FetchMetadataCandidatesWithList(name string, token string, listLimit int) ([]MetadataResult, []SearchListItem, error) {
	keyword := strings.TrimSpace(name)
	if keyword == "" {
		return nil, nil, errors.New("erogamescape search name is empty")
	}
	listLimit = clampSearchListLimit(listLimit)

	rawItems, err := e.searchByName(keyword)
	if err != nil {
		return nil, nil, err
	}
	listItems := erogamescapeSearchListItems(rawItems, listLimit)
	if len(rawItems) == 0 {
		return nil, listItems, nil
	}

	top := min(len(rawItems), metadataSearchCandidateLimit)
	candidateNames := make([][]string, top)
	for index := 0; index < top; index++ {
		candidateNames[index] = []string{rawItems[index].Name}
	}
	indexes := exactMetadataCandidateIndexes(keyword, candidateNames)
	if len(indexes) == 0 {
		best := pickBestErogameScapeSearchItem(rawItems[:top], keyword)
		for index := 0; index < top; index++ {
			if rawItems[index].ID == best.ID {
				indexes = []int{index}
				break
			}
		}
	}

	results := make([]MetadataResult, 0, len(indexes))
	seenIDs := make(map[string]struct{}, len(indexes))
	for _, index := range indexes {
		id := rawItems[index].ID
		if id == "" {
			continue
		}
		if _, exists := seenIDs[id]; exists {
			continue
		}
		result, fetchErr := e.FetchMetadata(id, "")
		if fetchErr != nil {
			continue
		}
		seenIDs[id] = struct{}{}
		results = append(results, result)
	}
	return results, listItems, nil
}

func erogamescapeSearchListItems(rawItems []erogamescapeSearchItem, limit int) []SearchListItem {
	items := make([]SearchListItem, 0, min(len(rawItems), limit))
	seen := make(map[string]struct{}, len(rawItems))
	for _, item := range rawItems {
		if item.ID == "" || item.Name == "" {
			continue
		}
		if _, ok := seen[item.ID]; ok {
			continue
		}
		seen[item.ID] = struct{}{}
		items = append(items, SearchListItem{
			Source:      enums.ErogameScape,
			SourceID:    item.ID,
			Name:        item.Name,
			Company:     item.Company,
			ReleaseDate: item.ReleaseDate,
		})
		if len(items) >= limit {
			break
		}
	}
	return items
}

func NormalizeErogameScapeID(raw string) (string, bool) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", false
	}

	if match := erogamescapeGameQueryRegex.FindStringSubmatch(value); len(match) == 2 {
		return strings.TrimLeft(match[1], "0"), strings.TrimLeft(match[1], "0") != ""
	}

	if parsedURL, err := url.Parse(value); err == nil {
		if gameID := parsedURL.Query().Get("game"); gameID != "" {
			return normalizeNumericID(gameID)
		}
	}

	return normalizeNumericID(value)
}

func normalizeNumericID(value string) (string, bool) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", false
	}
	for _, r := range trimmed {
		if r < '0' || r > '9' {
			return "", false
		}
	}
	normalized := strings.TrimLeft(trimmed, "0")
	if normalized == "" {
		return "", false
	}
	return normalized, true
}

func (e ErogameScapeInfoGetter) searchByName(keyword string) ([]erogamescapeSearchItem, error) {
	doc, err := e.fetchDocument("/kensaku.php", url.Values{
		"category":      {"game"},
		"word_category": {"name"},
		"mode":          {"normal"},
		"word":          {keyword},
	})
	if err != nil {
		return nil, err
	}

	return parseErogameScapeSearchDocument(doc), nil
}

func (e ErogameScapeInfoGetter) fetchDocument(path string, params url.Values) (*goquery.Document, error) {
	baseURL := e.resolvedBaseURL()
	reqURL := baseURL + path
	if len(params) > 0 {
		reqURL += "?" + params.Encode()
	}

	req, err := http.NewRequestWithContext(metadataContext(e.ctx), http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", version.UserAgent())
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "ja,en;q=0.8")
	req.Header.Set("Referer", baseURL)

	resp, err := doLimitedMetadataRequest(e.client, req, enums.ErogameScape)
	if err != nil {
		return nil, err
	}
	defer closeResponseBody(resp.Body)

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erogamescape returned status: %d, body: %s", resp.StatusCode, strings.TrimSpace(string(bodyBytes)))
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(bodyBytes)))
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (e ErogameScapeInfoGetter) resolvedBaseURL() string {
	baseURL := strings.TrimRight(strings.TrimSpace(e.baseURL), "/")
	if baseURL == "" {
		return DefaultErogameScapeBaseURL
	}
	return baseURL
}

func parseErogameScapeSearchDocument(doc *goquery.Document) []erogamescapeSearchItem {
	items := make([]erogamescapeSearchItem, 0)
	positionMap := map[string]int{
		"name":        0,
		"brand":       1,
		"releaseDate": 2,
	}

	doc.Find("#result tr").Each(func(index int, row *goquery.Selection) {
		if index == 0 {
			row.Find("th").Each(func(column int, cell *goquery.Selection) {
				switch cleanMetadataText(cell.Text()) {
				case "ゲーム名":
					positionMap["name"] = column
				case "ブランド名":
					positionMap["brand"] = column
				case "発売日":
					positionMap["releaseDate"] = column
				}
			})
			return
		}

		cells := row.Find("td")
		nameCell := cells.Eq(positionMap["name"])
		nameLink := nameCell.Find("a").First()
		name := cleanMetadataText(nameLink.Text() + nameCell.Find("span").First().Text())
		id, ok := NormalizeErogameScapeID(nameLink.AttrOr("href", ""))
		if !ok || name == "" {
			return
		}
		company := cleanMetadataText(cells.Eq(positionMap["brand"]).Text())
		releaseDate := normalizeErogameScapeDate(cells.Eq(positionMap["releaseDate"]).Text())
		items = append(items, erogamescapeSearchItem{
			ID:          id,
			Name:        name,
			Company:     company,
			ReleaseDate: releaseDate,
		})
	})

	return items
}

func parseErogameScapeMetadataDocument(doc *goquery.Document, sourceID string) (MetadataResult, error) {
	return parseErogameScapeMetadataDocumentWithTagLimit(doc, sourceID, defaultMetadataTagLimit)
}

func parseErogameScapeMetadataDocumentWithTagLimit(doc *goquery.Document, sourceID string, tagLimit int) (MetadataResult, error) {
	return parseErogameScapeMetadataDocumentWithBaseURL(doc, sourceID, tagLimit, DefaultErogameScapeBaseURL)
}

func parseErogameScapeMetadataDocumentWithBaseURL(doc *goquery.Document, sourceID string, tagLimit int, baseURL string) (MetadataResult, error) {
	title := cleanMetadataText(doc.Find("div#soft-title > span.bold").First().Text())
	if title == "" {
		title = cleanMetadataText(doc.Find("#soft-title .bold").First().Text())
	}
	if title == "" {
		return MetadataResult{}, fmt.Errorf("erogamescape page returned empty game name for id: %s", sourceID)
	}

	coverURL := resolveErogameScapeAssetURL(doc.Find("div#main_image img").First().AttrOr("src", ""), baseURL)
	game := models.Game{
		Name:           title,
		CoverURL:       coverURL,
		CoverSourceURL: coverURL,
		Company:        cleanMetadataText(doc.Find("tr#brand > td").First().Text()),
		ReleaseDate:    normalizeErogameScapeDate(doc.Find("tr#sellday > td").First().Text()),
		Rating:         extractErogameScapeRating(doc),
		SourceType:     enums.ErogameScape,
		SourceID:       sourceID,
		CachedAt:       time.Now(),
	}

	return MetadataResult{Game: game, Tags: extractErogameScapeTags(doc, tagLimit)}, nil
}

func resolveErogameScapeAssetURL(rawURL string, baseURL string) string {
	configuredBaseURL := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if configuredBaseURL == "" {
		configuredBaseURL = DefaultErogameScapeBaseURL
	}

	trimmedURL := strings.TrimSpace(rawURL)
	if strings.HasPrefix(trimmedURL, DefaultErogameScapeBaseURL) {
		trimmedURL = configuredBaseURL + strings.TrimPrefix(trimmedURL, DefaultErogameScapeBaseURL)
	}
	return normalizeSourceURL(trimmedURL, configuredBaseURL)
}

func extractErogameScapeRating(doc *goquery.Document) float64 {
	selectors := []string{
		"tr#median > td",
		"tr#average > td",
		"#median",
		"#average",
	}
	for _, selector := range selectors {
		if rating := parseErogameScapeRating(doc.Find(selector).First().Text()); rating > 0 {
			return rating
		}
	}

	var rating float64
	doc.Find("tr").EachWithBreak(func(_ int, row *goquery.Selection) bool {
		label := cleanMetadataText(row.Find("th").First().Text())
		if strings.Contains(label, "中央値") || strings.Contains(label, "平均値") {
			rating = parseErogameScapeRating(row.Find("td").First().Text())
			return rating <= 0
		}
		return true
	})
	return rating
}

func parseErogameScapeRating(raw string) float64 {
	text := cleanMetadataText(raw)
	if text == "" {
		return 0
	}
	match := regexp.MustCompile(`\d+(?:\.\d+)?`).FindString(text)
	if match == "" {
		return 0
	}
	value, err := strconv.ParseFloat(match, 64)
	if err != nil {
		return 0
	}
	return normalizeTenPointRating(value)
}

func normalizeErogameScapeDate(raw string) string {
	return normalizeJapaneseDate(raw)
}

func extractErogameScapeTags(doc *goquery.Document, limit int) []TagItem {
	names := make([]string, 0, 24)
	if nsfwCell := cleanMetadataText(doc.Find("tr#erogame > td").First().Text()); nsfwCell != "" {
		for _, token := range []string{"18禁", "非18禁", "抜きゲー", "非抜きゲー", "和姦もの", "陵辱もの", "どちらともいえない"} {
			if strings.Contains(nsfwCell, token) {
				names = append(names, token)
			}
		}
	}

	allowedHeaders := map[string]struct{}{
		"公式ジャンル":   {},
		"ジャンル":     {},
		"タグ":       {},
		"シチュエーション": {},
		"エロシーン":    {},
	}
	doc.Find("table#att_pov_table tr").Each(func(_ int, row *goquery.Selection) {
		header := cleanMetadataText(row.Find("th").First().Text())
		if _, ok := allowedHeaders[header]; !ok {
			return
		}
		row.Find("td a").Each(func(_ int, link *goquery.Selection) {
			names = append(names, cleanMetadataText(link.Text()))
		})
	})

	return buildTagItems(names, "erogamescape", limit)
}

func pickBestErogameScapeSearchItem(items []erogamescapeSearchItem, query string) erogamescapeSearchItem {
	if len(items) == 0 {
		return erogamescapeSearchItem{}
	}

	normalizedQuery := normalizeSteamSearchText(query)
	best := items[0]
	bestScore := -1
	for _, item := range items {
		name := normalizeSteamSearchText(item.Name)
		score := 0
		if normalizedQuery != "" && name == normalizedQuery {
			score += 100
		}
		if normalizedQuery != "" && strings.Contains(name, normalizedQuery) {
			score += 20
		}
		if score > bestScore {
			best = item
			bestScore = score
		}
	}
	return best
}
