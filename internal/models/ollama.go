package models

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Ollama struct {
	BaseURL, ChatModel, EmbeddingModel string
	Client                             *http.Client
}

func NewOllama(url, chatModel, embedModel string, timeout time.Duration) *Ollama {
	return &Ollama{url, chatModel, embedModel, &http.Client{Timeout: timeout}}
}
func (o *Ollama) post(ctx context.Context, path string, payload any, out any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.BaseURL+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := o.Client.Do(req)
	if err != nil {
		return fmt.Errorf("ollama: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("ollama returned %s", resp.Status)
	}
	if err = json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode ollama response: %w", err)
	}
	return nil
}
func (o *Ollama) Embed(ctx context.Context, input string) ([]float32, error) {
	var r struct {
		Embeddings [][]float32 `json:"embeddings"`
	}
	if err := o.post(ctx, "/api/embed", map[string]any{"model": o.EmbeddingModel, "input": input}, &r); err != nil {
		return nil, err
	}
	if len(r.Embeddings) == 0 {
		return nil, fmt.Errorf("ollama returned no embedding")
	}
	return r.Embeddings[0], nil
}
func (o *Ollama) Chat(ctx context.Context, prompt string) (string, error) {
	var r struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := o.post(ctx, "/api/chat", map[string]any{"model": o.ChatModel, "stream": false, "messages": []any{map[string]string{"role": "user", "content": prompt}}}, &r); err != nil {
		return "", err
	}
	return r.Message.Content, nil
}
