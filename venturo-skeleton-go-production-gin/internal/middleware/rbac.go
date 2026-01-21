package middleware

import (
	"net/http"

	"venturo-go-skeleton/internal/db/models"
	"venturo-go-skeleton/pkg/database"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User ID not found in context",
			})
			c.Abort()
			return
		}

		var user models.User
		if err := database.DB.Preload("Role.Permissions").First(&user, userID.(uuid.UUID)).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{
					"error": "User not found",
				})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Database error",
				})
			}
			c.Abort()
			return
		}

		if !user.HasPermission(permission) {
			c.JSON(http.StatusForbidden, gin.H{
				"error":     "Insufficient permissions",
				"message":   "You don't have permission to access this resource",
				"required":  permission,
				"user_role": getUserRoleName(user.Role),
			})
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

func RequireAnyPermission(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User ID not found in context",
			})
			c.Abort()
			return
		}

		var user models.User
		if err := database.DB.Preload("Role.Permissions").First(&user, userID.(uuid.UUID)).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{
					"error": "User not found",
				})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Database error",
				})
			}
			c.Abort()
			return
		}

		hasPermission := false
		for _, permission := range permissions {
			if user.HasPermission(permission) {
				hasPermission = true
				break
			}
		}

		if !hasPermission {
			c.JSON(http.StatusForbidden, gin.H{
				"error":     "Insufficient permissions",
				"message":   "You don't have any of the required permissions to access this resource",
				"required":  permissions,
				"user_role": getUserRoleName(user.Role),
			})
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

func RequireAllPermissions(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User ID not found in context",
			})
			c.Abort()
			return
		}

		var user models.User
		if err := database.DB.Preload("Role.Permissions").First(&user, userID.(uuid.UUID)).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{
					"error": "User not found",
				})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Database error",
				})
			}
			c.Abort()
			return
		}

		missingPermissions := []string{}
		for _, permission := range permissions {
			if !user.HasPermission(permission) {
				missingPermissions = append(missingPermissions, permission)
			}
		}

		if len(missingPermissions) > 0 {
			c.JSON(http.StatusForbidden, gin.H{
				"error":     "Insufficient permissions",
				"message":   "You don't have all the required permissions to access this resource",
				"missing":   missingPermissions,
				"user_role": getUserRoleName(user.Role),
			})
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

func RequireRole(roleName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User ID not found in context",
			})
			c.Abort()
			return
		}

		var user models.User
		if err := database.DB.Preload("Role").First(&user, userID.(uuid.UUID)).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{
					"error": "User not found",
				})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Database error",
				})
			}
			c.Abort()
			return
		}

		if user.Role == nil || user.Role.Name != roleName {
			c.JSON(http.StatusForbidden, gin.H{
				"error":     "Insufficient role",
				"message":   "You don't have the required role to access this resource",
				"required":  roleName,
				"user_role": getUserRoleName(user.Role),
			})
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

func getUserRoleName(role *models.Role) string {
	if role == nil {
		return "no_role"
	}
	return role.Name
}
