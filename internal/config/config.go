package config

import "os"

type Config struct { Port, DatabaseURL, JWTSecret, AllowedOrigins, RecognitionURL, RecognitionAPIKey string }

func Load() Config {
	return Config{
		Port: env("PORT", "8080"),
		DatabaseURL: env("DATABASE_URL", "postgres://smartbrain:smartbrain@localhost:5432/smartbrain?sslmode=disable"),
		JWTSecret: env("JWT_SECRET", ""),
		AllowedOrigins: env("ALLOWED_ORIGINS", "http://localhost:5173"),
		RecognitionURL: env("RECOGNITION_API_URL", ""),
		RecognitionAPIKey: env("RECOGNITION_API_KEY", ""),
	}
}
func env(key, fallback string) string { if value := os.Getenv(key); value != "" { return value }; return fallback }
