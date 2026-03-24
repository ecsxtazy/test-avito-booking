package handler

import (
	appErrors "booking/internal/errorsMsg"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func handleError(c *gin.Context, err error) {
	var apiErr *appErrors.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.Code {
		case "INVALID_REQUEST":
			c.JSON(http.StatusBadRequest, gin.H{"error": gin.H{"code": apiErr.Code, "message": apiErr.Message}})
		case "UNAUTHORIZED":
			c.JSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": apiErr.Code, "message": apiErr.Message}})
		case "FORBIDDEN":
			c.JSON(http.StatusForbidden, gin.H{"error": gin.H{"code": apiErr.Code, "message": apiErr.Message}})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "INTERNAL_ERROR", "message": "internal server error"}})
		}
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{
		"error": gin.H{
			"code":    "INTERNAL_ERROR",
			"message": "internal server error",
		},
	})
}
