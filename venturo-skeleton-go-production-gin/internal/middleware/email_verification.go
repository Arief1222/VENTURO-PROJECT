package middleware

import (
	"net/http"

	"venturo-go-skeleton/internal/db/models"
	"venturo-go-skeleton/internal/session"
	"venturo-go-skeleton/pkg/database"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func EmailVerificationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		loggedUser, _ := session.GetSession(c)
		if loggedUser.UserID == uuid.Nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "User ID not found in context",
			})
			c.Abort()
			return
		}

		var user models.User
		if err := database.DB.First(&user, loggedUser.UserID).Error; err != nil {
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

		if !user.EmailVerified {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "Email verification required",
				"message": "Please verify your email address to access this resource",
				"action":  "resend_verification_email",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
