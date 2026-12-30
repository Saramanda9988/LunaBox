package service

import (
	"cmp"
	"context"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"lunabox/backend/common/enums"
	"lunabox/backend/common/vo"
	"lunabox/backend/models"
	"lunabox/backend/service/gamehelper"
	"lunabox/backend/service/importer"
)

const (
	// 慢路径最多补充搜索的本地线索词数（含第 1 轮原名称共最多 3 轮）。
	maxFallbackSearchTerms = 2
	// 与批量导入一致的置信度阈值；达到此分数且无同名歧义即可直接放行。
	confidentMatchScore = importMetadataNameSimilarityThreshold // 0.75
	// 同源前两名分差小于该值视为同名歧义（需消歧或转人工）。
	ambiguityMargin = 0.08
	// 开发商仅作为正向加分信号（用于同名消歧），不匹配绝不扣分，避免跨语言或母子公司误杀。
	companyMatchBoost = 0.20
	// 未规范化字面完全相等的小幅加分，用于区分大小写/符号最贴合的条目。
	exactNameBoost = 0.06
	// 交互式重搜时，exe 名与 VERSIONINFO 双向印证的标题加分（扣掉 1 轮衰减 0.015 后仍高于歧义边距 0.08）。
	verifiedTitleBoost = 0.12
	// 轮次微弱衰减，同分时优先较早轮次。
	passScoreDecay = 0.015
	// 前缀宽容所需的最小规范化字符数，避免短词误命中。
	minPrefixMatchRunes = 4
)

var (
	noise       = regexp.MustCompile(`(?i)kirikiri|unity player|scripting platform|script[ -]?engine|general interpreter|^avg\d+[/／]|rpg maker|ren'py|launcher|uninstall|注册表|汉化(?:补丁|v[0-9])|チェックツール|compression|^7z|^lz[0-9]+$|^汉化|游戏手册|汉化组|^siglus|^(?:game|setup|reg|china|start|main|application|cmvs\d*|nexas|cs2|ethornell|adam|7zsfx|longinus start exe|ゲームアプリケーション)$`)
	tail        = regexp.MustCompile(`(?i)\s*(?:for windows|[(（]english edition[)）]|v\d+(?:\.\d+)*|[-_ ](?:cn|chs|cht|jp|en)|《[^》]+》)\s*$`)
	kana        = regexp.MustCompile(`[ぁ-ヿ]`)
	bracket     = regexp.MustCompile(`[（(「『]([^()（）「」『』]+)[）)」』]`)
	configTitle = regexp.MustCompile(`(?m)^\s*define\s+config\.name\s*=\s*(?:_\()?"([^"\r\n]+)"`)
)

type clues struct {
	terms          []string
	company, steam string
	verified       string
	weak           map[string]bool
}

func (h *clues) add(t string, weak bool) string {
	t = strings.Trim(tail.ReplaceAllString(strings.TrimSpace(t), ""), "「」『』［］ ")
	if len(t) > 240 || strings.ContainsAny(t, "\\/\n\r") || noise.MatchString(t) || utf8.RuneCountInString(normalizeImportMetadataName(t)) < 2 {
		return ""
	}
	for _, v := range h.terms {
		if strings.EqualFold(v, t) {
			return v
		}
	}
	if len(h.terms) < 8 {
		h.terms = append(h.terms, t)
		if h.weak == nil {
			h.weak = map[string]bool{}
		}
		h.weak[t] = weak
		return t
	}
	return ""
}

func (h clues) isEmpty() bool {
	return len(h.terms) == 0 && h.company == "" && h.steam == "" && h.verified == ""
}

func smallText(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || !st.Mode().IsRegular() {
		return ""
	}
	b, _ := io.ReadAll(io.LimitReader(f, 32768))
	return strings.TrimSpace(string(b))
}

