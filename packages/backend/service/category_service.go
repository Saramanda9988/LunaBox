package service

import (
	"context"
	"database/sql"
	"fmt"
	"lunabox/backend/appconf"
	"lunabox/backend/applog"
	"lunabox/backend/common/enums"
	"lunabox/backend/common/vo"
	"lunabox/backend/models"
	"lunabox/backend/service/cloudsync"
	"lunabox/backend/service/gamehelper"
	"lunabox/backend/utils"
	"strings"
	"time"

	"github.com/google/uuid"
)

type CategoryService struct {
	ctx    context.Context
	db     *sql.DB
	config *appconf.AppConfig
}

func NewCategoryService() *CategoryService {
	return &CategoryService{}
}

//wails:ignore
func (s *CategoryService) Init(ctx context.Context, db *sql.DB, config *appconf.AppConfig) {
	s.ctx = ctx
	s.db = db
	s.config = config
	s.ensureSystemCategories()
}

func (s *CategoryService) ensureSystemCategories() {
	var count int
	err := s.db.QueryRow("SELECT count(*) FROM categories WHERE id = ?", gamehelper.SystemFavoritesCategoryID).Scan(&count)
	if err != nil {
		applog.LogErrorf(s.ctx, "Error checking system category: %v", err)
		return
	}

	if count > 0 {
		return
	}

	var legacyID string
	err = s.db.QueryRow(`
		SELECT id
		FROM categories
		WHERE is_system = true AND name = ?
		ORDER BY created_at ASC, id ASC
		LIMIT 1
	`, gamehelper.SystemFavoritesCategoryName).Scan(&legacyID)
	switch {
	case err == sql.ErrNoRows:
		now := time.Now()
		_, err = s.db.Exec(`
			INSERT INTO categories (id, name, emoji, is_system, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)
		`, gamehelper.SystemFavoritesCategoryID, gamehelper.SystemFavoritesCategoryName, "❤️", true, now, now)
		if err != nil {
			applog.LogErrorf(s.ctx, "Error creating system category: %v", err)
		}
	case err != nil:
		applog.LogErrorf(s.ctx, "Error checking legacy system category: %v", err)
	default:
		tx, beginErr := s.db.Begin()
		if beginErr != nil {
			applog.LogErrorf(s.ctx, "Error beginning system category normalization: %v", beginErr)
			return
		}
		defer tx.Rollback()

		if _, err := tx.Exec(`
			UPDATE categories
			SET id = ?, updated_at = ?
			WHERE id = ?
		`, gamehelper.SystemFavoritesCategoryID, time.Now(), legacyID); err != nil {
			applog.LogErrorf(s.ctx, "Error normalizing system category: %v", err)
			return
		}

		if err := tx.Commit(); err != nil {
			applog.LogErrorf(s.ctx, "Error committing system category normalization: %v", err)
		}
	}
}

