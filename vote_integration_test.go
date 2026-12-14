//go:build integration

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"
	"voting-system/config"
	"voting-system/models"
	"voting-system/routes"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("TEST_DB_DSN is not set, skipping MySQL integration tests")
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect test database: %v", err)
	}

	if err := db.AutoMigrate(&models.Candidate{}, &models.Voter{}, &models.Admin{}, &models.RefreshToken{}); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	db.Exec("DELETE FROM voters")
	db.Exec("DELETE FROM candidates")
	return db
}

func setupTestRouter(t *testing.T, cfg *config.Config) (*gorm.DB, *gin.Engine) {
	t.Helper()

	db := setupTestDB(t)
	gin.SetMode(gin.TestMode)
	if cfg == nil {
		cfg = &config.Config{
			GinMode:            gin.TestMode,
			RateLimit:          1000,
			RateLimitWindow:    time.Minute,
			AuthEnabled:        false,
			JWTSecret:          "test-secret",
			AccessTokenExpiry:  15 * time.Minute,
			RefreshTokenExpiry: 24 * time.Hour,
		}
	}
	return db, routes.SetupRouter(db, cfg)
}

func TestVoteSuccess(t *testing.T) {
	db, router := setupTestRouter(t, nil)

	candidate := models.Candidate{Name: "Alice", Country: "ID"}
	voter := models.Voter{Name: "Budi", Email: "budi.vote@test.local"}

	if err := db.Create(&candidate).Error; err != nil {
		t.Fatalf("failed to create candidate: %v", err)
	}
	if err := db.Create(&voter).Error; err != nil {
		t.Fatalf("failed to create voter: %v", err)
	}

	payload := map[string]uint{
		"voter_id":     voter.ID,
		"candidate_id": candidate.ID,
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/vote", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var success map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &success); err != nil {
		t.Fatalf("parse vote success body: %v", err)
	}
	if _, ok := success["data"]; !ok {
		t.Fatalf("expected envelope data field, body=%s", w.Body.String())
	}
}

func TestVoteTwiceReturnsConflict(t *testing.T) {
	db, router := setupTestRouter(t, nil)

	candidate := models.Candidate{Name: "Bob", Country: "ID"}
	voter := models.Voter{Name: "Cici", Email: "cici.vote@test.local", Voted: true}

	if err := db.Create(&candidate).Error; err != nil {
		t.Fatalf("failed to create candidate: %v", err)
	}
	if err := db.Create(&voter).Error; err != nil {
		t.Fatalf("failed to create voter: %v", err)
	}

	payload := map[string]uint{
		"voter_id":     voter.ID,
		"candidate_id": candidate.ID,
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/vote", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d, body=%s", w.Code, w.Body.String())
	}
	var errBody struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &errBody); err != nil {
		t.Fatalf("parse vote conflict body: %v", err)
	}
	if errBody.Code != "ALREADY_VOTED" {
		t.Fatalf("expected code ALREADY_VOTED, got %q, body=%s", errBody.Code, w.Body.String())
	}
}

// TestConcurrentVotesOnlyOneWins fires the same vote from many goroutines. The
// FOR UPDATE lock in the repository must serialise them so exactly one request
// succeeds and the candidate counter advances once.
func TestConcurrentVotesOnlyOneWins(t *testing.T) {
	db, router := setupTestRouter(t, nil)

	candidate := models.Candidate{Name: "Dedi", Country: "ID"}
	voter := models.Voter{Name: "Eka", Email: "eka.vote@test.local"}

	if err := db.Create(&candidate).Error; err != nil {
		t.Fatalf("failed to create candidate: %v", err)
	}
	if err := db.Create(&voter).Error; err != nil {
		t.Fatalf("failed to create voter: %v", err)
	}

	const attempts = 8

	payload, err := json.Marshal(map[string]uint{
		"voter_id":     voter.ID,
		"candidate_id": candidate.ID,
	})
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}

	statuses := make([]int, attempts)
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/vote", bytes.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			statuses[i] = w.Code
		}(i)
	}
	wg.Wait()

	created, conflicted := 0, 0
	for _, status := range statuses {
		switch status {
		case http.StatusOK:
			created++
		case http.StatusConflict:
			conflicted++
		default:
			t.Fatalf("unexpected status %d (all: %v)", status, statuses)
		}
	}
	if created != 1 || conflicted != attempts-1 {
		t.Fatalf("expected 1 success and %d conflicts, got %d/%d", attempts-1, created, conflicted)
	}

	var stored models.Candidate
	if err := db.First(&stored, candidate.ID).Error; err != nil {
		t.Fatalf("reload candidate: %v", err)
	}
	if stored.Votes != 1 {
		t.Fatalf("expected candidate votes 1, got %d", stored.Votes)
	}
	if err := db.First(&voter, voter.ID).Error; err != nil {
		t.Fatalf("reload voter: %v", err)
	}
	if !voter.Voted {
		t.Fatal("expected voter to be marked as voted")
	}
}
