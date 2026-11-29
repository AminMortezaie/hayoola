package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("HAYOOLA_DATABASE_URL", "")
	t.Setenv("HAYOOLA_OLLAMA_URL", "")
	t.Setenv("HAYOOLA_CHAT_MODEL", "")
	t.Setenv("HAYOOLA_EMBEDDING_MODEL", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.ChatModel != "qwen2.5-coder:7b" || c.EmbeddingModel != "nomic-embed-text:latest" {
		t.Fatalf("unexpected model defaults: %+v", c)
	}
}

func TestLoadRejectsInvalidLimits(t *testing.T) {
	t.Setenv("HAYOOLA_CHUNK_SIZE", "not-a-number")
	if _, err := Load(); err == nil {
		t.Fatal("expected invalid chunk size error")
	}
}

func TestLoadRejectsEmbeddingDimensionMismatch(t *testing.T) {
	t.Setenv("HAYOOLA_EMBEDDING_DIMENSIONS", "384")
	if _, err := Load(); err == nil {
		t.Fatal("expected schema dimension mismatch error")
	}
}
