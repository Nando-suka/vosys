package middleware

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	errpkg "voting-system/errorspkg"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func TestRespondErrorStatusMapping(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{name: "not found", err: errpkg.ErrCandidateNotFound(1), status: http.StatusNotFound, code: "CANDIDATE_NOT_FOUND"},
		{name: "already voted", err: errpkg.ErrAlreadyVotedError(), status: http.StatusConflict, code: "ALREADY_VOTED"},
		{name: "invalid input", err: errpkg.ErrInvalidInputError("bad"), status: http.StatusBadRequest, code: "INVALID_INPUT"},
		{name: "unauthorized", err: errpkg.ErrUnauthorizedError(), status: http.StatusUnauthorized, code: "UNAUTHORIZED"},
		{name: "forbidden", err: errpkg.ErrForbiddenError("nope"), status: http.StatusForbidden, code: "FORBIDDEN"},
		{name: "gorm not found", err: gorm.ErrRecordNotFound, status: http.StatusNotFound, code: "NOT_FOUND"},
		{name: "unknown", err: errors.New("boom"), status: http.StatusInternalServerError, code: "INTERNAL_SERVER_ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			RespondError(c, tt.err)
			if w.Code != tt.status {
				t.Fatalf("status: got %d want %d body=%s", w.Code, tt.status, w.Body.String())
			}
			var body ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("parse: %v", err)
			}
			if body.Code != tt.code {
				t.Fatalf("code: got %q want %q", body.Code, tt.code)
			}
		})
	}
}
