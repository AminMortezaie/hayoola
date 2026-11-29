# Hayoola

Hayoola is a local-first engineering knowledge service. PostgreSQL with pgvector is the persistent source of truth. Go provides the REST API, versioned Markdown chunks, hybrid full-text/semantic retrieval, and a replaceable local model provider (Ollama by default). New documents default to `pending`; chat searches `verified` documents only.

## Run locally

Install Docker Compose and [Ollama](https://ollama.com/). Copy the local environment defaults and start the database:

```sh
cp .env.example .env
docker compose up -d postgres
```

If Qwen is not installed, download both required models:

```sh
ollama pull qwen2.5-coder:7b
ollama pull nomic-embed-text:latest
```

If Qwen is already installed, download the embedding model if needed:

```sh
ollama pull nomic-embed-text:latest
```

Start Hayoola and PostgreSQL with Docker Compose:

```sh
docker compose up --build
```

The API listens on `127.0.0.1:8000`. Migrations run at startup. PostgreSQL is available to the app inside Compose and does not claim a host port. Its data lives in the named `hayoola-postgres` volume; stopping/removing containers does not remove it. Go is only needed to run tests or develop the app outside Docker.

Configure with `HAYOOLA_DATABASE_URL`, `HAYOOLA_OLLAMA_URL`, `HAYOOLA_CHAT_MODEL`, `HAYOOLA_EMBEDDING_MODEL`, `HAYOOLA_EMBEDDING_DIMENSIONS`, `HAYOOLA_CHUNK_SIZE`, `HAYOOLA_RETRIEVAL_LIMIT`, `HAYOOLA_DB_MAX_CONNECTIONS`, and `HAYOOLA_HTTP_ADDRESS`. `POSTGRES_*` controls local Compose credentials. The checked-in defaults are for local development only; set private credentials in `.env`.

## API

- `GET /health`
- `POST /knowledge`: title, type, category, tags, source, content; optionally `verification_status`. New documents are pending by default.
- `GET /knowledge/{id}`
- `PUT /knowledge/{id}`: partial document update; replaces its chunks and embeddings transactionally.
- `DELETE /knowledge/{id}`
- `POST /knowledge/{id}/verify`: `{ "status": "verified" }` or `{ "status": "rejected" }`.
- `POST /knowledge/search`: `{ "query": "READ COMMITTED", "verified_only": true, "limit": 5 }`.
- `POST /chat`: `{ "question": "How does READ COMMITTED work?" }`; response includes the answer and document references.

Supported `type` values: `concept`, `explanation`, `engineering_principle`, `architecture_decision`, `code_example`, `correction`, `lesson_learned`. Markdown is preserved as submitted. Search combines PostgreSQL English full-text rank with cosine similarity over chunk embeddings. Chunks carry the document version, and retrieval only joins the current version.

## Initial knowledge

[knowledge/postgresql-mvcc.md](knowledge/postgresql-mvcc.md) is the reviewed PostgreSQL MVCC collection. Submit its Markdown content to `POST /knowledge`, with `type: "explanation"`, `category: "database"`, source set to the PostgreSQL documentation/review provenance, and `verification_status: "verified"`. Verification is explicit; ingestion defaults to pending.

## Tests and migrations

```sh
go test ./...
go test -race ./...
```

Tests requiring PostgreSQL/Ollama need those local services. Go SQL migrations are in `migrations/go/` and startup applies them using golang-migrate. No automatic destructive database operation is performed.

## Agent integration

The REST API is the shared knowledge interface for coding agents. MCP remains a follow-up; when added it should call the same service methods rather than implement separate retrieval logic.
