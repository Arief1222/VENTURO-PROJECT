package user_management

import (
	"venturo-go-skeleton/features/user_management/http"
	"venturo-go-skeleton/features/user_management/repository"
	"venturo-go-skeleton/features/user_management/service"
	"venturo-go-skeleton/internal/config"
	"venturo-go-skeleton/internal/middleware"
	"venturo-go-skeleton/pkg/email"
	"venturo-go-skeleton/pkg/validator"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type UserManagementFeature struct {
	AuthHandler *http.AuthHandler
	UserHandler *http.UserHandler
	RoleHandler *http.RoleHandler
}

func NewUserManagementFeature(db *gorm.DB, cfg *config.Config) *UserManagementFeature {
	// Initialize email service for API (publisher)
	emailService := email.InitPublisherEmailService(cfg)

	validator := validator.Get()

	// Initialize repositories
	authRepo := repository.NewAuthRepository(db)
	userRepo := repository.NewUserRepository(db)
	roleRepo := repository.NewRoleRepository(db)

	// Initialize services
	authSvc := service.NewAuthService(authRepo, cfg, emailService)
	userSvc := service.NewUserService(userRepo)
	roleSvc := service.NewRoleService(roleRepo)

	// Initialize HTTP handlers
	authHandler := http.NewAuthHttpHandler(authSvc, cfg, validator)
	userHandler := http.NewUserHandler(userSvc, validator)
	roleHandler := http.NewRoleHandler(roleSvc, validator)

	return &UserManagementFeature{
		AuthHandler: authHandler,
		UserHandler: userHandler,
		RoleHandler: roleHandler,
	}
}

// SetupRoutes registers all user management routes (auth, users, roles)
func (f *UserManagementFeature) SetupRoutes(apiv1 *gin.RouterGroup, cfg *config.Config, redisClient *redis.Client) {
	// Public auth routes with rate limiting
	apiv1.POST("/register", middleware.RegisterRateLimit(cfg, redisClient), f.AuthHandler.Register)
	apiv1.POST("/login", middleware.LoginRateLimit(cfg, redisClient), f.AuthHandler.Login)
	apiv1.GET("/verify-email", middleware.EmailRateLimit(cfg, redisClient), f.AuthHandler.VerifyEmail)
	apiv1.POST("/resend-verification", middleware.EmailRateLimit(cfg, redisClient), f.AuthHandler.ResendVerificationEmail)
	apiv1.POST("/forgot-password", middleware.EmailRateLimit(cfg, redisClient), f.AuthHandler.ForgotPassword)
	apiv1.POST("/reset-password", middleware.EmailRateLimit(cfg, redisClient), f.AuthHandler.ResetPassword)

	// Protected routes - require JWT
	protected := apiv1.Group("/")
	protected.Use(middleware.JWTMiddleware(cfg))

	// Profile routes - accessible by all authenticated users
	protected.GET("/profile", f.AuthHandler.Profile)
	protected.PUT("/account", f.AuthHandler.UpdateAccount)

	// User management routes - require specific permissions
	users := protected.Group("/users")
	users.POST("", middleware.RequirePermission("users.create"), f.UserHandler.CreateUser)
	users.GET("", middleware.RequirePermission("users.read"), f.UserHandler.GetUsers)
	users.GET("/:id", middleware.RequirePermission("users.read"), f.UserHandler.GetUser)
	users.PUT("/:id", middleware.RequirePermission("users.update"), f.UserHandler.UpdateUser)
	users.DELETE("/:id", middleware.RequirePermission("users.delete"), f.UserHandler.DeleteUser)
	users.POST("/:id/restore", middleware.RequirePermission("users.restore"), f.UserHandler.RestoreUser)

	// Role management routes - require specific permissions
	roles := protected.Group("/roles")
	roles.POST("", middleware.RequirePermission("roles.create"), f.RoleHandler.CreateRole)
	roles.GET("", middleware.RequirePermission("roles.read"), f.RoleHandler.GetRoles)
	roles.GET("/:id", middleware.RequirePermission("roles.read"), f.RoleHandler.GetRole)
	roles.PUT("/:id", middleware.RequirePermission("roles.update"), f.RoleHandler.UpdateRole)
	roles.DELETE("/:id", middleware.RequirePermission("roles.delete"), f.RoleHandler.DeleteRole)

	// Permission management routes - accessible to users with role management permissions
	permissions := protected.Group("/permissions")
	permissions.GET("", middleware.RequirePermission("permissions.read"), f.RoleHandler.GetPermissions)
}
