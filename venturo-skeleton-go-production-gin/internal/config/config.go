package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Database  DatabaseConfig
	JWT       JWTConfig
	Server    ServerConfig
	Email     EmailConfig
	Redis     RedisConfig
	RabbitMQ  RabbitMQConfig
	RateLimit RateLimitConfig
	Session   SessionConfig
	CORS      CORSConfig
}

type DatabaseConfig struct {
	Driver   string
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	Charset  string
	SSLMode  string
}

type JWTConfig struct {
	Secret          string
	ExpireHours     int
	SecretRotation  bool
	RotationKey     string
	RotationEnabled bool
}

type ServerConfig struct {
	Port   string
	AppEnv string
}

type EmailConfig struct {
	SMTPHost             string
	SMTPPort             int
	SMTPUser             string
	SMTPPassword         string
	FromEmail            string
	FromName             string
	FrontendURL          string
	VerificationRequired bool
}

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

type RabbitMQConfig struct {
	URL            string
	Host           string
	Port           int
	User           string
	Password       string
	VHost          string
	EmailQueueName string
	Enabled        bool
}

type RateLimitConfig struct {
	LoginMax       int
	LoginWindow    int // minutes
	RegisterMax    int
	RegisterWindow int // minutes
	EmailMax       int
	EmailWindow    int // minutes
}

type SessionConfig struct {
	Enabled       bool
	MaxSessions   int
	TrackActivity bool
}

type CORSConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	AllowCredentials bool
}

func GetConfig() *Config {
	_ = godotenv.Load() // Ignore error, file might not exist in production

	dbPort, _ := strconv.Atoi(getEnv("DB_PORT", "3306"))
	jwtExpire, _ := strconv.Atoi(getEnv("JWT_EXPIRE_HOURS", "24"))
	jwtRotationEnabled, _ := strconv.ParseBool(getEnv("JWT_ROTATION_ENABLED", "false"))
	smtpPort, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	redisPort, _ := strconv.Atoi(getEnv("REDIS_PORT", "6379"))
	redisDB, _ := strconv.Atoi(getEnv("REDIS_DB", "0"))
	emailVerificationRequired, _ := strconv.ParseBool(getEnv("EMAIL_VERIFICATION_REQUIRED", "true"))

	// Rate limiting config
	loginMax, _ := strconv.Atoi(getEnv("RATE_LIMIT_LOGIN_MAX", "5"))
	loginWindow, _ := strconv.Atoi(getEnv("RATE_LIMIT_LOGIN_WINDOW", "15"))
	registerMax, _ := strconv.Atoi(getEnv("RATE_LIMIT_REGISTER_MAX", "10"))
	registerWindow, _ := strconv.Atoi(getEnv("RATE_LIMIT_REGISTER_WINDOW", "60"))
	emailMax, _ := strconv.Atoi(getEnv("RATE_LIMIT_EMAIL_MAX", "5"))
	emailWindow, _ := strconv.Atoi(getEnv("RATE_LIMIT_EMAIL_WINDOW", "60"))

	// Session config
	sessionEnabled, _ := strconv.ParseBool(getEnv("SESSION_ENABLED", "true"))
	maxSessions, _ := strconv.Atoi(getEnv("SESSION_MAX_PER_USER", "5"))
	trackActivity, _ := strconv.ParseBool(getEnv("SESSION_TRACK_ACTIVITY", "true"))

	// RabbitMQ config
	rabbitmqEnabled, _ := strconv.ParseBool(getEnv("RABBITMQ_ENABLED", "false"))
	rabbitmqPort, _ := strconv.Atoi(getEnv("RABBITMQ_PORT", "5672"))

	// CORS config
	corsOrigins := getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3001,http://localhost:5174")
	corsMethods := getEnv("CORS_ALLOWED_METHODS", "GET,POST,PUT,DELETE,OPTIONS")
	corsHeaders := getEnv("CORS_ALLOWED_HEADERS", "Origin,Content-Type,Accept,Authorization,X-Request-ID")
	corsCredentials, _ := strconv.ParseBool(getEnv("CORS_ALLOW_CREDENTIALS", "true"))

	return &Config{
		Database: DatabaseConfig{
			Driver:   getEnv("DB_DRIVER", "mysql"),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     dbPort,
			User:     getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", ""),
			Name:     getEnv("DB_NAME", "erlionet_auth"),
			Charset:  getEnv("DB_CHARSET", "utf8mb4"),
			SSLMode:  getEnv("DB_SSL_MODE", "disable"),
		},
		JWT: JWTConfig{
			Secret:          getEnv("JWT_SECRET", "your-secret-key"),
			ExpireHours:     jwtExpire,
			RotationEnabled: jwtRotationEnabled,
			RotationKey:     getEnv("JWT_ROTATION_KEY", ""),
		},
		Server: ServerConfig{
			Port:   getEnv("PORT", "3001"),
			AppEnv: getEnv("APP_ENV", "development"),
		},
		Email: EmailConfig{
			SMTPHost:             getEnv("SMTP_HOST", "smtp.gmail.com"),
			SMTPPort:             smtpPort,
			SMTPUser:             getEnv("SMTP_USER", ""),
			SMTPPassword:         getEnv("SMTP_PASSWORD", ""),
			FromEmail:            getEnv("FROM_EMAIL", "noreply@erlionet.com"),
			FromName:             getEnv("FROM_NAME", "Erlionet"),
			FrontendURL:          getEnv("FRONTEND_URL", "http://localhost:5174"),
			VerificationRequired: emailVerificationRequired,
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     redisPort,
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       redisDB,
		},
		RabbitMQ: RabbitMQConfig{
			URL:            getEnv("RABBITMQ_URL", ""),
			Host:           getEnv("RABBITMQ_HOST", "localhost"),
			Port:           rabbitmqPort,
			User:           getEnv("RABBITMQ_USER", "guest"),
			Password:       getEnv("RABBITMQ_PASSWORD", "guest"),
			VHost:          getEnv("RABBITMQ_VHOST", "/"),
			EmailQueueName: getEnv("RABBITMQ_EMAIL_QUEUE", "email_queue"),
			Enabled:        rabbitmqEnabled,
		},
		RateLimit: RateLimitConfig{
			LoginMax:       loginMax,
			LoginWindow:    loginWindow,
			RegisterMax:    registerMax,
			RegisterWindow: registerWindow,
			EmailMax:       emailMax,
			EmailWindow:    emailWindow,
		},
		Session: SessionConfig{
			Enabled:       sessionEnabled,
			MaxSessions:   maxSessions,
			TrackActivity: trackActivity,
		},
		CORS: CORSConfig{
			AllowedOrigins:   strings.Split(corsOrigins, ","),
			AllowedMethods:   strings.Split(corsMethods, ","),
			AllowedHeaders:   strings.Split(corsHeaders, ","),
			AllowCredentials: corsCredentials,
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
