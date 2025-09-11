package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/libkush/gla-qrify-api/utils"
	"go.uber.org/zap"
)

// JWTAuthMiddleware validates JWT tokens and sets attendee claims in context
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		logger := utils.GetLogger()

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			logger.Warn("JWT authentication failed: missing authorization header", zap.String("client_ip", c.ClientIP()))
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>" format
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			logger.Warn("JWT authentication failed: invalid header format", zap.String("client_ip", c.ClientIP()))
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		token := tokenParts[1]
		claims, err := utils.ValidateJWT(token)
		if err != nil {
			logger.Warn("JWT authentication failed: invalid token", zap.String("client_ip", c.ClientIP()), zap.Error(err))
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		logger.Debug("JWT authentication successful", zap.String("attendee_id", claims.Subject), zap.String("client_ip", c.ClientIP()))

		// Set attendee ID and claims in context
		c.Set("attendee_id", claims.Subject)
		c.Set("has_dance_access", claims.HasDanceAccess)
		c.Set("has_dinner_access", claims.HasDinnerAccess)
		c.Set("claims", claims)

		c.Next()
	}
}

// AdminSecretMiddleware validates admin secret from request header
// Usage: Add X-Admin-Secret header with the value matching ADMIN_SECRET environment variable
func AdminSecretMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		adminSecret := os.Getenv("ADMIN_SECRET")
		if adminSecret == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Admin secret not configured"})
			c.Abort()
			return
		}

		// Check for admin secret in X-Admin-Secret header
		providedSecret := c.GetHeader("X-Admin-Secret")
		if providedSecret == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Admin secret header is required"})
			c.Abort()
			return
		}

		if providedSecret != adminSecret {
			c.JSON(http.StatusForbidden, gin.H{"error": "Invalid admin secret"})
			c.Abort()
			return
		}

		// Set admin flag in context
		c.Set("is_admin", true)

		c.Next()
	}
}
