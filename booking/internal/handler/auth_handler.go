package handler

import (
	"errors"
	"log"
	"net/http"

	appErrors "booking/internal/errorsMsg"
	"booking/internal/models"
	"booking/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": err.Error(),
			},
		})
		return
	}

	token, err := h.authService.Login(c.Request.Context(), req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

func (h *AuthHandler) DummyLogin(c *gin.Context) {
	var req models.DummyLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": err.Error(),
			},
		})
		return
	}

	token, err := h.authService.DummyLogin(req.Role)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": gin.H{
				"code":    "INVALID_REQUEST",
				"message": "invalid request",
			},
		})
		return
	}

	user, err := h.authService.Register(c.Request.Context(), req)
	log.Printf("Register error: %v", err)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"user": user})
}

func (h *AuthHandler) handleError(c *gin.Context, err error) {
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
