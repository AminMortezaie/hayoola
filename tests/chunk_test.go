package tests

import (
	"hayoola/internal/knowledge"
	"hayoola/internal/prompts"
	"strings"
	"testing"
)

func TestChunkMarkdownPreservesContent(t *testing.T) {
	content := "# Intro\n\n" + strings.Repeat("a", 2400)
	chunks := knowledge.ChunkMarkdown(content, 500)
	if len(chunks) < 4 {
		t.Fatalf("expected split chunks, got %d", len(chunks))
	}
	joined := strings.Join(chunks, "\n\n")
	if !strings.Contains(joined, "# Intro") || !strings.Contains(joined, strings.Repeat("a", 100)) {
		t.Fatal("content not retained")
	}
}

func TestChunkMarkdownMaximumSize(t *testing.T) {
	chunks := knowledge.ChunkMarkdown(strings.Repeat("x", 2501), 500)
	for i, chunk := range chunks {
		if len(chunk) > 500 {
			t.Fatalf("chunk %d exceeds configured size: %d", i, len(chunk))
		}
	}
}

func TestCreateDefaultsToPendingAtStorageBoundary(t *testing.T) {
	if err := knowledge.ValidateCreate(knowledge.CreateRequest{Title: "MVCC", Type: "explanation", Content: "Text"}); err != nil {
		t.Fatal(err)
	}
	if err := knowledge.ValidateVerificationStatus("pending"); err == nil {
		t.Fatal("pending must not be set through verification endpoint")
	}
}
func TestPromptUsesOnlyRetrievedReferences(t *testing.T) {
	p := prompts.Chat("question", nil)
	if !strings.Contains(p, "No relevant verified knowledge") || !strings.Contains(p, "Do not invent sources") {
		t.Fatal("missing retrieval constraints")
	}
}
