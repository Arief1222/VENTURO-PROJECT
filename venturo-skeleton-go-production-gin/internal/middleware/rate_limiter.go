package middleware

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"venturo-go-skeleton/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/ulule/limiter/v3"
	redisstore "github.com/ulule/limiter/v3/drivers/store/redis"
)

// getClientIP extracts the real client IP with fallbacks
func getClientIP(c *gin.Context) string {
	// Try to get IP from standard Gin method first
	clientIP := c.ClientIP()

	// If ClientIP returns empty or is invalid, try fallbacks
	if clientIP == "" || clientIP == "::1" || clientIP == "127.0.0.1" {
		// Try X-Forwarded-For header
		if forwarded := c.GetHeader("X-Forwarded-For"); forwarded != "" {
			// X-Forwarded-For can contain multiple IPs, take the first one
			ips := strings.Split(forwarded, ",")
			if len(ips) > 0 {
				clientIP = strings.TrimSpace(ips[0])
			}
		}

		// Try X-Real-IP header as second fallback
		if clientIP == "" || clientIP == "::1" || clientIP == "127.0.0.1" {
			if realIP := c.GetHeader("X-Real-IP"); realIP != "" {
				clientIP = realIP
			}
		}

		// If still localhost/empty, use RemoteAddr as last resort
		if clientIP == "" || clientIP == "::1" || clientIP == "127.0.0.1" {
			clientIP = c.Request.RemoteAddr
		}
	}

	return clientIP
}

func RateLimiter(cfg *config.Config, redisClient *redis.Client, maxRequests int, windowMinutes int) gin.HandlerFunc {
	rate := limiter.Rate{
		Period: time.Duration(windowMinutes) * time.Minute,
		Limit:  int64(maxRequests),
	}

	store, err := redisstore.NewStore(redisClient)
	if err != nil {
		panic(fmt.Sprintf("Failed to create rate limiter store: %v", err))
	}

	instance := limiter.New(store, rate)

	return gin.HandlerFunc(func(c *gin.Context) {
		// Get client IP with fallbacks
		key := getClientIP(c)

		// Debug logging for development
		if cfg.Server.AppEnv == "development" {
			log.Printf("[RateLimit] Request to %s from IP: %s (Max: %d requests / %d min)",
				c.FullPath(), key, maxRequests, windowMinutes)
		}

		context, err := instance.Get(c, key)
		if err != nil {
			log.Printf("[RateLimit] ERROR getting rate limit context for IP %s: %v", key, err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Rate limiter error",
			})
			c.Abort()
			return
		}

		// Debug logging for rate limit status
		if cfg.Server.AppEnv == "development" {
			log.Printf("[RateLimit] IP: %s - Limit: %d, Remaining: %d, Reached: %v",
				key, context.Limit, context.Remaining, context.Reached)
		}

		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", context.Limit))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", context.Remaining))
		c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", context.Reset))

		if context.Reached {
			log.Printf("[RateLimit] BLOCKED - IP: %s exceeded rate limit (%d requests / %d min)",
				key, maxRequests, windowMinutes)
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":       "Rate limit exceeded",
				"retry_after": fmt.Sprintf("%d minutes", windowMinutes),
			})
			c.Abort()
			return
		}

		c.Next()
	})
}

func LoginRateLimit(cfg *config.Config, redisClient *redis.Client) gin.HandlerFunc {
	return RateLimiter(cfg, redisClient, cfg.RateLimit.LoginMax, cfg.RateLimit.LoginWindow)
}

func RegisterRateLimit(cfg *config.Config, redisClient *redis.Client) gin.HandlerFunc {
	return RateLimiter(cfg, redisClient, cfg.RateLimit.RegisterMax, cfg.RateLimit.RegisterWindow)
}

func EmailRateLimit(cfg *config.Config, redisClient *redis.Client) gin.HandlerFunc {
	return RateLimiter(cfg, redisClient, cfg.RateLimit.EmailMax, cfg.RateLimit.EmailWindow)
}
