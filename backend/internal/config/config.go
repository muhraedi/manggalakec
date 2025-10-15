package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort       string
	DBDSN         string
	JWTSecret     string
	MinioEndpoint string
	MinioAccess   string
	MinioSecret   string
	MinioBucket   string
	MinioUseSSL   bool
	CORSOrigins   string
	MaxUploadMB   int64
}

func Load() *Config {
	_ = godotenv.Load()
	return &Config{
		AppPort:       getEnv("APP_PORT", "8080"),
		DBDSN:         mustEnv("DB_DSN"),
		JWTSecret:     mustEnv("JWT_SECRET"),
		MinioEndpoint: getEnv("MINIO_ENDPOINT", "localhost:9000"),
		MinioAccess:   mustEnv("MINIO_ACCESS_KEY"),
		MinioSecret:   mustEnv("MINIO_SECRET_KEY"),
		MinioBucket:   getEnv("MINIO_BUCKET", "documents"),
		MinioUseSSL:   getEnv("MINIO_USE_SSL", "false") == "true",
		CORSOrigins:   getEnv("CORS_ORIGINS", "*"),
		MaxUploadMB:   mustInt64("MAX_UPLOAD_MB", 10),
	}
}

func getEnv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("missing env: %s", k)
	}
	return v
}

func mustInt64(k string, def int64) int64 {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		log.Fatalf("bad int env %s: %v", k, err)
	}
	return n
}
