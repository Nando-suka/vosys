package middleware

import (
	"errors"
	"net/http"

	errpkg "voting-system/errorspkg"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RespondError maps domain errors to consistent JSON HTTP responses.
func RespondError(c *gin.Context, err error) {
	var appErr *errpkg.AppError
	if errors.As(err, &appErr) {
		switch {
		case errpkg.Is(err, errpkg.ErrNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": appErr.Message, "code": appErr.Code})
		case errpkg.Is(err, errpkg.ErrAlreadyVoted):
			c.JSON(http.StatusConflict, gin.H{"error": appErr.Message, "code": appErr.Code})
		case errpkg.Is(err, errpkg.ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{"error": appErr.Message, "code": appErr.Code})
		case errpkg.Is(err, errpkg.ErrAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{"error": appErr.Message, "code": appErr.Code})
		case errpkg.Is(err, errpkg.ErrUnauthorized):
			c.JSON(http.StatusUnauthorized, gin.H{"error": appErr.Message, "code": appErr.Code})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": appErr.Message, "code": appErr.Code})
		}
		return
	}

	if err == gorm.ErrRecordNotFound {
		c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}
