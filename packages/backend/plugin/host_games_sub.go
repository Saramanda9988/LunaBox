package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"lunabox/backend/common/enums"
	"lunabox/backend/models"
)

// ─────────────────────────── ctx.games.tags ───────────────────────────

func (p *Plugin) buildGameTagsAPI() map[string]any {
	tagSvc := func() error {
		if p.manager.deps.Tag == nil {
			return fmt.Errorf("TagService 未初始化")
		}
		return nil
	}
	return map[string]any{
		"list": p.asyncNative("games.tags.list", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := tagSvc(); err != nil {
				return nil, err
			}
			gameID, _ := jsonArg[string](args, 0)
			return p.manager.deps.Tag.GetTagsByGame(gameID)
		}),
		"add": p.asyncNative("games.tags.add", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := tagSvc(); err != nil {
				return nil, err
			}
			gameID, _ := jsonArg[string](args, 0)
			name, _ := jsonArg[string](args, 1)
			if err := p.manager.deps.Tag.AddUserTag(gameID, strings.TrimSpace(name)); err != nil {
				return nil, err
			}
			p.notifyLibraryChanged()
			return p.manager.deps.Tag.GetTagsByGame(gameID)
		}),
		"remove": p.asyncNative("games.tags.remove", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := tagSvc(); err != nil {
				return nil, err
			}
			tagID, _ := jsonArg[string](args, 0)
			if err := p.manager.deps.Tag.DeleteTag(tagID); err != nil {
				return nil, err
			}
			p.notifyLibraryChanged()
			return nil, nil
		}),
		"search": p.asyncNative("games.tags.search", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := tagSvc(); err != nil {
				return nil, err
			}
			query, _ := jsonArg[string](args, 0)
			return p.manager.deps.Tag.SearchTagsInLibrary(query)
		}),
		"gameIds": p.asyncNative("games.tags.gameIds", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := tagSvc(); err != nil {
				return nil, err
			}
			name, _ := jsonArg[string](args, 0)
			return p.manager.deps.Tag.GetGameIDsByTag(name)
		}),
	}
}

// ─────────────────────────── ctx.games.sources ───────────────────────────

func (p *Plugin) buildGameSourcesAPI() map[string]any {
	gameSvc := func() error {
		if p.manager.deps.Game == nil {
			return fmt.Errorf("GameService 未初始化")
		}
		return nil
	}
	return map[string]any{
		"list": p.asyncNative("games.sources.list", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := gameSvc(); err != nil {
				return nil, err
			}
			gameID, _ := jsonArg[string](args, 0)
			return p.manager.deps.Game.GetGameMetadataSources(gameID)
		}),
		"upsert": p.asyncNative("games.sources.upsert", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := gameSvc(); err != nil {
				return nil, err
			}
			gameID, _ := jsonArg[string](args, 0)
			source, _ := jsonArg[string](args, 1)
			sourceID, _ := jsonArg[string](args, 2)
			if err := p.manager.deps.Game.UpsertGameMetadataSource(gameID, enums.SourceType(strings.TrimSpace(source)), strings.TrimSpace(sourceID)); err != nil {
				return nil, err
			}
			p.notifyLibraryChanged()
			return p.manager.deps.Game.GetGameMetadataSources(gameID)
		}),
		"setDefault": p.asyncNative("games.sources.setDefault", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := gameSvc(); err != nil {
				return nil, err
			}
			gameID, _ := jsonArg[string](args, 0)
			source, _ := jsonArg[string](args, 1)
			if err := p.manager.deps.Game.SetDefaultMetadataSource(gameID, enums.SourceType(strings.TrimSpace(source))); err != nil {
				return nil, err
			}
			p.notifyLibraryChanged()
			return nil, nil
		}),
		"remove": p.asyncNative("games.sources.remove", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := gameSvc(); err != nil {
				return nil, err
			}
			gameID, _ := jsonArg[string](args, 0)
			source, _ := jsonArg[string](args, 1)
			if err := p.manager.deps.Game.DeleteGameMetadataSource(gameID, enums.SourceType(strings.TrimSpace(source))); err != nil {
				return nil, err
			}
			p.notifyLibraryChanged()
			return nil, nil
		}),
	}
}

// ─────────────────────────── ctx.games.sessions ───────────────────────────

