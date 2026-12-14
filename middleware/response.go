package middleware

import (
	"errors"
	"net/http"

	errpkg "voting-system/errorspkg"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Meta struct {
	Message   string `json:"message,omitempty"`
	Count     *int   `json:"count,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

type SuccessResponse struct {
	Data any  `json:"data"`
	Meta Meta `json:"meta"`
}

type ErrorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func requestID(c *gin.Context) string {
	if v, ok := c.Get("request_id"); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func newMeta(c *gin.Context, message string, count *int) Meta {
	return Meta{
		Message:   message,
		Count:     count,
		RequestID: requestID(c),
	}
}

func RespondOK(c *gin.Context, data any, message string) {
	c.JSON(http.StatusOK, SuccessResponse{
		Data: data,
		Meta: newMeta(c, message, nil),
	})
}

func RespondCreated(c *gin.Context, data any, message string) {
	c.JSON(http.StatusCreated, SuccessResponse{
		Data: data,
		Meta: newMeta(c, message, nil),
	})
}

func RespondList(c *gin.Context, items any, count int, message string) {
	c.JSON(http.StatusOK, SuccessResponse{
		Data: items,
		Meta: newMeta(c, message, &count),
	})
}

func RespondErrorCode(c *gin.Context, status int, code, message string) {
	c.JSON(status, ErrorResponse{
		Code:    code,
		Message: message,
	})
}

// RespondError maps domain errors to the unified error envelope.
func RespondError(c *gin.Context, err error) {
	var appErr *errpkg.AppError
	if errors.As(err, &appErr) {
		switch {
		case errpkg.Is(err, errpkg.ErrNotFound):
			RespondErrorCode(c, http.StatusNotFound, appErr.Code, appErr.Message)
		case errpkg.Is(err, errpkg.ErrAlreadyVoted), errpkg.Is(err, errpkg.ErrAlreadyExists):
			RespondErrorCode(c, http.StatusConflict, appErr.Code, appErr.Message)
		case errpkg.Is(err, errpkg.ErrInvalidInput):
			RespondErrorCode(c, http.StatusBadRequest, appErr.Code, appErr.Message)
		case errpkg.Is(err, errpkg.ErrUnauthorized):
			RespondErrorCode(c, http.StatusUnauthorized, appErr.Code, appErr.Message)
		case errpkg.Is(err, errpkg.ErrForbidden):
			RespondErrorCode(c, http.StatusForbidden, appErr.Code, appErr.Message)
		default:
			RespondErrorCode(c, http.StatusInternalServerError, appErr.Code, appErr.Message)
		}
		return
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		RespondErrorCode(c, http.StatusNotFound, "NOT_FOUND", "resource not found")
		return
	}

	RespondErrorCode(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
}
