package services

import (
	"context"
	"fmt"
	"hayoola/internal/config"
	"hayoola/internal/knowledge"
	"hayoola/internal/models"
	"hayoola/internal/prompts"
)

type Service struct {
	Repo     *knowledge.Repository
	Provider models.Provider
	Config   config.Config
}

func (s *Service) vectors(ctx context.Context, text string) ([]string, [][]float32, error) {
	chunks := knowledge.ChunkMarkdown(text, s.Config.ChunkSize)
	vectors := make([][]float32, len(chunks))
	for i, c := range chunks {
		v, e := s.Provider.Embed(ctx, c)
		if e != nil {
			return nil, nil, e
		}
		if len(v) != s.Config.EmbeddingDimensions {
			return nil, nil, fmt.Errorf("embedding has %d dimensions, configured %d", len(v), s.Config.EmbeddingDimensions)
		}
		vectors[i] = v
	}
	return chunks, vectors, nil
}
func (s *Service) Create(ctx context.Context, req knowledge.CreateRequest) (knowledge.Document, error) {
	chunks, v, e := s.vectors(ctx, req.Title+"\n\n"+req.Content)
	if e != nil {
		return knowledge.Document{}, e
	}
	return s.Repo.Create(ctx, req, chunks, v)
}
func (s *Service) Update(ctx context.Context, id string, req knowledge.UpdateRequest) (knowledge.Document, error) {
	old, e := s.Repo.Get(ctx, id)
	if e != nil {
		return knowledge.Document{}, e
	}
	content := old.Content
	if req.Content != nil {
		content = *req.Content
	}
	title := old.Title
	if req.Title != nil {
		title = *req.Title
	}
	chunks, v, e := s.vectors(ctx, title+"\n\n"+content)
	if e != nil {
		return knowledge.Document{}, e
	}
	return s.Repo.Update(ctx, id, req, chunks, v)
}
func (s *Service) Search(ctx context.Context, q string, n int, verified bool) ([]knowledge.SearchHit, error) {
	v, e := s.Provider.Embed(ctx, q)
	if e != nil {
		return nil, e
	}
	return s.Repo.Search(ctx, q, n, verified, v)
}
func (s *Service) Chat(ctx context.Context, q string) (string, []knowledge.SearchHit, error) {
	hits, e := s.Search(ctx, q, s.Config.RetrievalLimit, true)
	if e != nil {
		return "", nil, e
	}
	answer, e := s.Provider.Chat(ctx, prompts.Chat(q, hits))
	return answer, hits, e
}
