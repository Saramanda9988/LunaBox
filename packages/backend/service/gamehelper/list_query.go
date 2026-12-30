package gamehelper

import (
	"context"
	"database/sql"
	"fmt"
	enums2 "lunabox/backend/common/enums"
	"lunabox/backend/common/vo"
	"lunabox/backend/models"
	"lunabox/backend/utils"
	"slices"
	"strings"
)

const (
	defaultGameListLimit = 120
	MaxGameListLimit     = 240
)

type GameListScope struct {
	JoinClause  string
	WhereClause string
	Args        []interface{}
}

func normalizeGameListRequest(req vo.GameListRequest) vo.GameListRequest {
	if req.Limit <= 0 {
		req.Limit = defaultGameListLimit
	}
	if req.Limit > MaxGameListLimit {
		req.Limit = MaxGameListLimit
	}
	if req.Offset < 0 {
		req.Offset = 0
	}
	req.SearchQuery = strings.TrimSpace(req.SearchQuery)
	req.Status = normalizeGameListStatus(req.Status)
	req.Statuses = normalizeGameListStatuses(req.Statuses)
	req.MetadataSource = normalizeGameListMetadataSource(req.MetadataSource)
	req.MetadataSources = normalizeGameListMetadataSources(req.MetadataSources)
	req.SourceID = strings.TrimSpace(req.SourceID)
	req.Company = strings.TrimSpace(req.Company)
	req.CategoryID = strings.TrimSpace(req.CategoryID)
	req.CategoryIDs = utils.UniqueNonEmptyStrings(req.CategoryIDs)
	req.ReleaseDateFrom = strings.TrimSpace(req.ReleaseDateFrom)
	req.ReleaseDateTo = strings.TrimSpace(req.ReleaseDateTo)
	req.LaunchMode = strings.ToLower(strings.TrimSpace(req.LaunchMode))
	req.TagMatch = strings.ToLower(strings.TrimSpace(req.TagMatch))
	if req.TagMatch != "any" {
		req.TagMatch = "all"
	}
	req.SortBy = normalizeGameListSortBy(req.SortBy)
	req.SortOrder = normalizeGameListSortOrder(req.SortOrder)
	req.SecondarySortBy, req.SecondarySortOrder = normalizeGameListSecondarySort(
		req.SecondarySortBy,
		req.SecondarySortOrder,
		req.SortBy,
	)
	req.Tags = utils.UniqueNonEmptyStrings(req.Tags)
	req.IDs = utils.UniqueNonEmptyStrings(req.IDs)
	return req
}

func normalizeGameListMetadataSource(source *enums2.SourceType) *enums2.SourceType {
	if source == nil {
		return nil
	}
	normalized := NormalizeMetadataSourceType(*source)
	if normalized == "" {
		return nil
	}
	return &normalized
}

func normalizeGameListMetadataSources(sources []enums2.SourceType) []enums2.SourceType {
	if len(sources) == 0 {
		return nil
	}
	out := make([]enums2.SourceType, 0, len(sources))
	for _, s := range sources {
		normalized := NormalizeMetadataSourceType(s)
		if normalized != "" && !slices.Contains(out, normalized) {
			out = append(out, normalized)
		}
	}
	return out
}

func normalizeGameListStatus(status *enums2.GameStatus) *enums2.GameStatus {
	if status == nil {
		return nil
	}
	switch *status {
	case enums2.StatusNotStarted, enums2.StatusWantToPlay, enums2.StatusPlaying, enums2.StatusCompleted, enums2.StatusOnHold, enums2.StatusDropped:
		return status
	default:
		return nil
	}
}

func normalizeGameListStatuses(statuses []enums2.GameStatus) []enums2.GameStatus {
	if len(statuses) == 0 {
		return nil
	}
	out := make([]enums2.GameStatus, 0, len(statuses))
	for _, s := range statuses {
		st := s
		if normalizeGameListStatus(&st) != nil && !slices.Contains(out, st) {
			out = append(out, st)
		}
	}
	return out
}

func normalizeGameListSortBy(sortBy enums2.GameListSortBy) enums2.GameListSortBy {
	switch sortBy {
	case enums2.GameListSortByName,
		enums2.GameListSortByCompany,
		enums2.GameListSortByLastPlayedAt,
		enums2.GameListSortByCreatedAt,
		enums2.GameListSortByRating,
		enums2.GameListSortByReleaseDate:
		return sortBy
	default:
		return enums2.GameListSortByCreatedAt
	}
}