// localClues 仅读取本地磁盘与 Windows VERSIONINFO，不发起任何网络请求。
func localClues(path string) clues {
	h := clues{weak: map[string]bool{}}
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".exe") {
		return h
	}
	if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() {
		return h
	}
	dir := filepath.Dir(path)
	exe := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	p, d, co := importer.ExecutableInfo(path)
	if !noise.MatchString(p) && !noise.MatchString(d) && co != "Microsoft Corporation" {
		h.company = co
	}
	for _, v := range []string{p, d} {
		if strings.Contains(v, "」") {
			v = strings.Split(v, "」")[0]
		}
		if strings.Contains(v, "（") && strings.Contains(v, "］") {
			h.add(strings.Split(v, "（")[0], true)
		}
		if !strings.Contains(v, "_") {
			if added := h.add(v, false); added != "" && strings.EqualFold(added, exe) {
				h.verified = added
			}
		}
	}
	for _, match := range bracket.FindAllStringSubmatch(filepath.Base(dir), -1) {
		if kana.MatchString(match[1]) {
			h.add(strings.Split(match[1], "～")[0], false)
		}
	}
	if m := configTitle.FindStringSubmatch(smallText(filepath.Join(dir, "game", "options.rpy"))); len(m) > 0 {
		h.add(m[1], false)
		for _, s := range strings.Split(m[1], "～")[1:] {
			h.add(s, true)
		}
	}
	folder := filepath.Base(dir)
	if !strings.Contains(folder, "_") {
		h.add(folder, false)
	}
	if !strings.Contains(exe, "_") || tail.MatchString(exe) {
		if t := tail.ReplaceAllString(exe, ""); !strings.Contains(t, "_") {
			// 短纯英文/数字可执行文件名（如 sora.exe、knd.exe）容易在 Steam 等源命中无关作品，只作弱线索。
			h.add(exe, isShortASCII(t))
		}
	}
	// A localized launcher can sit beside the original executable. Only suggest
	// a unique Japanese title; never auto-bind based on a neighbour alone.
	if f, err := os.Open(dir); err == nil {
		files, _ := f.ReadDir(128)
		f.Close()
		other := ""
		for _, entry := range files {
			n := entry.Name()
			if entry.IsDir() || !strings.EqualFold(filepath.Ext(n), ".exe") || strings.EqualFold(n, filepath.Base(path)) || !kana.MatchString(n) || noise.MatchString(n) {
				continue
			}
			if other != "" {
				other = ""
				break
			}
			other = strings.TrimSuffix(n, filepath.Ext(n))
		}
		h.add(other, true)
	}
	if id := smallText(filepath.Join(dir, "steam_appid.txt")); gamehelper.IsSteamAppID(id) {
		h.steam = id
	}
	return h
}

