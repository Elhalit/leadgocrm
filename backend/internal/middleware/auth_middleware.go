package middleware

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"
    "leadgo/backend/internal/services"
)

// AuthMiddleware returns a Gin middleware that validates JWT tokens and
// injects user information into the request context.
func AuthMiddleware(authSvc *services.AuthService) gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing Authorization header"})
            return
        }
        parts := strings.SplitN(authHeader, " ", 2)
        if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid Authorization header"})
            return
        }
        tokenStr := parts[1]
        claims, err := authSvc.ParseToken(tokenStr)
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
            return
        }
        // Inject claims into context
        c.Set("user_id", claims.UserID)
        c.Set("user_role", claims.Role)
        c.Set("username", claims.Username)
        c.Next()
    }
}
