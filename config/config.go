package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Server   ServerConfig
	CORS     CORSConfig
	Logging  LoggingConfig
	Security SecurityConfig
	SSL      SSLConfig
	Email    EmailConfig
	SMS      SMSConfig
}

type AppConfig struct {
	Environment string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

type JWTConfig struct {
	Secret    string
	ExpiresIn time.Duration
}

type ServerConfig struct {
	Port    string
	GinMode string
}

type CORSConfig struct {
	AllowedOrigins string
}

type LoggingConfig struct {
	Level  string
	Format string
}

type SecurityConfig struct {
	RateLimitEnabled           bool
	RateLimitRequestsPerMinute int
}

type SSLConfig struct {
	Enabled  bool
	CertPath string
	KeyPath  string
}

type EmailConfig struct {
	Enabled  bool
	Host     string
	Port     int
	Username string
	Password string
	From     string
	FromName string
	UseTLS   bool
	UseSSL   bool
}

type SMSConfig struct {
	Enabled    bool
	Provider   string
	APIKey     string
	APISecret  string
	FromNumber string
	TestMode   bool
}

var GlobalConfig *Config

func LoadConfig() {
	// Determine environment
	environment := getEnv("APP_ENV", "development")

	// Load environment-specific .env file
	envFile := fmt.Sprintf(".env.%s", environment)
	if err := godotenv.Load(envFile); err != nil {
		log.Printf("No %s file found, trying .env file", envFile)
		if err := godotenv.Load(); err != nil {
			log.Println("No .env file found, using environment variables only")
		}
	} else {
		log.Printf("Loaded configuration from %s", envFile)
	}

	expiresIn, err := time.ParseDuration(getEnv("JWT_EXPIRES_IN", "24h"))
	if err != nil {
		expiresIn = 24 * time.Hour
	}

	GlobalConfig = &Config{
		App: AppConfig{
			Environment: getEnv("APP_ENV", "development"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "3306"),
			User:     getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", "password"),
			Name:     getEnv("DB_NAME", "gin_me_db"),
		},
		JWT: JWTConfig{
			Secret:    getEnv("JWT_SECRET", "your-secret-key"),
			ExpiresIn: expiresIn,
		},
		Server: ServerConfig{
			Port:    getEnv("PORT", "8080"),
			GinMode: getEnv("GIN_MODE", "debug"),
		},
		CORS: CORSConfig{
			AllowedOrigins: getEnv("ALLOWED_ORIGINS", "http://localhost:3000"),
		},
		Logging: LoggingConfig{
			Level:  getEnv("LOG_LEVEL", "debug"),
			Format: getEnv("LOG_FORMAT", "text"),
		},
		Security: SecurityConfig{
			RateLimitEnabled:           getBoolEnv("RATE_LIMIT_ENABLED", false),
			RateLimitRequestsPerMinute: getIntEnv("RATE_LIMIT_REQUESTS_PER_MINUTE", 100),
		},
		SSL: SSLConfig{
			Enabled:  getBoolEnv("SSL_ENABLED", false),
			CertPath: getEnv("SSL_CERT_PATH", ""),
			KeyPath:  getEnv("SSL_KEY_PATH", ""),
		},
		Email: EmailConfig{
			Enabled:  getBoolEnv("EMAIL_ENABLED", false),
			Host:     getEnv("EMAIL_HOST", "smtp.gmail.com"),
			Port:     getIntEnv("EMAIL_PORT", 587),
			Username: getEnv("EMAIL_USERNAME", ""),
			Password: getEnv("EMAIL_PASSWORD", ""),
			From:     getEnv("EMAIL_FROM", ""),
			FromName: getEnv("EMAIL_FROM_NAME", "Gin App"),
			UseTLS:   getBoolEnv("EMAIL_USE_TLS", true),
			UseSSL:   getBoolEnv("EMAIL_USE_SSL", false),
		},
		SMS: SMSConfig{
			Enabled:    getBoolEnv("SMS_ENABLED", false),
			Provider:   getEnv("SMS_PROVIDER", "twilio"),
			APIKey:     getEnv("SMS_API_KEY", ""),
			APISecret:  getEnv("SMS_API_SECRET", ""),
			FromNumber: getEnv("SMS_FROM_NUMBER", ""),
			TestMode:   getBoolEnv("SMS_TEST_MODE", true),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getBoolEnv(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true" || value == "1" || value == "yes"
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var intValue int
		if _, err := fmt.Sscanf(value, "%d", &intValue); err == nil {
			return intValue
		}
	}
	return defaultValue
}