func isShortASCII(s string) bool {
	s = strings.TrimSpace(s)
	if len(s) == 0 || len(s) > 5 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// lazyClues 仅在需要本地消歧或慢路径补搜时才读取磁盘一次，多个来源并发复用同一份结果。
type lazyClues struct {
	once sync.Once
	load func() clues
	val  clues
}

func newLazyClues(path string) *lazyClues {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	return &lazyClues{load: func() clues { return localClues(path) }}
}

func newStaticClues(h clues) *lazyClues {
	if h.isEmpty() {
		return nil
	}
	if h.weak == nil {
		h.weak = map[string]bool{}
	}
	return &lazyClues{load: func() clues { return h }}
}

func (l *lazyClues) get() clues {
	if l == nil {
		return clues{}
	}
	l.once.Do(func() {
		if l.load != nil {
			l.val = l.load()
		}
		if l.val.weak == nil {
			l.val.weak = map[string]bool{}
		}
	})
	return l.val
}

// smartTitleSimilarity 在原有 Levenshtein 相似度基础上，为常见短目录名/副标题差异（如
// "CLANNAD" vs "CLANNAD FULL VOICE"）提供前缀宽容，且分数严格低于精确匹配（1.0）。
func smartTitleSimilarity(query string, game models.Game) float64 {
	best := importMetadataGameNameSimilarity([]string{query}, game)
	normQ := normalizeImportMetadataName(query)
	qRunes := utf8.RuneCountInString(normQ)
	if qRunes < minPrefixMatchRunes {
		return best
	}
	for _, candidate := range append([]string{game.Name}, game.Aliases...) {
		normC := normalizeImportMetadataName(candidate)
		cRunes := utf8.RuneCountInString(normC)
		if cRunes < minPrefixMatchRunes || normC == normQ {
			continue
		}
		if strings.HasPrefix(normC, normQ) || strings.HasPrefix(normQ, normC) {
			shorter, longer := qRunes, cRunes
			if shorter > longer {
				shorter, longer = longer, shorter
			}
			prefixScore := 0.78 + 0.15*float64(shorter)/float64(longer)
			if prefixScore > best {
				best = prefixScore
			}
		}
	}
	return best
}

func companyMatches(localCompany, remoteCompany string) bool {
	a := normalizeImportMetadataName(localCompany)
	b := normalizeImportMetadataName(remoteCompany)
	if a == "" || b == "" {
		return false
	}
	return strings.Contains(a, b) || strings.Contains(b, a)
}

type sourceRankedHit struct {
	item         vo.GameMetadataFromWebVO
	query        string
	baseScore    float64
	score        float64
	companyBoost bool
	weak         bool
	pass         int
	order        int
}

func compareSourceHits(a, b sourceRankedHit) int {
	direct := func(h sourceRankedHit) bool { return !h.weak && h.score >= confidentMatchScore }
	if direct(a) != direct(b) {
		if direct(a) {
			return -1
		}
		return 1
	}
	return cmp.Or(
		cmp.Compare(b.score, a.score),
		cmp.Compare(a.pass, b.pass),
		cmp.Compare(a.order, b.order),
		cmp.Compare(a.item.Game.SourceID, b.item.Game.SourceID),
	)
}

// hasSameSourceAmbiguity 判断同源第一名与后续非弱线索候选是否存在同名歧义。
// 弱线索（如邻近 .exe）绝不会把直接命中的主结果判成歧义。
func hasSameSourceAmbiguity(ranked []sourceRankedHit) bool {
	if len(ranked) < 2 {
		return false
	}
	top := ranked[0]
	for _, other := range ranked[1:] {
		if other.weak {
			continue
		}
		if other.item.Game.SourceID == top.item.Game.SourceID {
			continue
		}
		if top.score-other.score < ambiguityMargin {
			return true
		}
	}
	return false
}

type sourceFetchResult struct {
	matches   []vo.GameMetadataFromWebVO
	listItems []vo.MetadataSearchListItem
	hasList   bool
	sourceErr *vo.BatchImportMetadataSourceError
}

type sourceFetchFunc func(query string) sourceFetchResult

type sourceLookupOptions struct {
	// authoritative 为 true 时（如批量导入的偏好源），若第 1 轮返回唯一无歧义结果且
	// 后续慢路径未能找到更高置信度结果，则保留第 1 轮偏好源结果（兼容旧版阈值 0）。
	authoritative bool
	// allowVerify 为 true 时（交互式搜索），若存在 exe+VERSIONINFO 双向确认的 verified 标题
	// 且与当前搜索词不同，允许额外验证一轮，避免旧错配标题遮蔽真实作品。
	allowVerify bool
	// allowFallback 控制是否允许进入第 3 级慢路径补搜（批量导入无偏好源首轮已有强命中时可关闭）。
	allowFallback bool
	// fetchSteamByID 若非空且来源为 Steam 且存在 steam_appid.txt，慢路径优先直接按 AppID 精确拉取。
	fetchSteamByID func(appID string) (vo.GameMetadataFromWebVO, bool)
}

type sourceLookupOutcome struct {
	source        enums.SourceType
	best          *vo.GameMetadataFromWebVO
	winningQuery  string
	candidates    []vo.GameMetadataFromWebVO
	pass0Count    int
	listItems     []vo.MetadataSearchListItem
	hasList       bool
	sourceErr     *vo.BatchImportMetadataSourceError
	ambiguous     bool
	disambiguated bool
	fallbackWon   bool
	rateLimited   bool
}

// fallbackTerms 从本地线索中挑出最多 maxFallbackSearchTerms 个不重复的备选词：
// 先强线索（若开启 allowVerify 且有 verified 则排最前），最后才放弱线索。
func fallbackTerms(initial string, h clues, allowVerify bool) []string {
	initial = strings.TrimSpace(initial)
	var strong, weak []string
	seen := func(list []string, t string) bool {
		return slices.ContainsFunc(list, func(v string) bool { return strings.EqualFold(v, t) })
	}
	sameAsInitial := func(t string) bool {
		return strings.EqualFold(initial, t) || strings.EqualFold(strings.ReplaceAll(t, "_", " "), initial)
	}
	if allowVerify && h.verified != "" && !sameAsInitial(h.verified) {
		strong = append(strong, h.verified)
	}
	for _, t := range h.terms {
		if sameAsInitial(t) || seen(strong, t) || seen(weak, t) {
			continue
		}
		if h.weak[t] {
			weak = append(weak, t)
		} else {
			strong = append(strong, t)
		}
	}
	combined := append(strong, weak...)
	if len(combined) > maxFallbackSearchTerms {
		combined = combined[:maxFallbackSearchTerms]
	}
	return combined
}

// sourceLookupSession 保存单个来源在第 1/2 阶段的中间状态，允许调用方在必要时按需追加第 3 阶段慢路径，
// 避免批量导入无偏好源场景重复发出第 1 轮网络请求。
type sourceLookupSession struct {
	source          enums.SourceType
	initialQuery    string
	lazy            *lazyClues
	opts            sourceLookupOptions
	fetch           sourceFetchFunc
	out             sourceLookupOutcome
	hits            map[string]sourceRankedHit
	order           int
	pass0Ambiguous  bool
	stage2Confident bool
	needsVerify     bool
	loadedClues     clues
	cluesLoaded     bool
}

func newSourceLookupSession(source enums.SourceType, initialQuery string, lazy *lazyClues, opts sourceLookupOptions, fetch sourceFetchFunc) *sourceLookupSession {
	return &sourceLookupSession{
		source:       source,
		initialQuery: strings.TrimSpace(initialQuery),
		lazy:         lazy,
		opts:         opts,
		fetch:        fetch,
		out:          sourceLookupOutcome{source: source},
		hits:         make(map[string]sourceRankedHit),
	}
}

func (s *sourceLookupSession) scoreHit(pass int, query string, item vo.GameMetadataFromWebVO, weak bool, company string, verifyExact bool) sourceRankedHit {
	base := smartTitleSimilarity(query, item.Game)
	score := base
	for _, name := range importMetadataMatchNames(item) {
		if name == query {
			score += exactNameBoost
			break
		}
	}
	boosted := false
	if company != "" && companyMatches(company, item.Game.Company) {
		score += companyMatchBoost
		boosted = true
	}
	if verifyExact {
		score += verifiedTitleBoost
	}
	if pass > 0 {
		score -= passScoreDecay * float64(pass)
	}
	s.order++
	return sourceRankedHit{
		item:         item,
		query:        query,
		baseScore:    base,
		score:        score,
		companyBoost: boosted,
		weak:         weak,
		pass:         pass,
		order:        s.order,
	}
}

func (s *sourceLookupSession) addHits(pass int, query string, matches []vo.GameMetadataFromWebVO, weak bool, company string, verified string) {
	for _, m := range matches {
		if strings.TrimSpace(m.Game.SourceID) == "" {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(m.Game.SourceID))
		verifyExact := pass == 1 && verified != "" && m.Game.Name == verified
		hit := s.scoreHit(pass, query, m, weak, company, verifyExact)
		if old, ok := s.hits[key]; !ok || compareSourceHits(hit, old) < 0 {
			s.hits[key] = hit
		}
	}
}

func (s *sourceLookupSession) rankAll() []sourceRankedHit {
	ranked := make([]sourceRankedHit, 0, len(s.hits))
	for _, h := range s.hits {
		ranked = append(ranked, h)
	}
	slices.SortFunc(ranked, compareSourceHits)
	return ranked
}

// runFastAndDisambiguate 执行第 1 级快路径（单轮原名搜索）与第 2 级零网络本地开发商消歧。
func (s *sourceLookupSession) runFastAndDisambiguate(ctx context.Context) sourceLookupOutcome {
	if s.initialQuery == "" || ctx.Err() != nil {
		return s.out
	}

	// Stage 1: Fast path — single request using the original query.
	pass0 := s.fetch(s.initialQuery)
	if ctx.Err() != nil {
		return s.out
	}
	s.out.hasList = pass0.hasList
	s.out.listItems = pass0.listItems
	s.out.pass0Count = len(pass0.matches)
	if pass0.sourceErr != nil {
		s.out.sourceErr = pass0.sourceErr
		s.out.rateLimited = pass0.sourceErr.RateLimited
	}

	s.addHits(0, s.initialQuery, pass0.matches, false, "", "")
	ranked := s.rankAll()
	s.pass0Ambiguous = hasSameSourceAmbiguity(ranked)
	pass0Confident := len(ranked) > 0 && !s.pass0Ambiguous && ranked[0].score >= confidentMatchScore

	// 快速退出：没有本地线索，或首轮已经高置信唯一命中且无需 interactive verify。
	if s.lazy == nil || (pass0Confident && !s.opts.allowVerify) {
		s.stage2Confident = pass0Confident
		return finalizeSourceOutcome(s.out, ranked, s.opts.authoritative)
	}

	// Stage 2: Zero-network local disambiguation (lazy disk read).
	s.loadedClues = s.lazy.get()
	s.cluesLoaded = true
	s.needsVerify = s.opts.allowVerify && s.loadedClues.verified != "" && !strings.EqualFold(s.initialQuery, s.loadedClues.verified)
	if s.loadedClues.company != "" && len(s.hits) > 0 {
		for key, hit := range s.hits {
			if !hit.companyBoost && companyMatches(s.loadedClues.company, hit.item.Game.Company) {
				hit.score += companyMatchBoost
				hit.companyBoost = true
				s.hits[key] = hit
			}
		}
		ranked = s.rankAll()
		if s.pass0Ambiguous && !hasSameSourceAmbiguity(ranked) && len(ranked) > 0 && ranked[0].companyBoost {
			s.out.disambiguated = true
		}
	}

	s.stage2Confident = len(ranked) > 0 && !hasSameSourceAmbiguity(ranked) && ranked[0].score >= confidentMatchScore
	return finalizeSourceOutcome(s.out, ranked, s.opts.authoritative)
}

func (s *sourceLookupSession) canFallback() bool {
	if s.lazy == nil || !s.opts.allowFallback || s.out.sourceErr != nil || s.out.rateLimited {
		return false
	}
	if s.stage2Confident && !s.needsVerify {
		return false
	}
	return true
}

// runFallback 执行第 3 级慢路径补搜（Steam AppID 直查或最多 2 个本地线索词）。
func (s *sourceLookupSession) runFallback(ctx context.Context) sourceLookupOutcome {
	return s.runFallbackTerms(ctx, nil)
}

// runFallbackTerms 执行第 3 级慢路径补搜；termsOverride 非空时仅查询指定词（如交互态 verified 校对只查 1 轮）。
func (s *sourceLookupSession) runFallbackTerms(ctx context.Context, termsOverride []string) sourceLookupOutcome {
	if !s.canFallback() || ctx.Err() != nil {
		return finalizeSourceOutcome(s.out, s.rankAll(), s.opts.authoritative)
	}
	if !s.cluesLoaded {
		s.loadedClues = s.lazy.get()
		s.cluesLoaded = true
		s.needsVerify = s.opts.allowVerify && s.loadedClues.verified != "" && !strings.EqualFold(s.initialQuery, s.loadedClues.verified)
	}
	h := s.loadedClues

	// Steam 若存在 steam_appid.txt，优先直接按 AppID 精确拉取（1 次请求，准确率 100%）。
	if len(termsOverride) == 0 && s.source == enums.Steam && h.steam != "" && s.opts.fetchSteamByID != nil && !s.stage2Confident {
		if item, ok := s.opts.fetchSteamByID(h.steam); ok && strings.TrimSpace(item.Game.SourceID) != "" {
			key := strings.ToLower(strings.TrimSpace(item.Game.SourceID))
			s.order++
			s.hits[key] = sourceRankedHit{
				item:      item,
				query:     h.steam,
				baseScore: 1.0,
				score:     1.0 + exactNameBoost,
				pass:      1,
				order:     s.order,
			}
			ranked := s.rankAll()
			if len(ranked) > 0 && !hasSameSourceAmbiguity(ranked) {
				s.out.fallbackWon = true
				return finalizeSourceOutcome(s.out, ranked, s.opts.authoritative)
			}
		}
		if ctx.Err() != nil {
			return s.out
		}
	}

	terms := termsOverride
	if len(terms) == 0 {
		terms = fallbackTerms(s.initialQuery, h, s.opts.allowVerify)
	}
	for idx, term := range terms {
		if ctx.Err() != nil {
			return s.out
		}
		passNum := idx + 1
		res := s.fetch(term)
		if ctx.Err() != nil {
			return s.out
		}
		if res.sourceErr != nil {
			if res.sourceErr.RateLimited {
				s.out.rateLimited = true
			}
			if s.out.sourceErr == nil {
				s.out.sourceErr = res.sourceErr
			}
			break
		}
		verifiedName := ""
		if s.needsVerify && passNum == 1 && strings.EqualFold(term, h.verified) {
			verifiedName = h.verified
		}
		s.addHits(passNum, term, res.matches, h.weak[term], h.company, verifiedName)
		if res.hasList && (!s.out.hasList || len(s.out.listItems) == 0) && len(res.listItems) > 0 {
			s.out.hasList = true
			s.out.listItems = res.listItems
		}
		ranked := s.rankAll()
		if len(ranked) > 0 && !ranked[0].weak && !hasSameSourceAmbiguity(ranked) && ranked[0].score >= confidentMatchScore {
			if !s.needsVerify || passNum >= 1 {
				break
			}
		}
	}

	ranked := s.rankAll()
	if len(ranked) > 0 && ranked[0].pass > 0 && !ranked[0].weak && !hasSameSourceAmbiguity(ranked) && ranked[0].score >= confidentMatchScore {
		s.out.fallbackWon = true
	}
	return finalizeSourceOutcome(s.out, ranked, s.opts.authoritative)
}

// resolveSource 对单个元数据来源执行完整的「快 → 慢」三级策略。
func resolveSource(ctx context.Context, source enums.SourceType, initialQuery string, lazy *lazyClues, opts sourceLookupOptions, fetch sourceFetchFunc) sourceLookupOutcome {
	session := newSourceLookupSession(source, initialQuery, lazy, opts, fetch)
	out := session.runFastAndDisambiguate(ctx)
	if !session.canFallback() {
		return out
	}
	return session.runFallback(ctx)
}

func finalizeSourceOutcome(out sourceLookupOutcome, ranked []sourceRankedHit, authoritative bool) sourceLookupOutcome {
	out.candidates = make([]vo.GameMetadataFromWebVO, 0, len(ranked))
	for _, h := range ranked {
		out.candidates = append(out.candidates, h.item)
	}
	if len(ranked) == 0 {
		return out
	}
	out.ambiguous = hasSameSourceAmbiguity(ranked)
	if out.ambiguous {
		return out
	}
	top := ranked[0]
	if !top.weak && top.score >= confidentMatchScore {
		winner := top.item
		out.best = &winner
		out.winningQuery = top.query
		return out
	}
	// 偏好源兜底：当偏好源首轮给出非歧义结果且慢路径未找到更高分替代时，保留首轮结果，避免误杀。
	if authoritative {
		for _, h := range ranked {
			if h.pass == 0 && !h.weak {
				winner := h.item
				out.best = &winner
				out.winningQuery = h.query
				return out
			}
		}
	}
	return out
}

// interactiveCandidates 返回交互场景（单条添加 / 编辑页重搜）下该来源应展示的候选卡片：
// - 若通过本地开发商成功消歧，或慢路径找到高置信唯一命中，则只返回胜出的那张卡片，
//   避免产生无意义的同源重复卡片，从而让多源关联和高级组合策略无缝生效；
// - 其余情况保留该来源排序后的全部候选（同名无法消歧时全展示供用户手动删选）。
func (o sourceLookupOutcome) interactiveCandidates() []vo.GameMetadataFromWebVO {
	if o.best != nil && (o.disambiguated || o.fallbackWon) {
		return []vo.GameMetadataFromWebVO{*o.best}
	}
	return o.candidates
}

// resolveSourcesInteractive 并发执行「全局快路径闸门 + 单源零网络消歧 + 兜底慢路径」：
// 1. 先所有启用源并发搜 1 轮并做零网络开发商消歧；
// 2. 只要任意来源已经高置信命中（或已给出同名候选供用户挑选），立即返回，不让未收录该游戏的慢源拖慢 3 倍；
//    （若存在 exe+VERSIONINFO 双向印证且不同于当前搜索词的 verified 标题，仅补 1 轮 verified 校对）；
// 3. 仅当全部来源第 1 轮都未获得高置信命中时，才进入慢路径补搜本地线索。
func resolveSourcesInteractive(
	ctx context.Context,
	sources []metadataSearchSource,
	initialQuery string,
	lazy *lazyClues,
	fetchSteamByID func(appID string) (vo.GameMetadataFromWebVO, bool),
	fetchForSource func(src metadataSearchSource, query string) sourceFetchResult,
) ([]sourceLookupOutcome, error) {
	sessions := make([]*sourceLookupSession, len(sources))
	outcomes := make([]sourceLookupOutcome, len(sources))
	var wg sync.WaitGroup
	wg.Add(len(sources))
	for i, src := range sources {
		src := src
		opts := sourceLookupOptions{
			allowVerify:    lazy != nil,
			allowFallback:  lazy != nil,
			fetchSteamByID: fetchSteamByID,
		}
		sessions[i] = newSourceLookupSession(src.source, initialQuery, lazy, opts, func(q string) sourceFetchResult {
			return fetchForSource(src, q)
		})
		go func(i int) {
			defer wg.Done()
			outcomes[i] = sessions[i].runFastAndDisambiguate(ctx)
		}(i)
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if lazy == nil {
		return outcomes, nil
	}

	hasGoodOrAmbiguous := false
	for _, o := range outcomes {
		if o.best != nil || o.ambiguous {
			hasGoodOrAmbiguous = true
			break
		}
	}

	// 全局快路径闸门：第 1 轮已有可用结果时不再为未命中的源多跑 2 轮；
	// 只有存在与当前词不同的 verified（exe + VERSIONINFO 双向确认）时才补 1 轮校对。
	var fallbackTermsOverride []string
	if hasGoodOrAmbiguous {
		h := lazy.get()
		trimmed := strings.TrimSpace(initialQuery)
		if h.verified == "" || strings.EqualFold(trimmed, h.verified) {
			return outcomes, nil
		}
		fallbackTermsOverride = []string{h.verified}
	}

	var fallbackWG sync.WaitGroup
	for i, session := range sessions {
		if !session.canFallback() {
			continue
		}
		fallbackWG.Add(1)
		go func(i int, session *sourceLookupSession) {
			defer fallbackWG.Done()
			outcomes[i] = session.runFallbackTerms(ctx, fallbackTermsOverride)
		}(i, session)
	}
	fallbackWG.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return outcomes, nil
}