func (p *Plugin) buildGameSessionsAPI() map[string]any {
	sessionSvc := func() error {
		if p.manager.deps.Session == nil {
			return fmt.Errorf("SessionService 未初始化")
		}
		return nil
	}
	return map[string]any{
		"list": p.asyncNative("games.sessions.list", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := sessionSvc(); err != nil {
				return nil, err
			}
			gameID, _ := jsonArg[string](args, 0)
			return p.manager.deps.Session.GetPlaySessions(gameID)
		}),
		"add": p.asyncNative("games.sessions.add", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := sessionSvc(); err != nil {
				return nil, err
			}
			gameID, _ := jsonArg[string](args, 0)
			input, err := jsonArg[struct {
				StartTime time.Time `json:"start_time"`
				Duration  int       `json:"duration"`
			}](args, 1)
			if err != nil {
				return nil, err
			}
			if input.StartTime.IsZero() {
				return nil, fmt.Errorf("start_time 不能为空")
			}
			session, err := p.manager.deps.Session.AddPlaySession(gameID, input.StartTime, input.Duration)
			if err != nil {
				return nil, err
			}
			p.notifyLibraryChanged()
			return session, nil
		}),
		"update": p.asyncNative("games.sessions.update", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := sessionSvc(); err != nil {
				return nil, err
			}
			session, err := jsonArg[models.PlaySession](args, 0)
			if err != nil {
				return nil, err
			}
			if _, err := requireID(session.ID, "游玩记录 ID"); err != nil {
				return nil, err
			}
			if err := p.manager.deps.Session.UpdatePlaySession(session); err != nil {
				return nil, err
			}
			p.notifyLibraryChanged()
			return nil, nil
		}),
		"remove": p.asyncNative("games.sessions.remove", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := sessionSvc(); err != nil {
				return nil, err
			}
			sessionID, _ := jsonArg[string](args, 0)
			if err := p.manager.deps.Session.DeletePlaySession(sessionID); err != nil {
				return nil, err
			}
			p.notifyLibraryChanged()
			return nil, nil
		}),
	}
}

// ─────────────────────────── ctx.games.progress / review ───────────────────────────

func (p *Plugin) buildGameProgressAPI() map[string]any {
	progressSvc := func() error {
		if p.manager.deps.Progress == nil {
			return fmt.Errorf("GameProgressService 未初始化")
		}
		return nil
	}
	return map[string]any{
		"get": p.asyncNative("games.progress.get", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := progressSvc(); err != nil {
				return nil, err
			}
			gameID, _ := jsonArg[string](args, 0)
			return p.manager.deps.Progress.GetGameProgress(gameID)
		}),
		"list": p.asyncNative("games.progress.list", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := progressSvc(); err != nil {
				return nil, err
			}
			gameID, _ := jsonArg[string](args, 0)
			return p.manager.deps.Progress.ListGameProgresses(gameID)
		}),
		"save": p.asyncNative("games.progress.save", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := progressSvc(); err != nil {
				return nil, err
			}
			gp, err := jsonArg[models.GameProgress](args, 0)
			if err != nil {
				return nil, err
			}
			if _, err := requireID(gp.GameID, "game_id"); err != nil {
				return nil, err
			}
			return p.manager.deps.Progress.UpsertGameProgress(gp)
		}),
		"clear": p.asyncNative("games.progress.clear", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := progressSvc(); err != nil {
				return nil, err
			}
			gameID, _ := jsonArg[string](args, 0)
			return nil, p.manager.deps.Progress.DeleteGameProgress(gameID)
		}),
	}
}

func (p *Plugin) buildGameReviewAPI() map[string]any {
	reviewSvc := func() error {
		if p.manager.deps.Review == nil {
			return fmt.Errorf("GameReviewService 未初始化")
		}
		return nil
	}
	return map[string]any{
		"get": p.asyncNative("games.review.get", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := reviewSvc(); err != nil {
				return nil, err
			}
			gameID, _ := jsonArg[string](args, 0)
			return p.manager.deps.Review.GetGameReview(gameID)
		}),
		"save": p.asyncNative("games.review.save", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := reviewSvc(); err != nil {
				return nil, err
			}
			review, err := jsonArg[models.GameReview](args, 0)
			if err != nil {
				return nil, err
			}
			if _, err := requireID(review.GameID, "game_id"); err != nil {
				return nil, err
			}
			return p.manager.deps.Review.SaveGameReview(review)
		}),
	}
}

