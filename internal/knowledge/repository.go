package knowledge

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ Pool *pgxpool.Pool }

func vec(v []float32) string {
	var b strings.Builder
	b.WriteByte('[')
	for i, x := range v {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%g", x)
	}
	b.WriteByte(']')
	return b.String()
}

const cols = `d.id::text,d.title,d.document_type,d.category,to_json(d.tags),coalesce(d.source,''),d.content,d.verification_status,d.version,d.created_at,d.updated_at`

func scan(row pgx.Row) (Document, error) {
	var d Document
	var tags []byte
	err := row.Scan(&d.ID, &d.Title, &d.Type, &d.Category, &tags, &d.Source, &d.Content, &d.Status, &d.Version, &d.CreatedAt, &d.UpdatedAt)
	if err == nil {
		err = json.Unmarshal(tags, &d.Tags)
	}
	return d, err
}
func (r *Repository) Create(ctx context.Context, req CreateRequest, chunks []string, vectors [][]float32) (Document, error) {
	tx, e := r.Pool.Begin(ctx)
	if e != nil {
		return Document{}, e
	}
	defer tx.Rollback(ctx)
	status := Pending
	if !Categories[req.Type] || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Content) == "" {
		return Document{}, fmt.Errorf("invalid type or document fields")
	}
	if len(chunks) != len(vectors) {
		return Document{}, fmt.Errorf("each chunk must have an embedding")
	}
	if req.Category == "" {
		req.Category = req.Type
	}
	tags, _ := json.Marshal(req.Tags)
	d, e := scan(tx.QueryRow(ctx, `INSERT INTO knowledge_documents(title,document_type,category,tags,source,content,verification_status) VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING `+cols, req.Title, req.Type, req.Category, tags, req.Source, req.Content, status))
	if e != nil {
		return Document{}, e
	}
	if e = insert(ctx, tx, d, chunks, vectors); e != nil {
		return Document{}, e
	}
	if e = tx.Commit(ctx); e != nil {
		return Document{}, e
	}
	return d, nil
}
func insert(ctx context.Context, tx pgx.Tx, d Document, chunks []string, vectors [][]float32) error {
	for i, c := range chunks {
		var embedding any
		if i < len(vectors) && len(vectors[i]) > 0 {
			embedding = vec(vectors[i])
		}
		if _, e := tx.Exec(ctx, `INSERT INTO knowledge_chunks(document_id,document_version,chunk_index,content,embedding) VALUES($1,$2,$3,$4,$5::vector)`, d.ID, d.Version, i, c, embedding); e != nil {
			return e
		}
	}
	return nil
}
func (r *Repository) Get(ctx context.Context, id string) (Document, error) {
	return scan(r.Pool.QueryRow(ctx, `SELECT `+cols+` FROM knowledge_documents WHERE id=$1`, id))
}
func (r *Repository) Update(ctx context.Context, id string, req UpdateRequest, chunks []string, vectors [][]float32) (Document, error) {
	if len(chunks) != len(vectors) {
		return Document{}, fmt.Errorf("each chunk must have an embedding")
	}
	tx, e := r.Pool.Begin(ctx)
	if e != nil {
		return Document{}, e
	}
	defer tx.Rollback(ctx)
	if e = ValidateUpdate(req); e != nil {
		return Document{}, e
	}
	old, e := scan(tx.QueryRow(ctx, `SELECT `+cols+` FROM knowledge_documents WHERE id=$1 FOR UPDATE`, id))
	if e != nil {
		return Document{}, e
	}
	if req.Title != nil {
		old.Title = *req.Title
	}
	if req.Type != nil {
		old.Type = *req.Type
	}
	if req.Category != nil {
		old.Category = *req.Category
	}
	if req.Tags != nil {
		old.Tags = *req.Tags
	}
	if req.Source != nil {
		old.Source = *req.Source
	}
	if req.Content != nil {
		old.Content = *req.Content
	}
	tags, _ := json.Marshal(old.Tags)
	old, e = scan(tx.QueryRow(ctx, `UPDATE knowledge_documents SET title=$2,document_type=$3,category=$4,tags=$5,source=$6,content=$7,version=version+1,updated_at=now() WHERE id=$1 RETURNING `+cols, id, old.Title, old.Type, old.Category, tags, old.Source, old.Content))
	if e != nil {
		return Document{}, e
	}
	if e = insert(ctx, tx, old, chunks, vectors); e != nil {
		return Document{}, e
	}
	if _, e = tx.Exec(ctx, `DELETE FROM knowledge_chunks WHERE document_id=$1 AND document_version < $2`, id, old.Version); e != nil {
		return Document{}, e
	}
	if e = tx.Commit(ctx); e != nil {
		return Document{}, e
	}
	return old, nil
}
func (r *Repository) Verify(ctx context.Context, id string, status Status) (Document, error) {
	if e := ValidateVerificationStatus(status); e != nil {
		return Document{}, e
	}
	return scan(r.Pool.QueryRow(ctx, `UPDATE knowledge_documents SET verification_status=$2,updated_at=now() WHERE id=$1 RETURNING `+cols, id, status))
}
func (r *Repository) Delete(ctx context.Context, id string) error {
	tag, e := r.Pool.Exec(ctx, `DELETE FROM knowledge_documents WHERE id=$1`, id)
	if e == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return e
}
func (r *Repository) Search(ctx context.Context, q string, limit int, verified bool, embedding []float32) ([]SearchHit, error) {
	if limit < 1 || limit > 50 {
		limit = 5
	}
	literal := any(nil)
	if len(embedding) > 0 {
		literal = vec(embedding)
	}
	rows, e := r.Pool.Query(ctx, `WITH ranked AS (SELECT c.document_id,c.document_version,c.content,CASE WHEN $3::vector IS NULL THEN 0 ELSE 1-(c.embedding <=> $3::vector) END sem,ts_rank_cd(c.search_vector,websearch_to_tsquery('english',$1)) lexical FROM knowledge_chunks c JOIN knowledge_documents d ON d.id=c.document_id AND d.version=c.document_version WHERE (NOT $2 OR d.verification_status='verified') AND (c.search_vector @@ websearch_to_tsquery('english',$1) OR ($3::vector IS NOT NULL AND c.embedding IS NOT NULL))), combined AS (SELECT *,0.65*sem+0.35*lexical score FROM ranked) SELECT `+cols+`,x.score,x.content FROM combined x JOIN knowledge_documents d ON d.id=x.document_id AND d.version=x.document_version ORDER BY x.score DESC LIMIT $4`, q, verified, literal, limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []SearchHit{}
	for rows.Next() {
		var d Document
		var tags []byte
		var score float64
		var chunk string
		if e = rows.Scan(&d.ID, &d.Title, &d.Type, &d.Category, &tags, &d.Source, &d.Content, &d.Status, &d.Version, &d.CreatedAt, &d.UpdatedAt, &score, &chunk); e != nil {
			return nil, e
		}
		if e = json.Unmarshal(tags, &d.Tags); e != nil {
			return nil, e
		}
		out = append(out, SearchHit{Document: d, Score: score, Chunk: chunk})
	}
	return out, rows.Err()
}
