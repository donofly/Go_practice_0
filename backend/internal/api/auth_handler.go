package api

import (
	"net/http"
	"strategy-backend/internal/pkg/response"
	"strategy-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type authRequest struct {
	Email    string `json:"email" binding:"required,email"`   
	Password string `json:"password" binding:"required,min=6,max=30"`  
}

// RegisterHandler POST /api/v1/auth/register
func (h *AuthHandler) RegisterHandler(c *gin.Context) {
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Email or password format is invalid")
		return
	}

	user, err := h.authService.Register(req.Email, req.Password)
	if err != nil {
		if err.Error() == "EMAIL_CONFLICT" {
			response.Error(c, http.StatusConflict, "CONFLICT", "This email has already been registered")
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Server internal error")
		return
	}

	response.Success(c, http.StatusCreated, user)
}

// LoginHandler POST /api/v1/auth/login
func (h *AuthHandler) LoginHandler(c *gin.Context) {
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "Email and password are required")
		return
	}

	token, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		if err.Error() == "INVALID_CREDENTIALS" {
			response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid email or password")
			return
		}
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Server internal error")
		return
	}

	response.Success(c, http.StatusOK, gin.H{"token": token})
}

// MeHandler GET /api/v1/auth/me 
func (h *AuthHandler) MeHandler(c *gin.Context) {
	userIDVal, exists := c.Get("current_user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "User context not found")
		return
	}

	userID := userIDVal.(uint64) // 型別斷言

	user, err := h.authService.GetProfile(userID)
	if err != nil {
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "User profile not found")
		return
	}

	response.Success(c, http.StatusOK, user)
}