func (s *CategoryService) GetCategories() ([]vo.CategoryVO, error) {
	query := `
		SELECT c.id, c.name, COALESCE(c.emoji, '') as emoji, c.is_system, c.created_at, c.updated_at, COUNT(gc.game_id) as game_count
		FROM categories c
		LEFT JOIN game_categories gc ON c.id = gc.category_id
		GROUP BY c.id, c.name, c.emoji, c.is_system, c.created_at, c.updated_at
		ORDER BY c.created_at
	`
	rows, err := s.db.Query(query)
	if err != nil {
		applog.LogErrorf(s.ctx, "GetCategories: failed to query categories: %v", err)
		return nil, err
	}
	defer rows.Close()

	categories := make([]vo.CategoryVO, 0)
	for rows.Next() {
		var c vo.CategoryVO
		if err := rows.Scan(&c.ID, &c.Name, &c.Emoji, &c.IsSystem, &c.CreatedAt, &c.UpdatedAt, &c.GameCount); err != nil {
			applog.LogErrorf(s.ctx, "GetCategories: failed to scan row: %v", err)
			return nil, err
		}
		c.PreviewGames = make([]vo.CategoryPreviewGameVO, 0, 3)
		categories = append(categories, c)
	}
	if err := rows.Err(); err != nil {
		applog.LogErrorf(s.ctx, "GetCategories: failed while reading category rows: %v", err)
		return nil, err
	}

	categoryIndexByID := make(map[string]int, len(categories))
	for index := range categories {
		categoryIndexByID[categories[index].ID] = index
	}

	previewRows, err := s.db.Query(`
		SELECT category_id, id, name, cover_url, cover_source_url, is_nsfw
		FROM (
			SELECT
				gc.category_id,
				g.id,
				g.name,
				COALESCE(g.cover_url, '') AS cover_url,
				COALESCE(g.cover_source_url, '') AS cover_source_url,
				COALESCE(g.is_nsfw, false) AS is_nsfw,
				ROW_NUMBER() OVER (
					PARTITION BY gc.category_id
					ORDER BY gc.updated_at DESC NULLS LAST, g.updated_at DESC NULLS LAST, g.created_at DESC NULLS LAST, g.id ASC
				) AS preview_rank
			FROM game_categories gc
			INNER JOIN games g ON g.id = gc.game_id
			WHERE
				TRIM(COALESCE(g.cover_url, '')) <> ''
				OR TRIM(COALESCE(g.cover_source_url, '')) <> ''
		) ranked_previews
		WHERE preview_rank <= 3
		ORDER BY category_id, preview_rank
	`)
	if err != nil {
		applog.LogErrorf(s.ctx, "GetCategories: failed to query preview games: %v", err)
		return nil, err
	}
	defer previewRows.Close()

	for previewRows.Next() {
		var categoryID string
		var preview vo.CategoryPreviewGameVO
		if err := previewRows.Scan(
			&categoryID,
			&preview.ID,
			&preview.Name,
			&preview.CoverURL,
			&preview.CoverSourceURL,
			&preview.IsNSFW,
		); err != nil {
			applog.LogErrorf(s.ctx, "GetCategories: failed to scan preview game row: %v", err)
			return nil, err
		}
		if categoryIndex, ok := categoryIndexByID[categoryID]; ok {
			categories[categoryIndex].PreviewGames = append(categories[categoryIndex].PreviewGames, preview)
		}
	}
	if err := previewRows.Err(); err != nil {
		applog.LogErrorf(s.ctx, "GetCategories: failed while reading preview game rows: %v", err)
		return nil, err
	}
	return categories, nil
}

func (s *CategoryService) GetCategoryByID(id string) (vo.CategoryVO, error) {
	var c vo.CategoryVO
	query := `
		SELECT c.id, c.name, COALESCE(c.emoji, '') as emoji, c.is_system, c.created_at, c.updated_at, COUNT(gc.game_id) as game_count
		FROM categories c
		LEFT JOIN game_categories gc ON c.id = gc.category_id
		WHERE c.id = ?
		GROUP BY c.id, c.name, c.emoji, c.is_system, c.created_at, c.updated_at
	`
	err := s.db.QueryRow(query, id).Scan(&c.ID, &c.Name, &c.Emoji, &c.IsSystem, &c.CreatedAt, &c.UpdatedAt, &c.GameCount)
	if err != nil {
		if err == sql.ErrNoRows {
			applog.LogWarningf(s.ctx, "GetCategoryByID: category not found with id: %s", id)
		} else {
			applog.LogErrorf(s.ctx, "GetCategoryByID: failed to query category %s: %v", id, err)
		}
		return c, err
	}
	c.PreviewGames = make([]vo.CategoryPreviewGameVO, 0)
	return c, nil
}

