package session

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/pkg/cache"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	redis "github.com/redis/go-redis/v9"
)

const (
	KEY_USER_ID = "user_id"
	KEY_JTI     = "jti"
)

// SessionData represents session-specific metadata (per JTI)
type SessionData struct {
	JTI       string    `json:"jti"`
	UserID    uuid.UUID `json:"user_id"`
	IP        string    `json:"ip"`
	UserAgent string    `json:"user_agent"`
	IssuedAt  time.Time `json:"issued_at"`
	ExpiresAt time.Time `json:"expires_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserData represents pure user information (consistent across sessions)
type UserData struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	Role   string    `json:"role"`
	Name   string    `json:"name"`
}

// SaveSession stores user session data in 2-layer Redis architecture
// Layer 1: session_active_{jti} for JTI-based revocation
// Layer 2: session_user_{userID} for user data sync across tokens
// SessionData is auto-generated from JTI and config
func SaveSession(c *gin.Context, jti string, userData UserData) error {
	redisClient := cache.GetRedis()
	if redisClient == nil {
		return fmt.Errorf("redis not initialized")
	}

	cfg := config.GetConfig()
	if cfg == nil {
		return fmt.Errorf("config not initialized")
	}

	if !cfg.Session.Enabled {
		return nil
	}

	ctx := context.Background()
	now := time.Now()

	// Auto-generate SessionData from JTI and config
	expiresAt := now.Add(time.Duration(cfg.JWT.ExpireHours) * time.Hour)
	sessionData := SessionData{
		JTI:       jti,
		UserID:    userData.UserID,
		IP:        c.ClientIP(),
		UserAgent: c.GetHeader("User-Agent"),
		IssuedAt:  now,
		ExpiresAt: expiresAt,
		UpdatedAt: now,
	}

	// Marshal session metadata for active session storage
	sessionJSON, err := json.Marshal(sessionData)
	if err != nil {
		return fmt.Errorf("failed to marshal session data: %w", err)
	}

	// Marshal user data for user session storage
	userJSON, err := json.Marshal(userData)
	if err != nil {
		return fmt.Errorf("failed to marshal user data: %w", err)
	}

	expiry := time.Until(sessionData.ExpiresAt)

	// Layer 1: Store with JTI for revocation (session_active_{userID}:{jti})
	activeKey := fmt.Sprintf("session_active_%s:%s", userData.UserID, sessionData.JTI)
	if err := redisClient.Set(ctx, activeKey, sessionJSON, expiry).Err(); err != nil {
		return fmt.Errorf("failed to store active session: %w", err)
	}

	// Layer 2: Store with UserID for data sync (session_user_{userID})
	userKey := fmt.Sprintf("session_user_%s", userData.UserID)
	userExpiry := time.Duration(cfg.JWT.ExpireHours) * time.Hour
	if err := redisClient.Set(ctx, userKey, userJSON, userExpiry).Err(); err != nil {
		return fmt.Errorf("failed to store user session: %w", err)
	}

	// Track active JTI for user (user_active_sessions_{userID})
	userActiveKey := fmt.Sprintf("user_active_sessions_%s", userData.UserID)
	if err := redisClient.SAdd(ctx, userActiveKey, sessionData.JTI).Err(); err != nil {
		return fmt.Errorf("failed to track active session: %w", err)
	}
	redisClient.Expire(ctx, userActiveKey, userExpiry)

	return nil
}

// GetSession retrieves user session data from gin.Context
func GetSession(c *gin.Context) (UserData, error) {
	redisClient := cache.GetRedis()
	if redisClient == nil {
		return UserData{}, fmt.Errorf("redis not initialized")
	}

	cfg := config.GetConfig()
	if cfg == nil {
		return UserData{}, fmt.Errorf("config not initialized")
	}

	if !cfg.Session.Enabled {
		return UserData{}, nil
	}

	// Extract UserID from context (set by JWT middleware)
	userIDInterface, exists := c.Get(KEY_USER_ID)
	if !exists {
		return UserData{}, fmt.Errorf("user_id not found in context")
	}

	userID := userIDInterface.(uuid.UUID).String()
	userKey := fmt.Sprintf("session_user_%s", userID)
	data, err := redisClient.Get(context.Background(), userKey).Result()
	if err != nil {
		if err == redis.Nil {
			return UserData{}, fmt.Errorf("session not found")
		}
		return UserData{}, fmt.Errorf("failed to get session: %w", err)
	}

	var userData UserData
	if err := json.Unmarshal([]byte(data), &userData); err != nil {
		return UserData{}, fmt.Errorf("failed to unmarshal session: %w", err)
	}

	return userData, nil
}

// RevokeJTI revokes current user's session by JTI from JWT claims
func RevokeJTI(c *gin.Context, jti string) error {
	redisClient := cache.GetRedis()
	if redisClient == nil {
		return fmt.Errorf("redis not initialized")
	}

	cfg := config.GetConfig()
	if cfg == nil {
		return fmt.Errorf("config not initialized")
	}

	if !cfg.Session.Enabled {
		return nil
	}

	// Extract UserID from context for tracking
	userIDInterface, exists := c.Get(KEY_USER_ID)
	if !exists {
		return fmt.Errorf("user_id not found in context")
	}

	userID := userIDInterface.(uuid.UUID).String()
	ctx := context.Background()

	// Remove active session
	activeKey := fmt.Sprintf("session_active_%s:%s", userID, jti)
	if err := redisClient.Del(ctx, activeKey).Err(); err != nil {
		return fmt.Errorf("failed to delete active session: %w", err)
	}

	// Remove from user's active sessions list
	userActiveKey := fmt.Sprintf("user_active_sessions_%s", userID)
	if err := redisClient.SRem(ctx, userActiveKey, jti).Err(); err != nil {
		return fmt.Errorf("failed to remove from user active sessions: %w", err)
	}

	return nil
}

// RevokeSession revokes all sessions for current user from gin.Context
func RevokeSession(c *gin.Context) error {
	redisClient := cache.GetRedis()
	if redisClient == nil {
		return fmt.Errorf("redis not initialized")
	}

	cfg := config.GetConfig()
	if cfg == nil {
		return fmt.Errorf("config not initialized")
	}

	if !cfg.Session.Enabled {
		return nil
	}

	// Extract UserID from context
	userIDInterface, exists := c.Get(KEY_USER_ID)
	if !exists {
		return fmt.Errorf("user_id not found in context")
	}

	userID := userIDInterface.(uuid.UUID).String()
	ctx := context.Background()

	// Get all active JTIs for this user
	userActiveKey := fmt.Sprintf("user_active_sessions_%s", userID)
	jtis, err := redisClient.SMembers(ctx, userActiveKey).Result()
	if err != nil {
		return fmt.Errorf("failed to get user active sessions: %w", err)
	}

	// Use Redis Pipeline for atomic operations to prevent race conditions
	pipe := redisClient.Pipeline()

	// Revoke each active session atomically
	for _, jti := range jtis {
		activeKey := fmt.Sprintf("session_active_%s:%s", userID, jti)
		pipe.Del(ctx, activeKey)
	}

	// Clear user's active sessions list
	pipe.Del(ctx, userActiveKey)

	// Clear user session data
	userKey := fmt.Sprintf("session_user_%s", userID)
	pipe.Del(ctx, userKey)

	// Execute all operations atomically
	_, err = pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to revoke sessions atomically: %w", err)
	}

	return nil
}

// IsSessionActive checks if a JTI session is still active (not revoked)
func IsSessionActive(userID string, jti string) bool {
	redisClient := cache.GetRedis()
	if redisClient == nil {
		return false // Fail safe if Redis not available
	}

	cfg := config.GetConfig()
	if cfg == nil {
		return false // Fail safe - assume revoked if config not available
	}

	if !cfg.Session.Enabled {
		return true // Assume active if sessions disabled
	}

	activeKey := fmt.Sprintf("session_active_%s:%s", userID, jti)
	exists, err := redisClient.Exists(context.Background(), activeKey).Result()
	return err == nil && exists == 1
}
