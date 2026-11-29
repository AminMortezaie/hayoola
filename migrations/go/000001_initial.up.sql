CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE TABLE knowledge_documents (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 title varchar(300) NOT NULL,
 document_type varchar(40) NOT NULL CHECK(document_type IN ('concept','explanation','engineering_principle','architecture_decision','code_example','correction','lesson_learned')),
 category varchar(80) NOT NULL,
 tags text[] NOT NULL DEFAULT '{}',
 source text NOT NULL DEFAULT '',
 content text NOT NULL,
 verification_status varchar(20) NOT NULL DEFAULT 'pending' CHECK(verification_status IN ('pending','verified','rejected')),
 version integer NOT NULL DEFAULT 1,
 created_at timestamptz NOT NULL DEFAULT now(),
 updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE knowledge_chunks (
 id bigserial PRIMARY KEY,
 document_id uuid NOT NULL REFERENCES knowledge_documents(id) ON DELETE CASCADE,
 document_version integer NOT NULL,
 chunk_index integer NOT NULL,
 content text NOT NULL,
 embedding vector(768),
 search_vector tsvector GENERATED ALWAYS AS (to_tsvector('english', content)) STORED,
 UNIQUE(document_id,document_version,chunk_index)
);
CREATE INDEX knowledge_chunks_search_idx ON knowledge_chunks USING gin(search_vector);
CREATE INDEX knowledge_chunks_embedding_idx ON knowledge_chunks USING hnsw(embedding vector_cosine_ops);
CREATE INDEX knowledge_chunks_doc_version_idx ON knowledge_chunks(document_id,document_version);
