package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port      string
	MongoURI  string
	MongoDB   string
	JWTSecret string
}

func Load() Config {
	// Load .env if present (ignore error when env vars are injected by host).
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	cfg := Config{
		Port:      port,
		MongoURI:  os.Getenv("MONGO_URI"),
		MongoDB:   os.Getenv("MONGO_DB"),
		JWTSecret: os.Getenv("JWT_SECRET"),
	}

	if cfg.MongoURI == "" {
		log.Fatal("missing required environment variable: MONGO_URI")
	}
	if cfg.JWTSecret == "" {
		log.Fatal("missing required environment variable: JWT_SECRET")
	}

	return cfg
}