func normalizeGameListSortOrder(sortOrder enums2.SortOrder) enums2.SortOrder {
	if sortOrder == enums2.SortOrderAsc {
		return enums2.SortOrderAsc
	}
	return enums2.SortOrderDesc
}

func normalizeGameListSecondarySort(
	sortBy enums2.GameListSortBy,
	sortOrder enums2.SortOrder,
	primarySortBy enums2.GameListSortBy,
) (enums2.GameListSortBy, enums2.SortOrder) {
	if sortBy == "" || sortBy == primarySortBy {
		return "", ""
	}
	switch sortBy {
	case enums2.GameListSortByName,
		enums2.GameListSortByCompany,
		enums2.GameListSortByLastPlayedAt,
		enums2.GameListSortByCreatedAt,
		enums2.GameListSortByRating,
		enums2.GameListSortByReleaseDate:
		return sortBy, normalizeGameListSortOrder(sortOrder)
	default:
		return "", ""
	}
}

func gameListSortTerm(sortBy enums2.GameListSortBy, sortOrder enums2.SortOrder) string {
	direction := "DESC"
	if sortOrder == enums2.SortOrderAsc {
		direction = "ASC"
	}

	switch sortBy {
	case enums2.GameListSortByName:
		return fmt.Sprintf("LOWER(COALESCE(g.name, '')) %s", direction)
	case enums2.GameListSortByCompany:
		return fmt.Sprintf("NULLIF(TRIM(COALESCE(g.company, '')), '') IS NULL ASC, LOWER(NULLIF(TRIM(COALESCE(g.company, '')), '')) %s", direction)
	case enums2.GameListSortByLastPlayedAt:
		return fmt.Sprintf("latest.last_played_at IS NULL ASC, latest.last_played_at %s", direction)
	case enums2.GameListSortByRating:
		return fmt.Sprintf("COALESCE(g.rating, 0) %s", direction)
	case enums2.GameListSortByReleaseDate:
		return fmt.Sprintf("NULLIF(TRIM(COALESCE(g.release_date, '')), '') IS NULL ASC, NULLIF(TRIM(COALESCE(g.release_date, '')), '') %s", direction)
	default:
		return fmt.Sprintf("g.created_at %s", direction)
	}
}

func legacyGameListOrderClause(sortBy enums2.GameListSortBy, sortOrder enums2.SortOrder) string {
	direction := "DESC"
	if sortOrder == enums2.SortOrderAsc {
		direction = "ASC"
	}

	switch sortBy {
	case enums2.GameListSortByName:
		return fmt.Sprintf("%s, g.created_at DESC, g.id ASC", gameListSortTerm(sortBy, sortOrder))
	case enums2.GameListSortByCompany:
		return fmt.Sprintf("%s, LOWER(COALESCE(g.name, '')) ASC, g.created_at DESC, g.id ASC", gameListSortTerm(sortBy, sortOrder))
	case enums2.GameListSortByLastPlayedAt,
		enums2.GameListSortByRating,
		enums2.GameListSortByReleaseDate:
		return fmt.Sprintf("%s, g.created_at DESC, g.id ASC", gameListSortTerm(sortBy, sortOrder))
	default:
		return fmt.Sprintf("g.created_at %s, g.id ASC", direction)
	}
}

func gameListOrderClause(
	sortBy enums2.GameListSortBy,
	sortOrder enums2.SortOrder,
	secondarySortBy enums2.GameListSortBy,
	secondarySortOrder enums2.SortOrder,
) string {
	if secondarySortBy == "" || secondarySortBy == sortBy {
		return legacyGameListOrderClause(sortBy, sortOrder)
	}
	return fmt.Sprintf(
		"%s, %s, g.id ASC",
		gameListSortTerm(sortBy, sortOrder),
		gameListSortTerm(secondarySortBy, secondarySortOrder),
	)
}

