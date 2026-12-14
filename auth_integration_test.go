//go:build integration

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
	"voting-system/config"
	"voting-system/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func authTestConfig() *config.Config {
	return &config.Config{
		GinMode:            gin.TestMode,
		RateLimit:          1000,
		RateLimitWindow:    time.Minute,
		AuthEnabled:        true,
		JWTSecret:          "test-secret",
		AccessTokenExpiry:  15 * time.Minute,
		RefreshTokenExpiry: 24 * time.Hour,
		AdminEmail:         "admin@voting.local",
		AdminPassword:      "admin123",
		BootstrapAdmin:     true,
	}
}

func TestCreateCandidateRequiresAdminToken(t *testing.T) {
	_, router := setupTestRouter(t, authTestConfig())

	body, _ := json.Marshal(map[string]string{"name": "Alice", "country": "ID"})
	req := httptest.NewRequest(http.MethodPost, "/candidates", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d, body=%s", w.Code, w.Body.String())
	}
	var errBody struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &errBody); err != nil {
		t.Fatalf("parse unauthorized body: %v", err)
	}
	if errBody.Code != "UNAUTHORIZED" {
		t.Fatalf("expected code UNAUTHORIZED, got %q, body=%s", errBody.Code, w.Body.String())
	}
}

func TestAdminCanCreateCandidate(t *testing.T) {
	_, router := setupTestRouter(t, authTestConfig())
	token := adminToken(t, router)

	candidateBody, _ := json.Marshal(map[string]string{"name": "Alice", "country": "ID"})
	req := httptest.NewRequest(http.MethodPost, "/candidates", bytes.NewReader(candidateBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestAdminCanDeleteCandidate(t *testing.T) {
	db, router := setupTestRouter(t, authTestConfig())

	token := adminToken(t, router)

	body, _ := json.Marshal(map[string]string{"name": "ToDelete", "country": "ID"})
	createReq := httptest.NewRequest(http.MethodPost, "/candidates", bytes.NewReader(body))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.Header.Set("Authorization", "Bearer "+token)
	createW := httptest.NewRecorder()
	router.ServeHTTP(createW, createReq)
	if createW.Code != http.StatusCreated {
		t.Fatalf("create expected 201, got %d, body=%s", createW.Code, createW.Body.String())
	}

	var created struct {
		Data models.Candidate `json:"data"`
	}
	if err := json.Unmarshal(createW.Body.Bytes(), &created); err != nil {
		t.Fatalf("parse create response: %v", err)
	}
	if created.Data.ID == 0 {
		t.Fatal("expected candidate id in create response")
	}

	delReq := httptest.NewRequest(http.MethodDelete, "/candidates/"+strconv.FormatUint(uint64(created.Data.ID), 10), nil)
	delReq.Header.Set("Authorization", "Bearer "+token)
	delW := httptest.NewRecorder()
	router.ServeHTTP(delW, delReq)
	if delW.Code != http.StatusOK {
		t.Fatalf("delete expected 200, got %d, body=%s", delW.Code, delW.Body.String())
	}

	var found models.Candidate
	if err := db.First(&found, created.Data.ID).Error; err != gorm.ErrRecordNotFound {
		t.Fatalf("expected candidate to be deleted, got err=%v", err)
	}
}

func adminToken(t *testing.T, router *gin.Engine) string {
	t.Helper()
	loginBody, _ := json.Marshal(map[string]string{
		"email":    "admin@voting.local",
		"password": "admin123",
	})
	loginReq := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginW := httptest.NewRecorder()
	router.ServeHTTP(loginW, loginReq)
	if loginW.Code != http.StatusOK {
		t.Fatalf("login failed: %d %s", loginW.Code, loginW.Body.String())
	}
	var loginResp struct {
		Data struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(loginW.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("parse login: %v", err)
	}
	return loginResp.Data.AccessToken
}

func TestAdminCanRegisterAnotherAdmin(t *testing.T) {
	_, router := setupTestRouter(t, authTestConfig())
	token := adminToken(t, router)

	body, _ := json.Marshal(map[string]string{
		"name":     "Second Admin",
		"email":    "admin2@voting.local",
		"password": "admin12345",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/admins", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestAdminCanChangePassword(t *testing.T) {
	_, router := setupTestRouter(t, authTestConfig())
	token := adminToken(t, router)

	body, _ := json.Marshal(map[string]string{
		"current_password": "admin123",
		"new_password":     "newadmin123",
	})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/password", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestPublicRoutesAccessibleWithoutToken(t *testing.T) {
	_, router := setupTestRouter(t, authTestConfig())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/public/candidates", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
}
