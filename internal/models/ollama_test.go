package models

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestOllamaEmbedAndChat(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		var body string
		if r.URL.Path == "/api/embed" {
			body = `{"embeddings":[[0.1,0.2]]}`
		} else {
			body = `{"message":{"content":"answer"}}`
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	o := NewOllama("http://ollama.test", "chat", "embed", time.Second)
	o.Client = client
	v, err := o.Embed(context.Background(), "input")
	if err != nil || len(v) != 2 {
		t.Fatalf("embed: %v %v", v, err)
	}
	answer, err := o.Chat(context.Background(), "prompt")
	if err != nil || answer != "answer" {
		t.Fatalf("chat: %q %v", answer, err)
	}
}
