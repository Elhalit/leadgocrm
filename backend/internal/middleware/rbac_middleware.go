package middleware

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

// RequireRole returns a middleware that ensures the current user has the required role.
func RequireRole(role string) gin.HandlerFunc {
    return func(c *gin.Context) {
        v, exists := c.Get("user_role")
        if !exists {
            c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "role not found in context"})
            return
        }
        if r, ok := v.(string); !ok || r != role {
            c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient role"})
            return
        }
        c.Next()
    }
}
