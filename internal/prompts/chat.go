package prompts

import (
	"fmt"
	"hayoola/internal/knowledge"
	"strings"
)

func Chat(question string, hits []knowledge.SearchHit) string {
	var b strings.Builder
	b.WriteString("You are Hayoola, an engineering assistant. Retrieved documents below are verified knowledge. Use them when relevant and distinguish their claims from general knowledge. Do not invent sources or say information was retrieved unless it appears below. If no document answers the question, say so clearly.\n\nVerified knowledge:\n")
	if len(hits) == 0 {
		b.WriteString("(No relevant verified knowledge was retrieved.)\n")
	}
	for _, h := range hits {
		fmt.Fprintf(&b, "\n[Knowledge %s | %s | %s]\n%s\n", h.Document.ID, h.Document.Title, h.Document.Source, h.Chunk)
	}
	fmt.Fprintf(&b, "\nQuestion:\n%s\n", question)
	return b.String()
}
