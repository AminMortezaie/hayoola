package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	DatabaseURL         string
	OllamaURL           string
	ChatModel           string
	EmbeddingModel      string
	EmbeddingDimensions int
	ChunkSize           int
	RetrievalLimit      int
	MaxConnections      int32
	HTTPAddress         string
	RequestTimeout      time.Duration
}

func Load() (Config, error) {
	c := Config{
		DatabaseURL:         env("HAYOOLA_DATABASE_URL", "postgres://hayoola:hayoola-local@localhost:5432/hayoola?sslmode=disable"),
		OllamaURL:           strings.TrimRight(env("HAYOOLA_OLLAMA_URL", "http://localhost:11434"), "/"),
		ChatModel:           env("HAYOOLA_CHAT_MODEL", "qwen2.5-coder:7b"),
		EmbeddingModel:      env("HAYOOLA_EMBEDDING_MODEL", "nomic-embed-text:latest"),
		HTTPAddress:         env("HAYOOLA_HTTP_ADDRESS", "127.0.0.1:8000"),
		EmbeddingDimensions: envInt("HAYOOLA_EMBEDDING_DIMENSIONS", 768),
		ChunkSize:           envInt("HAYOOLA_CHUNK_SIZE", 1200),
		RetrievalLimit:      envInt("HAYOOLA_RETRIEVAL_LIMIT", 5),
		MaxConnections:      int32(envInt("HAYOOLA_DB_MAX_CONNECTIONS", 5)),
		RequestTimeout:      120 * time.Second,
	}
	if c.EmbeddingDimensions != 768 {
		return Config{}, fmt.Errorf("HAYOOLA_EMBEDDING_DIMENSIONS must be 768 to match the database schema")
	}
	if c.ChunkSize < 100 || c.RetrievalLimit < 1 || c.MaxConnections < 1 {
		return Config{}, fmt.Errorf("chunk size, retrieval limit, and database connections must be positive (chunk size at least 100)")
	}
	return c, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return -1
	}
	return n
}
