package knowledge

import (
	"strings"
	"testing"
)

func TestChunkMarkdownPreservesContentAndBounds(t *testing.T) {
	content := "# MVCC\n\n" + strings.Repeat("x", 2601)
	chunks := ChunkMarkdown(content, 500)
	if len(chunks) < 5 {
		t.Fatalf("expected several chunks, got %d", len(chunks))
	}
	joined := strings.Join(chunks, "\n\n")
	if !strings.Contains(joined, "# MVCC") || strings.Count(joined, "x") != 2601 {
		t.Fatal("chunking lost content")
	}
	for _, chunk := range chunks {
		if len(chunk) > 500 {
			t.Fatalf("chunk exceeded limit: %d", len(chunk))
		}
	}
}