func (s *CategoryService) AddCategory(name string, emoji string) error {
	id := uuid.New().String()
	now := time.Now()
	_, err := s.db.Exec(`
		       INSERT INTO categories (id, name, emoji, is_system, created_at, updated_at)
		       VALUES (?, ?, ?, ?, ?, ?)
	       `, id, name, emoji, false, now, now)
	if err != nil {
		applog.LogErrorf(s.ctx, "AddCategory: failed to insert category %s: %v", name, err)
	}
	if err == nil {
		if clearErr := cloudsync.DeleteTombstone(s.ctx, s.db, cloudsync.EntityCategory, id); clearErr != nil {
			applog.LogWarningf(s.ctx, "AddCategory: failed to clear category tombstone %s: %v", id, clearErr)
		}
	}
	return err
}

func (s *CategoryService) UpdateCategory(id, name, emoji string) error {
	var isSystem bool
	err := s.db.QueryRow("SELECT is_system FROM categories WHERE id = ?", id).Scan(&isSystem)
	if err != nil {
		applog.LogErrorf(s.ctx, "UpdateCategory: failed to query is_system for id %s: %v", id, err)
		return err
	}
	if isSystem {
		applog.LogWarningf(s.ctx, "UpdateCategory: attempt to update system category %s", id)
		return fmt.Errorf("cannot update system category")
	}

	now := time.Now()
	_, err = s.db.Exec("UPDATE categories SET name = ?, emoji = ?, updated_at = ? WHERE id = ?", name, emoji, now, id)
	if err != nil {
		applog.LogErrorf(s.ctx, "UpdateCategory: failed to update category %s to name %s: %v", id, name, err)
	}
	if err == nil {
		if clearErr := cloudsync.DeleteTombstone(s.ctx, s.db, cloudsync.EntityCategory, id); clearErr != nil {
			applog.LogWarningf(s.ctx, "UpdateCategory: failed to clear category tombstone %s: %v", id, clearErr)
		}
	}
	return err
}

func (s *CategoryService) AddGameToCategory(gameID, categoryID string) error {
	now := time.Now()
	_, err := s.db.Exec(`
		INSERT INTO game_categories (game_id, category_id, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT (game_id, category_id) DO UPDATE SET updated_at = EXCLUDED.updated_at
	`, gameID, categoryID, now)
	if err != nil {
		applog.LogErrorf(s.ctx, "AddGameToCategory: failed to add game %s to category %s: %v", gameID, categoryID, err)
	}
	if err == nil {
		if clearErr := cloudsync.DeleteTombstone(s.ctx, s.db, cloudsync.EntityGameCategory, cloudsync.RelationTombstoneID(gameID, categoryID)); clearErr != nil {
			applog.LogWarningf(s.ctx, "AddGameToCategory: failed to clear relation tombstone for %s/%s: %v", gameID, categoryID, clearErr)
		}
	}
	return err
}

