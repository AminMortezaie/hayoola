package api

import (
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"hayoola/internal/knowledge"
	"hayoola/internal/services"
	"io"
	"log/slog"
	"net/http"
	"strings"
)

type Handler struct {
	Service *services.Service
	Logger  *slog.Logger
}

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/health", h.health)
	r.Post("/knowledge", h.create)
	r.Get("/knowledge/{id}", h.get)
	r.Put("/knowledge/{id}", h.update)
	r.Delete("/knowledge/{id}", h.delete)
	r.Post("/knowledge/search", h.search)
	r.Post("/knowledge/{id}/verify", h.verify)
	r.Post("/chat", h.chat)
	return r
}
func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if e := h.Service.Repo.Pool.Ping(r.Context()); e != nil {
		write(w, 503, map[string]string{"status": "degraded", "database": "unavailable"})
		return
	}
	write(w, 200, map[string]string{"status": "ok", "database": "ok"})
}
func decode(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		if err == nil {
			return errors.New("request must contain a single JSON value")
		}
		return err
	}
	return nil
}
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in knowledge.CreateRequest
	if e := decode(w, r, &in); e != nil {
		write(w, 400, map[string]string{"error": e.Error()})
		return
	}
	if e := knowledge.ValidateCreate(in); e != nil {
		write(w, 400, map[string]string{"error": e.Error()})
		return
	}
	d, e := h.Service.Create(r.Context(), in)
	if e != nil {
		h.fail(w, e)
		return
	}
	write(w, 201, d)
}
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	d, e := h.Service.Repo.Get(r.Context(), chi.URLParam(r, "id"))
	if e != nil {
		h.fail(w, e)
		return
	}
	write(w, 200, d)
}
func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	var in knowledge.UpdateRequest
	if e := decode(w, r, &in); e != nil {
		write(w, 400, map[string]string{"error": e.Error()})
		return
	}
	if e := knowledge.ValidateUpdate(in); e != nil {
		write(w, 400, map[string]string{"error": e.Error()})
		return
	}
	d, e := h.Service.Update(r.Context(), chi.URLParam(r, "id"), in)
	if e != nil {
		h.fail(w, e)
		return
	}
	write(w, 200, d)
}
func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if e := h.Service.Repo.Delete(r.Context(), chi.URLParam(r, "id")); e != nil {
		h.fail(w, e)
		return
	}
	w.WriteHeader(204)
}
func (h *Handler) verify(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status knowledge.Status `json:"status"`
	}
	if e := decode(w, r, &in); e != nil {
		write(w, 400, map[string]string{"error": e.Error()})
		return
	}
	if e := knowledge.ValidateVerificationStatus(in.Status); e != nil {
		write(w, 400, map[string]string{"error": e.Error()})
		return
	}
	d, e := h.Service.Repo.Verify(r.Context(), chi.URLParam(r, "id"), in.Status)
	if e != nil {
		h.fail(w, e)
		return
	}
	write(w, 200, d)
}
func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	var in knowledge.SearchRequest
	if e := decode(w, r, &in); e != nil {
		write(w, 400, map[string]string{"error": e.Error()})
		return
	}
	v := true
	if in.VerifiedOnly != nil {
		v = *in.VerifiedOnly
	}
	hits, e := h.Service.Search(r.Context(), in.Query, in.Limit, v)
	if e != nil {
		h.fail(w, e)
		return
	}
	write(w, 200, hits)
}
func (h *Handler) chat(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Question string `json:"question"`
	}
	if e := decode(w, r, &in); e != nil || strings.TrimSpace(in.Question) == "" {
		write(w, 400, map[string]string{"error": "question is required"})
		return
	}
	answer, hits, e := h.Service.Chat(r.Context(), in.Question)
	if e != nil {
		h.fail(w, e)
		return
	}
	refs := make([]map[string]string, 0, len(hits))
	for _, x := range hits {
		refs = append(refs, map[string]string{"id": x.Document.ID, "title": x.Document.Title, "source": x.Document.Source})
	}
	write(w, 200, map[string]any{"answer": answer, "references": refs})
}
func (h *Handler) fail(w http.ResponseWriter, e error) {
	if errors.Is(e, pgx.ErrNoRows) {
		write(w, 404, map[string]string{"error": "knowledge document not found"})
		return
	}
	h.Logger.Error("request failed", "error", e)
	write(w, 500, map[string]string{"error": "request failed"})
}
