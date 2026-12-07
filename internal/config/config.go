package config

import "os"

type Config struct { Port, DatabaseURL, JWTSecret, AllowedOrigins, RecognitionURL, WorkerAPIKey, AdminEmails string }

func Load() Config {
 return Config{
  Port: env("PORT","8080"),
  DatabaseURL: env("DATABASE_URL","postgres://smartbrain:smartbrain@localhost:5432/smartbrain?sslmode=disable"),
  JWTSecret: env("JWT_SECRET",""),
  AllowedOrigins: env("ALLOWED_ORIGINS","http://localhost:5173"),
  RecognitionURL: env("OPENCV_SERVICE_URL","http://localhost:8090"),
  WorkerAPIKey: env("VISION_WORKER_API_KEY",""),
  AdminEmails: env("ADMIN_EMAILS",""),
 }
}
func env(k, fallback string) string { if v:=os.Getenv(k); v!="" { return v }; return fallback }