// ─────────────────────────── ctx.categories ───────────────────────────

func (p *Plugin) buildCategoriesAPI() map[string]any {
	catSvc := func() error {
		if p.manager.deps.Category == nil {
			return fmt.Errorf("CategoryService 未初始化")
		}
		return nil
	}
	return map[string]any{
		"list": p.asyncNative("categories.list", func(_ context.Context, _ []json.RawMessage) (any, error) {
			if err := catSvc(); err != nil {
				return nil, err
			}
			return p.manager.deps.Category.GetCategories()
		}),
		"get": p.asyncNative("categories.get", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := catSvc(); err != nil {
				return nil, err
			}
			id, _ := jsonArg[string](args, 0)
			return p.manager.deps.Category.GetCategoryByID(id)
		}),
		"listByGame": p.asyncNative("categories.listByGame", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := catSvc(); err != nil {
				return nil, err
			}
			gameID, _ := jsonArg[string](args, 0)
			return p.manager.deps.Category.GetCategoriesByGame(gameID)
		}),
		"games": p.asyncNative("categories.games", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := catSvc(); err != nil {
				return nil, err
			}
			id, _ := jsonArg[string](args, 0)
			return p.manager.deps.Category.GetGamesByCategory(id)
		}),
		"create": p.asyncNative("categories.create", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := catSvc(); err != nil {
				return nil, err
			}
			input, _ := jsonArg[struct {
				Name  string `json:"name"`
				Emoji string `json:"emoji"`
			}](args, 0)
			if err := p.manager.deps.Category.AddCategory(input.Name, input.Emoji); err != nil {
				return nil, err
			}
			p.notifyLibraryChanged()
			cats, err := p.manager.deps.Category.GetCategories()
			if err != nil {
				return nil, err
			}
			for i := len(cats) - 1; i >= 0; i-- {
				if cats[i].Name == input.Name {
					return cats[i], nil
				}
			}
			return nil, nil
		}),
		"update": p.asyncNative("categories.update", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := catSvc(); err != nil {
				return nil, err
			}
			id, _ := jsonArg[string](args, 0)
			patch, _ := jsonArg[struct {
				Name  *string `json:"name"`
				Emoji *string `json:"emoji"`
			}](args, 1)
			cur, err := p.manager.deps.Category.GetCategoryByID(id)
			if err != nil {
				return nil, err
			}
			name, emoji := cur.Name, cur.Emoji
			if patch.Name != nil {
				name = *patch.Name
			}
			if patch.Emoji != nil {
				emoji = *patch.Emoji
			}
			if err := p.manager.deps.Category.UpdateCategory(id, name, emoji); err != nil {
				return nil, err
			}
			p.notifyLibraryChanged()
			return nil, nil
		}),
		"delete": p.asyncNative("categories.delete", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := catSvc(); err != nil {
				return nil, err
			}
			id, _ := jsonArg[string](args, 0)
			if err := p.manager.deps.Category.DeleteCategory(id); err != nil {
				return nil, err
			}
			p.notifyLibraryChanged()
			return nil, nil
		}),
		"addGames": p.asyncNative("categories.addGames", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := catSvc(); err != nil {
				return nil, err
			}
			catID, _ := jsonArg[string](args, 0)
			gameIDs, _ := jsonArg[[]string](args, 1)
			if err := p.manager.deps.Category.AddGamesToCategories(gameIDs, []string{catID}); err != nil {
				return nil, err
			}
			p.notifyLibraryChanged()
			return nil, nil
		}),
		"removeGames": p.asyncNative("categories.removeGames", func(_ context.Context, args []json.RawMessage) (any, error) {
			if err := catSvc(); err != nil {
				return nil, err
			}
			catID, _ := jsonArg[string](args, 0)
			gameIDs, _ := jsonArg[[]string](args, 1)
			if err := p.manager.deps.Category.RemoveGamesFromCategory(gameIDs, catID); err != nil {
				return nil, err
			}
			p.notifyLibraryChanged()
			return nil, nil
		}),
	}
}
