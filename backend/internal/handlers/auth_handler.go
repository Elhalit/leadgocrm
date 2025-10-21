package handlers

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "leadgo/backend/internal/services"
)

// AuthHandler handles registration and login endpoints.
type AuthHandler struct {
    authSvc *services.AuthService
    userSvc *services.UserService
}

// NewAuthHandler constructs AuthHandler.
func NewAuthHandler(authSvc *services.AuthService, userSvc *services.UserService) *AuthHandler {
    return &AuthHandler{authSvc: authSvc, userSvc: userSvc}
}

// Register handles POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
    var in struct {
        Username string `json:"username" binding:"required"`
        Password string `json:"password" binding:"required"`
        Role     string `json:"role" binding:"required"`
    }
    if err := c.ShouldBindJSON(&in); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // If users already exist, registration requires an admin token
    cnt, err := h.userSvc.CountUsers()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check user count"})
        return
    }
    if cnt > 0 {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusForbidden, gin.H{"error": "registration requires admin privileges"})
            return
        }
        parts := strings.SplitN(authHeader, " ", 2)
        if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid Authorization header"})
            return
        }
        token := parts[1]
        claims, err := h.authSvc.ParseToken(token)
        if err != nil || claims.Role != "admin" {
            c.JSON(http.StatusForbidden, gin.H{"error": "admin privileges required to register users"})
            return
        }
    }

    u, err := h.authSvc.RegisterUser(in.Username, in.Password, in.Role)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, gin.H{"id": u.ID, "username": u.Username, "role": u.Role})
}

// Login handles POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
    var in struct {
        Username string `json:"username" binding:"required"`
        Password string `json:"password" binding:"required"`
    }
    if err := c.ShouldBindJSON(&in); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    user, err := h.authSvc.Authenticate(in.Username, in.Password)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
        return
    }
    token, err := h.authSvc.GenerateToken(user)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
        return
    }
    c.JSON(http.StatusOK, gin.H{"token": token})
}
