package middleware

import (
	"errors"
	"net/http"
	"strings"

	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/internal/session"
	"venturo-go-skeleton/pkg/logger"
	"venturo-go-skeleton/pkg/utils"

	"github.com/gin-gonic/gin"
)

// unauthorizedAbort sends a generic unauthorized response and aborts the request
// to prevent information leakage
func unauthorizedAbort(c *gin.Context) {
	utils.ErrorResponse(c, http.StatusUnauthorized, "Authentication required")
	c.Abort()
}

// extractToken extracts and validates the Bearer token from Authorization header
func extractToken(c *gin.Context) (string, error) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return "", errors.New("authorization header missing")
	}

	tokenParts := strings.Split(authHeader, " ")
	if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
		return "", errors.New("invalid authorization header format")
	}

	return tokenParts[1], nil
}

// validateJWT validates the JWT token with rotation support
func validateJWT(token string, cfg *config.Config) (*utils.JWTClaims, error) {
	var claims *utils.JWTClaims
	var err error

	// Use secret rotation if enabled
	if cfg.JWT.RotationEnabled && cfg.JWT.RotationKey != "" {
		claims, err = utils.ValidateJWTWithRotation(token, cfg.JWT.Secret, cfg.JWT.RotationKey)
	} else {
		claims, err = utils.ValidateJWT(token, cfg.JWT.Secret)
	}

	if err != nil {
		return nil, errors.New("token validation failed")
	}

	return claims, nil
}

// checkTokenRevocation verifies the token hasn't been revoked in Redis
func checkTokenRevocation(claims *utils.JWTClaims) error {
	// Check if session is active using simplified API
	jti := claims.ID
	userIDStr := claims.UserID.String()
	if !session.IsSessionActive(userIDStr, jti) {
		return errors.New("session not active")
	}

	return nil
}

// validateSession checks if the session is active using global session functions
func validateSession(c *gin.Context) error {
	// Verify session data exists (validation only, data not used)
	_, err := session.GetSession(c)
	if err != nil {
		return errors.New("user session data missing")
	}

	return nil
}

func JWTMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract token from Authorization header
		token, err := extractToken(c)
		if err != nil {
			logger.LogError("Token extraction failed: " + err.Error())
			unauthorizedAbort(c)
			return
		}

		// Validate JWT token with rotation support
		claims, err := validateJWT(token, cfg)
		if err != nil {
			logger.LogError("Token validation failed: " + err.Error())
			unauthorizedAbort(c)
			return
		}

		// Check if token has been revoked
		if err := checkTokenRevocation(claims); err != nil {
			logger.LogError("Token revocation check failed: " + err.Error())
			unauthorizedAbort(c)
			return
		}

		// Set user ID in context
		c.Set(session.KEY_USER_ID, claims.UserID)

		// Validate session using global session functions
		if err := validateSession(c); err != nil {
			logger.LogError("Failed to validate session: " + err.Error())
			unauthorizedAbort(c)
			return
		}

		c.Next()
	}
}
