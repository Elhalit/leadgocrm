package handlers

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"
    "leadgo/backend/internal/services"
)

// UserHandler provides admin-level user management endpoints.
type UserHandler struct {
    svc    *services.UserService
    authSv *services.AuthService
}

func NewUserHandler(svc *services.UserService, authSv *services.AuthService) *UserHandler {
    return &UserHandler{svc: svc, authSv: authSv}
}

// GetUsers returns all users.
func (h *UserHandler) GetUsers(c *gin.Context) {
    users, err := h.svc.GetUsers()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, users)
}

// GetUserByID returns a single user by ID.
func (h *UserHandler) GetUserByID(c *gin.Context) {
    idParam := c.Param("id")
    id, err := strconv.ParseUint(idParam, 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
        return
    }
    u, err := h.svc.GetUserByID(uint(id))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, u)
}

// CreateUser creates a new user (admin-only endpoint). Password is provided in plaintext and will be hashed.
func (h *UserHandler) CreateUser(c *gin.Context) {
    var in struct {
        Username string `json:"username" binding:"required"`
        Password string `json:"password" binding:"required"`
        Role     string `json:"role" binding:"required"`
    }
    if err := c.ShouldBindJSON(&in); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    if h.authSv == nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "auth service not available"})
        return
    }
    created, err := h.authSv.RegisterUser(in.Username, in.Password, in.Role)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, gin.H{"id": created.ID, "username": created.Username, "role": created.Role})
}

// UpdateUser updates a user's role or other details (admin-only).
func (h *UserHandler) UpdateUser(c *gin.Context) {
    idParam := c.Param("id")
    id, err := strconv.ParseUint(idParam, 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
        return
    }
    var in struct {
        Role     string `json:"role"`
        Password string `json:"password"`
    }
    if err := c.ShouldBindJSON(&in); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    // Fetch existing
    u, err := h.svc.GetUserByID(uint(id))
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    if in.Role != "" {
        u.Role = in.Role
    }
    if in.Password != "" {
        // Hash password and update
        hashed, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
            return
        }
        u.PasswordHash = string(hashed)
    }
    updated, err := h.svc.UpdateUser(u)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, updated)
}

// DeleteUser deletes a user (admin-only).
func (h *UserHandler) DeleteUser(c *gin.Context) {
    idParam := c.Param("id")
    id, err := strconv.ParseUint(idParam, 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
        return
    }
    if err := h.svc.DeleteUser(uint(id)); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.Status(http.StatusNoContent)
}