func buildMetadataSourceMatchClause(source enums2.SourceType) (string, []interface{}) {
	if source == enums2.Local {
		return "LOWER(TRIM(COALESCE(g.source_type, ''))) = ?", []interface{}{string(enums2.Local)}
	}
	return `
		(
			EXISTS (
				SELECT 1
				FROM game_metadata_sources metadata_source
				WHERE metadata_source.game_id = g.id
				  AND LOWER(TRIM(metadata_source.source_type)) = ?
			)
			OR (
				NOT EXISTS (
					SELECT 1
					FROM game_metadata_sources metadata_source
					WHERE metadata_source.game_id = g.id
				)
				AND LOWER(TRIM(COALESCE(g.source_type, ''))) = ?
				AND TRIM(COALESCE(g.source_id, '')) <> ''
			)
		)
	`, []interface{}{string(source), string(source)}
}

func QueryGameList(ctx context.Context, db *sql.DB, req vo.GameListRequest, scope GameListScope) (vo.GameListResponse, error) {
	req = normalizeGameListRequest(req)
	resp := vo.GameListResponse{
		Games:  make([]models.Game, 0),
		Limit:  req.Limit,
		Offset: req.Offset,
	}
	if db == nil {
		return resp, fmt.Errorf("database is not initialized")
	}

	whereParts := make([]string, 0, 12)
	args := make([]interface{}, 0, len(scope.Args)+len(req.Tags)+12)
	if strings.TrimSpace(scope.WhereClause) != "" {
		whereParts = append(whereParts, scope.WhereClause)
		args = append(args, scope.Args...)
	}
	if len(req.IDs) > 0 {
		whereParts = append(whereParts, fmt.Sprintf("g.id IN (%s)", utils.BuildPlaceholders(len(req.IDs))))
		for _, id := range req.IDs {
			args = append(args, id)
		}
	}
	if req.SearchQuery != "" {
		needle := "%" + strings.ToLower(req.SearchQuery) + "%"
		if req.SearchSummary {
			whereParts = append(whereParts, "(LOWER(COALESCE(g.name, '')) LIKE ? OR LOWER(COALESCE(g.company, '')) LIKE ? OR LOWER(COALESCE(g.aliases, '[]')) LIKE ? OR LOWER(COALESCE(g.summary, '')) LIKE ?)")
			args = append(args, needle, needle, needle, needle)
		} else {
			whereParts = append(whereParts, "(LOWER(COALESCE(g.name, '')) LIKE ? OR LOWER(COALESCE(g.company, '')) LIKE ? OR LOWER(COALESCE(g.aliases, '[]')) LIKE ?)")
			args = append(args, needle, needle, needle)
		}
	}

	// 状态过滤（支持单 status 与多 statuses，ExcludeStatus 取反）
	effectiveStatuses := make([]enums2.GameStatus, 0, 1+len(req.Statuses))
	if req.Status != nil {
		effectiveStatuses = append(effectiveStatuses, *req.Status)
	}
	for _, st := range req.Statuses {
		if !slices.Contains(effectiveStatuses, st) {
			effectiveStatuses = append(effectiveStatuses, st)
		}
	}
	if len(effectiveStatuses) == 1 {
		statusOperator := "="
		if req.ExcludeStatus {
			statusOperator = "!="
		}
		whereParts = append(whereParts, fmt.Sprintf("COALESCE(g.status, 'not_started') %s ?", statusOperator))
		args = append(args, string(effectiveStatuses[0]))
	} else if len(effectiveStatuses) > 1 {
		statusOperator := "IN"
		if req.ExcludeStatus {
			statusOperator = "NOT IN"
		}
		whereParts = append(whereParts, fmt.Sprintf("COALESCE(g.status, 'not_started') %s (%s)", statusOperator, utils.BuildPlaceholders(len(effectiveStatuses))))
		for _, st := range effectiveStatuses {
			args = append(args, string(st))
		}
	}

	// 元数据来源过滤（支持内置与自定义插件来源、多来源 OR 匹配，ExcludeMetadataSource 取反）
	effectiveSources := make([]enums2.SourceType, 0, 1+len(req.MetadataSources))
	if req.MetadataSource != nil {
		effectiveSources = append(effectiveSources, *req.MetadataSource)
	}
	for _, src := range req.MetadataSources {
		if !slices.Contains(effectiveSources, src) {
			effectiveSources = append(effectiveSources, src)
		}
	}
	if len(effectiveSources) > 0 {
		sourceParts := make([]string, 0, len(effectiveSources))
		for _, src := range effectiveSources {
			part, partArgs := buildMetadataSourceMatchClause(src)
			sourceParts = append(sourceParts, part)
			args = append(args, partArgs...)
		}
		metadataSourceClause := strings.Join(sourceParts, " OR ")
		if len(sourceParts) > 1 {
			metadataSourceClause = "(" + metadataSourceClause + ")"
		}
		if req.ExcludeMetadataSource {
			metadataSourceClause = "NOT (" + metadataSourceClause + ")"
		}
		whereParts = append(whereParts, metadataSourceClause)
	}

	// 元数据来源 ID 精确匹配（不区分大小写；若指定了正向 metadata_source/metadata_sources，则限定在这些来源内）
	if req.SourceID != "" {
		sourceIDLower := strings.ToLower(req.SourceID)
		if len(effectiveSources) > 0 && !req.ExcludeMetadataSource {
			placeholders := utils.BuildPlaceholders(len(effectiveSources))
			whereParts = append(whereParts, fmt.Sprintf(`
				(
					EXISTS (
						SELECT 1
						FROM game_metadata_sources ms
						WHERE ms.game_id = g.id
						  AND LOWER(TRIM(ms.source_type)) IN (%s)
						  AND LOWER(TRIM(ms.source_id)) = ?
					)
					OR (
						LOWER(TRIM(COALESCE(g.source_type, ''))) IN (%s)
						AND LOWER(TRIM(COALESCE(g.source_id, ''))) = ?
					)
				)
			`, placeholders, placeholders))
			for _, src := range effectiveSources {
				args = append(args, string(src))
			}
			args = append(args, sourceIDLower)
			for _, src := range effectiveSources {
				args = append(args, string(src))
			}
			args = append(args, sourceIDLower)
		} else {
			whereParts = append(whereParts, `
				(
					EXISTS (
						SELECT 1
						FROM game_metadata_sources ms
						WHERE ms.game_id = g.id
						  AND LOWER(TRIM(ms.source_id)) = ?
					)
					OR LOWER(TRIM(COALESCE(g.source_id, ''))) = ?
				)
			`)
			args = append(args, sourceIDLower, sourceIDLower)
		}
	}

	if req.Company != "" {
		whereParts = append(whereParts, "LOWER(COALESCE(g.company, '')) LIKE ?")
		args = append(args, "%"+strings.ToLower(req.Company)+"%")
	}

	effectiveCategories := make([]string, 0, 1+len(req.CategoryIDs))
	if req.CategoryID != "" {
		effectiveCategories = append(effectiveCategories, req.CategoryID)
	}
	for _, cid := range req.CategoryIDs {
		if !slices.Contains(effectiveCategories, cid) {
			effectiveCategories = append(effectiveCategories, cid)
		}
	}
	if len(effectiveCategories) > 0 {
		whereParts = append(whereParts, fmt.Sprintf(`
			EXISTS (
				SELECT 1
				FROM game_categories gc
				WHERE gc.game_id = g.id
				  AND gc.category_id IN (%s)
			)
		`, utils.BuildPlaceholders(len(effectiveCategories))))
		for _, cid := range effectiveCategories {
			args = append(args, cid)
		}
	}

	if req.MinRating != nil {
		whereParts = append(whereParts, "COALESCE(g.rating, 0) >= ?")
		args = append(args, *req.MinRating)
	}
	if req.MaxRating != nil {
		whereParts = append(whereParts, "COALESCE(g.rating, 0) <= ?")
		args = append(args, *req.MaxRating)
	}
	if req.ReleaseDateFrom != "" {
		whereParts = append(whereParts, "TRIM(COALESCE(g.release_date, '')) <> '' AND TRIM(COALESCE(g.release_date, '')) >= ?")
		args = append(args, req.ReleaseDateFrom)
	}
	if req.ReleaseDateTo != "" {
		whereParts = append(whereParts, "TRIM(COALESCE(g.release_date, '')) <> '' AND TRIM(COALESCE(g.release_date, '')) <= ?")
		args = append(args, req.ReleaseDateTo)
	}
	if req.ReleaseYear != nil && *req.ReleaseYear > 0 {
		whereParts = append(whereParts, "TRIM(COALESCE(g.release_date, '')) LIKE ?")
		args = append(args, fmt.Sprintf("%04d%%", *req.ReleaseYear))
	}

	if req.IsNSFW != nil {
		whereParts = append(whereParts, "COALESCE(g.is_nsfw, FALSE) = ?")
		args = append(args, *req.IsNSFW)
	}
	if req.HasPath != nil {
		if *req.HasPath {
			whereParts = append(whereParts, "TRIM(COALESCE(g.path, '')) <> ''")
		} else {
			whereParts = append(whereParts, "TRIM(COALESCE(g.path, '')) = ''")
		}
	}
	if req.HasSavePath != nil {
		if *req.HasSavePath {
			whereParts = append(whereParts, "TRIM(COALESCE(g.save_path, '')) <> ''")
		} else {
			whereParts = append(whereParts, "TRIM(COALESCE(g.save_path, '')) = ''")
		}
	}
	if req.HasCover != nil {
		if *req.HasCover {
			whereParts = append(whereParts, "TRIM(COALESCE(g.cover_url, '')) <> ''")
		} else {
			whereParts = append(whereParts, "TRIM(COALESCE(g.cover_url, '')) = ''")
		}
	}
	if req.Played != nil {
		if *req.Played {
			whereParts = append(whereParts, "EXISTS (SELECT 1 FROM play_sessions ps WHERE ps.game_id = g.id)")
		} else {
			whereParts = append(whereParts, "NOT EXISTS (SELECT 1 FROM play_sessions ps WHERE ps.game_id = g.id)")
		}
	}
	if req.LaunchMode != "" {
		whereParts = append(whereParts, "LOWER(COALESCE(NULLIF(TRIM(g.launch_mode), ''), 'normal')) = ?")
		args = append(args, req.LaunchMode)
	}

	if len(req.Tags) > 0 {
		// 标签不区分大小写：不同来源可能给出只差大小写的同一个标签。
		tagKeys := make([]string, 0, len(req.Tags))
		for _, tag := range req.Tags {
			if key := strings.ToLower(tag); !slices.Contains(tagKeys, key) {
				tagKeys = append(tagKeys, key)
			}
		}
		placeholders := utils.BuildPlaceholders(len(tagKeys))
		if req.ExcludeTags {
			whereParts = append(whereParts, fmt.Sprintf(`
				g.id NOT IN (
					SELECT DISTINCT game_id
					FROM game_tags
					WHERE lower(name) IN (%s)
				)
			`, placeholders))
			for _, tag := range tagKeys {
				args = append(args, tag)
			}
		} else if req.TagMatch == "any" {
			whereParts = append(whereParts, fmt.Sprintf(`
				g.id IN (
					SELECT DISTINCT game_id
					FROM game_tags
					WHERE lower(name) IN (%s)
				)
			`, placeholders))
			for _, tag := range tagKeys {
				args = append(args, tag)
			}
		} else {
			whereParts = append(whereParts, fmt.Sprintf(`
				g.id IN (
					SELECT game_id
					FROM game_tags
					WHERE lower(name) IN (%s)
					GROUP BY game_id
					HAVING COUNT(DISTINCT lower(name)) = ?
				)
			`, placeholders))
			for _, tag := range tagKeys {
				args = append(args, tag)
			}
			args = append(args, len(tagKeys))
		}
	}

	whereSQL := ""
	if len(whereParts) > 0 {
		whereSQL = "WHERE " + strings.Join(whereParts, " AND ")
	}
	joinSQL := scope.JoinClause

	countQuery := fmt.Sprintf(`
		SELECT COALESCE(COUNT(*), 0)
		FROM games g
		%s
		%s
	`, joinSQL, whereSQL)
	if err := db.QueryRowContext(ctx, countQuery, args...).Scan(&resp.Total); err != nil {
		return resp, fmt.Errorf("query game list total: %w", err)
	}

	orderClause := gameListOrderClause(
		req.SortBy,
		req.SortOrder,
		req.SecondarySortBy,
		req.SecondarySortOrder,
	)
	listArgs := append([]interface{}{}, args...)
	listArgs = append(listArgs, req.Limit, req.Offset)
	rows, err := db.QueryContext(ctx, fmt.Sprintf(`
		SELECT
			g.id,
			COALESCE(g.name, '') AS name,
			COALESCE(g.aliases, '[]') AS aliases,
			COALESCE(g.cover_url, '') AS cover_url,
			COALESCE(g.cover_source_url, '') AS cover_source_url,
			COALESCE(g.company, '') AS company,
			COALESCE(g.summary, '') AS summary,
			COALESCE(g.rating, 0) AS rating,
			COALESCE(g.release_date, '') AS release_date,
			COALESCE(g.path, '') AS path,
			COALESCE(g.game_directory, '') AS game_directory,
			COALESCE(g.save_path, '') AS save_path,
			COALESCE(g.process_name, '') AS process_name,
			COALESCE(g.wine_runner, '') AS wine_runner,
			COALESCE(g.wine_args, '') AS wine_args,
			COALESCE(g.wine_prefix, '') AS wine_prefix,
			COALESCE(g.launch_mode, 'normal') AS launch_mode,
			COALESCE(g.steam_launch_id, '') AS steam_launch_id,
			COALESCE(g.steam_launch_kind, '') AS steam_launch_kind,
			COALESCE(g.steam_user_id, '') AS steam_user_id,
			COALESCE(g.steam_launch_options, '') AS steam_launch_options,
			COALESCE(g.status, 'not_started') AS status,
			COALESCE(g.source_type, '') AS source_type,
			g.cached_at,
			COALESCE(g.source_id, '') AS source_id,
			g.created_at,
			COALESCE(g.updated_at, g.created_at, g.cached_at) AS updated_at,
			latest.last_played_at,
			COALESCE(g.use_locale_emulator, FALSE) AS use_locale_emulator,
			COALESCE(g.use_magpie, FALSE) AS use_magpie,
			COALESCE(g.is_nsfw, FALSE) AS is_nsfw,
			COALESCE(g.metadata_locked, FALSE) AS metadata_locked,
			COALESCE(g.local_exists, TRUE) AS local_exists
		FROM games g
		%s
		LEFT JOIN (
			SELECT game_id, MAX(start_time) AS last_played_at
			FROM play_sessions
			GROUP BY game_id
		) latest ON latest.game_id = g.id
		%s
		ORDER BY %s
		LIMIT ? OFFSET ?
	`, joinSQL, whereSQL, orderClause), listArgs...)
	if err != nil {
		return resp, fmt.Errorf("query game list page: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		game, scanErr := scanGameListRow(rows)
		if scanErr != nil {
			return resp, scanErr
		}
		resp.Games = append(resp.Games, game)
	}
	if err := rows.Err(); err != nil {
		return resp, fmt.Errorf("iterate game list rows: %w", err)
	}

	resp.HasMore = req.Offset+len(resp.Games) < resp.Total
	return resp, nil
}

type gameScanner interface {
	Scan(dest ...interface{}) error
}

func scanGameListRow(scanner gameScanner) (models.Game, error) {
	var game models.Game
	var sourceType string
	var status string
	var launchMode string
	var aliasesJSON string
	var lastPlayedAt sql.NullTime
	err := scanner.Scan(
		&game.ID,
		&game.Name,
		&aliasesJSON,
		&game.CoverURL,
		&game.CoverSourceURL,
		&game.Company,
		&game.Summary,
		&game.Rating,
		&game.ReleaseDate,
		&game.Path,
		&game.GameDirectory,
		&game.SavePath,
		&game.ProcessName,
		&game.WineRunner,
		&game.WineArgs,
		&game.WinePrefix,
		&launchMode,
		&game.SteamLaunchID,
		&game.SteamLaunchKind,
		&game.SteamUserID,
		&game.SteamLaunchOptions,
		&status,
		&sourceType,
		&game.CachedAt,
		&game.SourceID,
		&game.CreatedAt,
		&game.UpdatedAt,
		&lastPlayedAt,
		&game.UseLocaleEmulator,
		&game.UseMagpie,
		&game.IsNSFW,
		&game.MetadataLocked,
		&game.LocalExists,
	)
	if err != nil {
		return game, fmt.Errorf("scan game list row: %w", err)
	}
	game.Aliases, err = DecodeAliases(aliasesJSON)
	if err != nil {
		return game, fmt.Errorf("scan game aliases: %w", err)
	}
	game.SourceType = enums2.SourceType(sourceType)
	game.Status = enums2.GameStatus(status)
	game.LaunchMode = enums2.NormalizeLaunchMode(enums2.LaunchMode(launchMode))
	if lastPlayedAt.Valid {
		lastPlayed := lastPlayedAt.Time
		game.LastPlayedAt = &lastPlayed
	}
	return game, nil
}