func (s *CategoryService) AddGamesToCategories(gameIDs []string, categoryIDs []string) error {
	gameIDs = utils.UniqueNonEmptyStrings(gameIDs)
	categoryIDs = utils.UniqueNonEmptyStrings(categoryIDs)
	if len(gameIDs) == 0 || len(categoryIDs) == 0 {
		return nil
	}

	tx, err := s.db.Begin()
	if err != nil {
		applog.LogErrorf(s.ctx, "AddGamesToCategories: failed to begin transaction: %v", err)
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO game_categories (game_id, category_id, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT (game_id, category_id) DO UPDATE SET updated_at = EXCLUDED.updated_at
	`)
	if err != nil {
		applog.LogErrorf(s.ctx, "AddGamesToCategories: failed to prepare statement: %v", err)
		return err
	}
	defer stmt.Close()

	for _, gameID := range gameIDs {
		for _, categoryID := range categoryIDs {
			if _, err := stmt.Exec(gameID, categoryID, time.Now()); err != nil {
				applog.LogErrorf(s.ctx, "AddGamesToCategories: failed to add game %s to category %s: %v", gameID, categoryID, err)
				return err
			}
			if err := cloudsync.DeleteTombstone(s.ctx, tx, cloudsync.EntityGameCategory, cloudsync.RelationTombstoneID(gameID, categoryID)); err != nil {
				return err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		applog.LogErrorf(s.ctx, "AddGamesToCategories: failed to commit transaction: %v", err)
		return err
	}
	return nil
}

func (s *CategoryService) RemoveGameFromCategory(gameID, categoryID string) error {
	result, err := s.db.Exec("DELETE FROM game_categories WHERE game_id = ? AND category_id = ?", gameID, categoryID)
	if err != nil {
		applog.LogErrorf(s.ctx, "RemoveGameFromCategory: failed to remove game %s from category %s: %v", gameID, categoryID, err)
	}
	if err == nil {
		rowsAffected, rowsErr := result.RowsAffected()
		if rowsErr != nil {
			return rowsErr
		}
		if rowsAffected > 0 {
			if tombstoneErr := cloudsync.UpsertTombstone(s.ctx, s.db, cloudsync.EntityGameCategory, cloudsync.RelationTombstoneID(gameID, categoryID), time.Now()); tombstoneErr != nil {
				return tombstoneErr
			}
		}
	}
	return err
}

func (s *CategoryService) RemoveGamesFromCategory(gameIDs []string, categoryID string) error {
	gameIDs = utils.UniqueNonEmptyStrings(gameIDs)
	if len(gameIDs) == 0 {
		return nil
	}

	placeholders := utils.BuildPlaceholders(len(gameIDs))
	args := make([]interface{}, 0, len(gameIDs)+1)
	args = append(args, categoryID)
	for _, gameID := range gameIDs {
		args = append(args, gameID)
	}

	query := fmt.Sprintf("DELETE FROM game_categories WHERE category_id = ? AND game_id IN (%s)", placeholders)
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(s.ctx, fmt.Sprintf("SELECT game_id FROM game_categories WHERE category_id = ? AND game_id IN (%s)", placeholders), args...)
	if err != nil {
		return err
	}
	var tombstoneIDs []string
	for rows.Next() {
		var gameID string
		if scanErr := rows.Scan(&gameID); scanErr != nil {
			rows.Close()
			return scanErr
		}
		tombstoneIDs = append(tombstoneIDs, cloudsync.RelationTombstoneID(gameID, categoryID))
	}
	rows.Close()

	_, err = tx.Exec(query, args...)
	if err != nil {
		applog.LogErrorf(s.ctx, "RemoveGamesFromCategory: failed to remove games from category %s: %v", categoryID, err)
		return err
	}
	for _, tombstoneID := range tombstoneIDs {
		if tombstoneErr := cloudsync.UpsertTombstone(s.ctx, tx, cloudsync.EntityGameCategory, tombstoneID, time.Now()); tombstoneErr != nil {
			return tombstoneErr
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return err
}

func (s *CategoryService) DeleteCategory(id string) error {
	var isSystem bool
	err := s.db.QueryRow("SELECT is_system FROM categories WHERE id = ?", id).Scan(&isSystem)
	if err != nil {
		applog.LogErrorf(s.ctx, "DeleteCategory: failed to query is_system for id %s: %v", id, err)
		return err
	}
	if isSystem {
		applog.LogWarningf(s.ctx, "DeleteCategory: attempt to delete system category %s", id)
		return fmt.Errorf("cannot delete system category")
	}

	tx, err := s.db.Begin()
	if err != nil {
		applog.LogErrorf(s.ctx, "DeleteCategory: failed to begin transaction for id %s: %v", id, err)
		return err
	}
	defer tx.Rollback()

	relationRows, err := tx.QueryContext(s.ctx, "SELECT game_id FROM game_categories WHERE category_id = ?", id)
	if err != nil {
		return err
	}
	var relationTombstones []string
	for relationRows.Next() {
		var gameID string
		if scanErr := relationRows.Scan(&gameID); scanErr != nil {
			relationRows.Close()
			return scanErr
		}
		relationTombstones = append(relationTombstones, cloudsync.RelationTombstoneID(gameID, id))
	}
	relationRows.Close()

	_, err = tx.Exec("DELETE FROM game_categories WHERE category_id = ?", id)
	if err != nil {
		applog.LogErrorf(s.ctx, "DeleteCategory: failed to delete game_categories for id %s: %v", id, err)
		return err
	}

	for _, tombstoneID := range relationTombstones {
		if tombstoneErr := cloudsync.UpsertTombstone(s.ctx, tx, cloudsync.EntityGameCategory, tombstoneID, time.Now()); tombstoneErr != nil {
			return tombstoneErr
		}
	}

	_, err = tx.Exec("DELETE FROM categories WHERE id = ?", id)
	if err != nil {
		applog.LogErrorf(s.ctx, "DeleteCategory: failed to delete category for id %s: %v", id, err)
		return err
	}

	if tombstoneErr := cloudsync.UpsertTombstone(s.ctx, tx, cloudsync.EntityCategory, id, time.Now()); tombstoneErr != nil {
		return tombstoneErr
	}

	if err := tx.Commit(); err != nil {
		applog.LogErrorf(s.ctx, "DeleteCategory: failed to commit transaction for id %s: %v", id, err)
		return err
	}
	return nil
}

func (s *CategoryService) DeleteCategories(ids []string) error {
	ids = utils.UniqueNonEmptyStrings(ids)
	if len(ids) == 0 {
		return nil
	}

	placeholders := utils.BuildPlaceholders(len(ids))
	args := make([]interface{}, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}

	tx, err := s.db.Begin()
	if err != nil {
		applog.LogErrorf(s.ctx, "DeleteCategories: failed to begin transaction: %v", err)
		return err
	}
	defer tx.Rollback()

	queryDeleteRelations := fmt.Sprintf(`
		DELETE FROM game_categories
		WHERE category_id IN (
			SELECT id FROM categories WHERE id IN (%s) AND is_system = false
		)
	`, placeholders)

	relationRows, err := tx.QueryContext(s.ctx, fmt.Sprintf(`
		SELECT game_id, category_id
		FROM game_categories
		WHERE category_id IN (
			SELECT id FROM categories WHERE id IN (%s) AND is_system = false
		)
	`, placeholders), args...)
	if err != nil {
		return err
	}
	var relationTombstones []string
	for relationRows.Next() {
		var gameID string
		var categoryID string
		if scanErr := relationRows.Scan(&gameID, &categoryID); scanErr != nil {
			relationRows.Close()
			return scanErr
		}
		relationTombstones = append(relationTombstones, cloudsync.RelationTombstoneID(gameID, categoryID))
	}
	relationRows.Close()

	if _, err := tx.Exec(queryDeleteRelations, args...); err != nil {
		applog.LogErrorf(s.ctx, "DeleteCategories: failed to delete game_categories: %v", err)
		return err
	}

	now := time.Now()
	for _, tombstoneID := range relationTombstones {
		if tombstoneErr := cloudsync.UpsertTombstone(s.ctx, tx, cloudsync.EntityGameCategory, tombstoneID, now); tombstoneErr != nil {
			return tombstoneErr
		}
	}
	for _, id := range ids {
		if tombstoneErr := cloudsync.UpsertTombstone(s.ctx, tx, cloudsync.EntityCategory, id, now); tombstoneErr != nil {
			return tombstoneErr
		}
	}

	queryDeleteCategories := fmt.Sprintf("DELETE FROM categories WHERE id IN (%s) AND is_system = false", placeholders)
	if _, err := tx.Exec(queryDeleteCategories, args...); err != nil {
		applog.LogErrorf(s.ctx, "DeleteCategories: failed to delete categories: %v", err)
		return err
	}

	if err := tx.Commit(); err != nil {
		applog.LogErrorf(s.ctx, "DeleteCategories: failed to commit transaction: %v", err)
		return err
	}
	return nil
}

func (s *CategoryService) GetGamesByCategory(categoryID string) ([]models.Game, error) {
	resp, err := s.GetCategoryGames(vo.CategoryGameListRequest{
		CategoryID: categoryID,
		GameListRequest: vo.GameListRequest{
			Limit: gamehelper.MaxGameListLimit,
		},
	})
	if err != nil {
		return nil, err
	}
	return resp.Games, nil
}

func (s *CategoryService) GetCategoryGames(req vo.CategoryGameListRequest) (vo.GameListResponse, error) {
	if strings.TrimSpace(req.CategoryID) == "" {
		return vo.GameListResponse{}, fmt.Errorf("category id is required")
	}
	resp, err := gamehelper.QueryGameList(s.ctx, s.db, req.GameListRequest, gamehelper.GameListScope{
		JoinClause:  "JOIN game_categories gc ON g.id = gc.game_id",
		WhereClause: "gc.category_id = ?",
		Args:        []interface{}{req.CategoryID},
	})
	if err != nil {
		applog.LogErrorf(s.ctx, "GetCategoryGames: failed to query games for category %s: %v", req.CategoryID, err)
		return resp, err
	}
	return resp, nil
}

func (s *CategoryService) SearchCategoryGameCandidates(req vo.CategoryGameCandidateRequest) (vo.GameListResponse, error) {
	if strings.TrimSpace(req.CategoryID) == "" {
		return vo.GameListResponse{}, fmt.Errorf("category id is required")
	}
	resp, err := gamehelper.QueryGameList(s.ctx, s.db, vo.GameListRequest{
		Limit:       req.Limit,
		Offset:      req.Offset,
		SearchQuery: req.SearchQuery,
		SortBy:      enums.GameListSortByName,
		SortOrder:   enums.SortOrderAsc,
	}, gamehelper.GameListScope{
		WhereClause: `NOT EXISTS (
			SELECT 1
			FROM game_categories gc
			WHERE gc.game_id = g.id AND gc.category_id = ?
		)`,
		Args: []interface{}{req.CategoryID},
	})
	if err != nil {
		applog.LogErrorf(s.ctx, "SearchCategoryGameCandidates: failed to query candidates for category %s: %v", req.CategoryID, err)
		return resp, err
	}
	return resp, nil
}

func (s *CategoryService) GetCategoriesByGame(gameID string) ([]vo.CategoryVO, error) {
	query := `
		SELECT c.id, c.name, COALESCE(c.emoji, '') as emoji, c.is_system, c.created_at, c.updated_at, COUNT(gc.game_id) as game_count
		FROM categories c
		INNER JOIN game_categories gc ON c.id = gc.category_id
		WHERE gc.game_id = ?
		GROUP BY c.id, c.name, c.emoji, c.is_system, c.created_at, c.updated_at
		ORDER BY c.created_at
	`
	rows, err := s.db.Query(query, gameID)
	if err != nil {
		applog.LogErrorf(s.ctx, "GetCategoriesByGame: failed to query categories for game %s: %v", gameID, err)
		return nil, err
	}
	defer rows.Close()

	categories := make([]vo.CategoryVO, 0)
	for rows.Next() {
		var c vo.CategoryVO
		if err := rows.Scan(&c.ID, &c.Name, &c.Emoji, &c.IsSystem, &c.CreatedAt, &c.UpdatedAt, &c.GameCount); err != nil {
			applog.LogErrorf(s.ctx, "GetCategoriesByGame: failed to scan row for game %s: %v", gameID, err)
			return nil, err
		}
		c.PreviewGames = make([]vo.CategoryPreviewGameVO, 0)
		categories = append(categories, c)
	}
	return categories, nil
}
