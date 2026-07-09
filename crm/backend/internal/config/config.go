package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all runtime configuration, sourced from environment variables.
type Config struct {
	Env  string
	Port string

	PostgresDSN string

	RedisAddr     string
	RedisPassword string
	RedisDB       int

	ElasticURL string

	RabbitMQURL string

	JWTSecret          string
	AccessTokenTTL     time.Duration
	RefreshTokenTTL    time.Duration
	CookieDomain       string
	CookieSecure       bool
	CORSAllowedOrigins []string

	TelegramBotToken string
	SMTPHost         string
	SMTPPort         int
	SMTPUser         string
	SMTPPassword     string
	SMTPFrom         string
}

// Load reads configuration from the environment, applying sensible dev defaults.
func Load() *Config {
	return &Config{
		Env:  env("APP_ENV", "development"),
		Port: env("PORT", "8080"),

		PostgresDSN: env("DATABASE_URL", "postgres://crm:crm@localhost:5432/crm?sslmode=disable"),

		RedisAddr:     env("REDIS_ADDR", "localhost:6379"),
		RedisPassword: env("REDIS_PASSWORD", ""),
		RedisDB:       envInt("REDIS_DB", 0),

		ElasticURL: env("ELASTICSEARCH_URL", "http://localhost:9200"),

		RabbitMQURL: env("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),

		JWTSecret:          env("JWT_SECRET", "dev-insecure-secret-change-me"),
		AccessTokenTTL:     envDuration("ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTokenTTL:    envDuration("REFRESH_TOKEN_TTL", 7*24*time.Hour),
		CookieDomain:       env("COOKIE_DOMAIN", ""),
		CookieSecure:       envBool("COOKIE_SECURE", false),
		CORSAllowedOrigins: envList("CORS_ALLOWED_ORIGINS", []string{"http://localhost:3000"}),

		TelegramBotToken: env("TELEGRAM_BOT_TOKEN", ""),
		SMTPHost:         env("SMTP_HOST", ""),
		SMTPPort:         envInt("SMTP_PORT", 587),
		SMTPUser:         env("SMTP_USER", ""),
		SMTPPassword:     env("SMTP_PASSWORD", ""),
		SMTPFrom:         env("SMTP_FROM", "no-reply@webcam-crm.local"),
	}
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func envBool(key string, def bool) bool {
	if v, ok := os.LookupEnv(key); ok {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}

func envDuration(key string, def time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func envList(key string, def []string) []string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		var out []string
		start := 0
		for i := 0; i <= len(v); i++ {
			if i == len(v) || v[i] == ',' {
				out = append(out, trim(v[start:i]))
				start = i + 1
			}
		}
		return out
	}
	return def
}

func trim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}
