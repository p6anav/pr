package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	JWTSecret   string
	Port        string
	UploadDir   string
}

func Load() *Config {
	_ = godotenv.Load()
	return &Config{
		DatabaseURL: getenv("DATABASE_URL", "postgres://sphere:sphere@localhost:5432/projectsphere?sslmode=disable"),
		JWTSecret:   getenv("JWT_SECRET", "dev-secret"),
		Port:        getenv("PORT", "8080"),
		UploadDir:   getenv("UPLOAD_DIR", "./uploads"),
	}
}

func getenv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
