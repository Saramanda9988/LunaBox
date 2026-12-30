package test

import (
	"context"
	"encoding/json"
	"io"
	"lunabox/backend/appconf"
	"lunabox/backend/common/enums"
	"lunabox/backend/models"
	"lunabox/backend/service"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestGameReviewServiceSaveAndSync(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	const gameID = "review-game"
	insertBangumiGame(t, db, gameID, enums.StatusCompleted, enums.Bangumi, "42")
	if _, err := db.Exec(`
		INSERT INTO game_metadata_sources (game_id, source_type, source_id, cached_at, created_at, updated_at)
		VALUES
			(?, 'bangumi', '42', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			(?, 'hikarinagi', '84', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`, gameID, gameID); err != nil {
		t.Fatalf("insert review metadata sources: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO play_sessions (id, game_id, start_time, end_time, duration, updated_at)
		VALUES
			('review-session-1', ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 3600, CURRENT_TIMESTAMP),
			('review-session-2', ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 125, CURRENT_TIMESTAMP)
	`, gameID, gameID); err != nil {
		t.Fatalf("insert review play sessions: %v", err)
	}

	requestBodies := make(map[string]map[string]any)
	var requestMu sync.Mutex
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read review request: %v", err)
		}
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatalf("decode review request: %v", err)
		}
		requestMu.Lock()
		requestBodies[r.URL.Path] = payload
		requestMu.Unlock()

		switch r.URL.Path {
		case "/v0/users/-/collections/42":
			w.WriteHeader(http.StatusNoContent)
		case "/v4/me/records/galgames/84":
			if r.Method != http.MethodPatch {
				t.Fatalf("unexpected hikarinagi review method: %s", r.Method)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"success":true,"data":{}}`)
		default:
			t.Fatalf("unexpected review endpoint: %s", r.URL.Path)
		}
	}))
	defer testServer.Close()

	config := &appconf.AppConfig{
		BangumiAccessToken:       "bangumi-token",
		BangumiTokenExpiresAt:    time.Now().Add(time.Hour).Format(time.RFC3339),
		HikarinagiAccessToken:    "hikarinagi-token",
		HikarinagiTokenExpiresAt: time.Now().Add(time.Hour).Format(time.RFC3339),
	}
	bangumiSvc := service.NewBangumiService()
	bangumiSvc.SetHTTPClient(newBangumiHTTPClient(t, testServer.URL))
	bangumiSvc.Init(context.Background(), db, config)
	hikarinagiSvc := service.NewHikarinagiService()
	hikarinagiSvc.SetHTTPClient(newBangumiHTTPClient(t, testServer.URL))
	hikarinagiSvc.Init(context.Background(), db, config)

	reviewSvc := service.NewGameReviewService()
	reviewSvc.Init(context.Background(), db, config)
	reviewSvc.SetBangumiService(bangumiSvc)
	reviewSvc.SetHikarinagiService(hikarinagiSvc)

	rating := 9
	saved, err := reviewSvc.SaveGameReview(models.GameReview{
		GameID:    gameID,
		Rating:    &rating,
		Content:   "值得体验",
		IsSpoiler: true,
	})
	if err != nil {
		t.Fatalf("save game review: %v", err)
	}
	if saved == nil || saved.Rating == nil || *saved.Rating != 9 || saved.Content != "值得体验" || !saved.IsSpoiler {
		t.Fatalf("unexpected saved review: %+v", saved)
	}

	result, err := reviewSvc.SyncGameReview(gameID, []enums.SourceType{enums.Bangumi, enums.Hikarinagi})
	if err != nil {
		t.Fatalf("sync game review: %v", err)
	}
	if result.Succeeded != 2 || result.Failed != 0 {
		t.Fatalf("unexpected review sync result: %+v", result)
	}

	requestMu.Lock()
	defer requestMu.Unlock()
	bangumiBody := requestBodies["/v0/users/-/collections/42"]
	if bangumiBody["rate"] != float64(9) || bangumiBody["comment"] != "值得体验" {
		t.Fatalf("unexpected Bangumi review payload: %+v", bangumiBody)
	}
	hikarinagiBody := requestBodies["/v4/me/records/galgames/84"]
	reviewObj, ok := hikarinagiBody["review"].(map[string]any)
	if !ok {
		t.Fatalf("expected Hikarinagi review object, got %+v", hikarinagiBody)
	}
	if hikarinagiBody["score"] != float64(9) || reviewObj["text"] != "值得体验" || reviewObj["spoiler"] != true || hikarinagiBody["time_to_finish_minutes"] != float64(62) {
		t.Fatalf("unexpected Hikarinagi review payload: %+v", hikarinagiBody)
	}
}

func TestGameReviewServiceRejectsInvalidRating(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()
	insertBangumiGame(t, db, "invalid-review", enums.StatusNotStarted, enums.Local, "")

	svc := service.NewGameReviewService()
	svc.Init(context.Background(), db, &appconf.AppConfig{})
	rating := 11
	if _, err := svc.SaveGameReview(models.GameReview{GameID: "invalid-review", Rating: &rating}); err == nil {
		t.Fatal("expected invalid rating error")
	}
}

func TestGameReviewServiceSyncClearsEmptyHikarinagiReviewAndOmitsZeroPlaytime(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	const gameID = "review-clear-game"
	insertBangumiGame(t, db, gameID, enums.StatusCompleted, enums.Hikarinagi, "95")

	var rawBody []byte
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/v4/me/records/galgames/95" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var err error
		rawBody, err = io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read review request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"success":true,"data":{}}`)
	}))
	defer testServer.Close()

	config := &appconf.AppConfig{
		HikarinagiAccessToken:    "hikarinagi-token",
		HikarinagiTokenExpiresAt: time.Now().Add(time.Hour).Format(time.RFC3339),
	}
	hikarinagiSvc := service.NewHikarinagiService()
	hikarinagiSvc.SetHTTPClient(newBangumiHTTPClient(t, testServer.URL))
	hikarinagiSvc.Init(context.Background(), db, config)

	reviewSvc := service.NewGameReviewService()
	reviewSvc.Init(context.Background(), db, config)
	reviewSvc.SetHikarinagiService(hikarinagiSvc)

	rating := 8
	if _, err := reviewSvc.SaveGameReview(models.GameReview{
		GameID:  gameID,
		Rating:  &rating,
		Content: "   ",
	}); err != nil {
		t.Fatalf("save game review: %v", err)
	}
	result, err := reviewSvc.SyncGameReview(gameID, []enums.SourceType{enums.Hikarinagi})
	if err != nil || result.Succeeded != 1 || result.Failed != 0 {
		t.Fatalf("sync game review failed: result=%+v err=%v", result, err)
	}

	var payload map[string]any
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	if payload["score"] != float64(8) {
		t.Fatalf("unexpected score: %+v", payload)
	}
	if reviewVal, exists := payload["review"]; !exists || reviewVal != nil {
		t.Fatalf("expected explicit review=null to clear empty review, got %+v", payload)
	}
	if _, exists := payload["time_to_finish_minutes"]; exists {
		t.Fatalf("expected zero playtime to omit time_to_finish_minutes, got %+v", payload)
	}
}
