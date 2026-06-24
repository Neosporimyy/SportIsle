package config

import (
	"SGRS/pkg/logger"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type (
	Config struct {
		Environment string
		Postgres    PostgresConfig
		HTTP        HTTPConfig
		Auth        AuthConfig
		OAuth       OAuthConfig
		FileStorage FileStorageConfig
		Maps        MapConfig
		Payment     PaymentConfig
		Frontend    FrontendConfig
		Email       EmailConfig
		Cache       RedisConfig
	}

	PostgresConfig struct {
		Host            string
		Port            string
		User            string
		Password        string
		DBName          string
		SSLMode         string
		MaxOpenConns    int
		MaxIdleConns    int
		ConnMaxLifetime time.Duration
		ConnMaxIdleTime time.Duration
		PingTimeout     time.Duration
		MigrateOnStart  bool
	}

	AuthConfig struct {
		AccessTokenTTL  time.Duration
		RefreshTokenTTL time.Duration
		SigningKey      string
	}

	OAuthConfig struct {
		GoogleClientId    string
		GoogleSecret      string
		GoogleRedirectURL string
	}

	HTTPConfig struct {
		Host               string
		Port               string
		ReadTimeout        time.Duration
		WriteTimeout       time.Duration
		IdleTimeout        time.Duration
		MaxHeaderMegabytes int
	}

	FileStorageConfig struct {
		Endpoint        string
		AccessKeyId     string
		SecretAccessKey string
		Bucket          string
		UseSSL          bool
		PublicURL       string
	}
	MapConfig struct {
		YandexAPIKey string
	}

	PaymentConfig struct {
		ShopId    string
		SecretKey string
	}
	FrontendConfig struct {
		URL string
	}

	EmailConfig struct {
		SmtpHost  string
		SmtpPort  string
		SmtpUser  string
		SmtpPass  string
		FromEmail string
		FromName  string
	}

	RedisConfig struct {
		Address  string
		Password string
		DB       int
	}
)

func Load() (*Config, error) {
	if os.Getenv("ENV") == "development" {
		if _, err := os.Stat("/.dockerenv"); err != nil {
			_ = godotenv.Load()
		} else {
			logger.Info("Running inside Docker - skipping .env file")
		}
	}

	cfg := &Config{
		Environment: mustGetEnv("ENV"),
		Postgres: PostgresConfig{
			Host:     mustGetEnv("DB_HOST"),
			Port:     mustGetEnv("DB_PORT"),
			User:     mustGetEnv("DB_USER"),
			Password: mustGetEnv("DB_PASSWORD"),
			DBName:   mustGetEnv("DB_NAME"),

			SSLMode:         getEnv("DB_SSLMODE", "disable"),
			MaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 25),
			ConnMaxLifetime: getEnvDuration("DB_CONN_MAX_LIFETIME", 10*time.Minute),
			ConnMaxIdleTime: getEnvDuration("DB_CONN_MAX_IDLE_TIME", 5*time.Minute),
			PingTimeout:     getEnvDuration("DB_PING_TIMEOUT", 5*time.Second),
			MigrateOnStart:  getEnvBool("DB_MIGRATE_ON_START", true),
		},
		HTTP: HTTPConfig{
			Host:               mustGetEnv("HTTP_HOST"),
			Port:               mustGetEnv("HTTP_PORT"),
			ReadTimeout:        getEnvDuration("HTTP_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:       getEnvDuration("HTTP_WRITE_TIMEOUT", 10*time.Second),
			IdleTimeout:        getEnvDuration("HTTP_IDLE_TIMEOUT", 120*time.Second),
			MaxHeaderMegabytes: getEnvInt("HTTP_MAX_HEADER_MB", 1),
		},

		Auth: AuthConfig{
			SigningKey:      mustGetEnv("JWT_SECRET"),
			AccessTokenTTL:  getEnvDuration("JWT_ACCESS_TTL", 1*time.Hour),
			RefreshTokenTTL: getEnvDuration("JWT_REFRESH_TTL", 720*time.Hour),
		},
		FileStorage: FileStorageConfig{
			Endpoint:        getEnv("STORAGE_ENDPOINT", "storage.yandexcloud.net"),
			AccessKeyId:     getEnv("STORAGE_ACCESS_KEY", ""),
			SecretAccessKey: getEnv("STORAGE_SECRET_KEY", ""),
			Bucket:          getEnv("STORAGE_BUCKET", ""),
			UseSSL:          getEnvBool("STORAGE_USE_SSL", true),
			PublicURL:       getEnv("PUBLIC_URL", "https://storage.yandexcloud.net"),
		},

		Maps: MapConfig{
			YandexAPIKey: mustGetEnv("YANDEX_API_KEY"),
		},
		OAuth: OAuthConfig{
			GoogleClientId:    mustGetEnv("GOOGLE_CLIENT_ID"),
			GoogleSecret:      mustGetEnv("GOOGLE_SECRET"),
			GoogleRedirectURL: mustGetEnv("GOOGLE_REDIRECTURL"),
		},

		Email: EmailConfig{
			SmtpHost:  mustGetEnv("SMTP_HOST"),
			SmtpPort:  mustGetEnv("SMTP_PORT"),
			SmtpUser:  mustGetEnv("SMTP_USER"),
			SmtpPass:  mustGetEnv("SMTP_PASS"),
			FromEmail: mustGetEnv("FROM_EMAIL"),
			FromName:  mustGetEnv("FROM_NAME"),
		},

		Cache: RedisConfig{
			Address:  mustGetEnv("CACHE_ADDRESS"),
			Password: mustGetEnv("CACHE_PASSWORD"),
			DB:       mustGetEnvInt("CACHE_DB"),
		},
	}
	return cfg, nil

}

func mustGetEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		panic(fmt.Sprintf("Environment variable %s is required but not set", key))
	}
	return value
}

func mustGetEnvInt(key string) int {
	value := os.Getenv(key)
	if value == "" {
		panic(fmt.Sprintf("Environment variable %s is required but not set", key))
	}

	intVal, err := strconv.Atoi(value)
	if err != nil {
		panic(fmt.Sprintf("Environment variable %s must be an integer, got: %s", key, value))
	}

	return intVal
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func (c *PostgresConfig) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode,
	)
}
