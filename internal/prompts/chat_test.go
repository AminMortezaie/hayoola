package prompts

import (
	"hayoola/internal/knowledge"
	"strings"
	"testing"
)

func TestChatPromptStatesEmptyRetrievalAndCitationRules(t *testing.T) {
	p := Chat("What is MVCC?", nil)
	for _, want := range []string{"No relevant verified knowledge", "Do not invent sources", "What is MVCC?"} {
		if !strings.Contains(p, want) {
			t.Fatalf("prompt missing %q", want)
		}
	}
}
func TestChatPromptAddsRetrievedDocument(t *testing.T) {
	hit := knowledge.SearchHit{Document: knowledge.Document{ID: "doc-1", Title: "MVCC", Source: "PostgreSQL docs"}, Chunk: "READ COMMITTED uses a fresh snapshot per statement."}
	p := Chat("Explain READ COMMITTED", []knowledge.SearchHit{hit})
	if !strings.Contains(p, "[Knowledge doc-1 | MVCC | PostgreSQL docs]") || !strings.Contains(p, hit.Chunk) {
		t.Fatal("retrieved knowledge missing from prompt")
	}
}
