# rag-pipeline

A Retrieval-Augmented Generation (RAG) pipeline built in Go. Demonstrates how to ground LLM responses in real knowledge bases using semantic search — answers come from your documents, not from the model's general knowledge.

Complements [support-agent](https://github.com/jcasmer/support-agent) — the `ResolverAgent` in that project could use this pipeline to answer from a real knowledge base instead of relying solely on the LLM.

---

## What is RAG?

```
User query
    │
    ▼
Embed query → vector search → retrieve top K docs → build prompt → LLM → answer
```

Instead of asking the LLM to answer from memory, RAG retrieves relevant documents from your knowledge base and passes them as context. The LLM answers only from what you give it — no hallucinations from general knowledge.

---

## Architecture

```
cmd/
├── server/
│   └── main.go          ← HTTP API server
└── ingest/
    └── main.go          ← CLI to embed and store documents

internal/
├── embedding/
│   └── embedder.go      ← generates vector embeddings via Voyage AI
├── store/
│   └── store.go         ← PostgreSQL + pgvector: insert and similarity search
├── retriever/
│   └── retriever.go     ← embeds query, searches similar documents
├── generator/
│   └── generator.go     ← builds prompt with context, calls Anthropic API
├── pipeline/
│   └── pipeline.go      ← orchestrates retriever → generator flow
└── handler/
    └── query.go         ← HTTP handler

migrations/
└── 001_init.sql         ← PostgreSQL schema with pgvector

docs/                    ← markdown documents to ingest
├── 2fa.md
├── billing.md
└── api-errors.md
```

---

## Stack

| Component | Technology |
|---|---|
| Language | Go 1.26 |
| Embeddings | Voyage AI — `voyage-3` (1024 dimensions) |
| Vector store | PostgreSQL + pgvector (HNSW index, cosine similarity) |
| Generation | Anthropic — `claude-haiku-4-5` |
| Database driver | sqlx + lib/pq |

---

## How it works

### 1. Ingestion (offline)

```
docs/*.md → Voyage AI embed → []float64 (1024 dims) → PostgreSQL pgvector
```

The ingestor reads all `.md` files from the `docs/` folder, generates an embedding for each one via Voyage AI, and stores them in PostgreSQL with their vector representation.

### 2. Query (online)

```
User query → embed → cosine similarity search → top 3 docs → prompt → Anthropic → answer
```

The query is embedded with the same model used during ingestion. pgvector finds the top 3 most similar documents using the `<=>` cosine distance operator. The generator builds a prompt with those documents as context and calls the Anthropic API.

### 3. Grounded generation

The system prompt explicitly instructs the LLM to answer **only** from the provided context:

```
Answer the user's question using ONLY the context provided below.
If the context does not contain enough information, say so clearly.
Do not make up information that is not in the context.
```

---

## API

### POST /v1/query

**Request**
```json
{
  "query": "How do I enable two-factor authentication?"
}
```

**Response**
```json
{
  "query": "How do I enable two-factor authentication?",
  "answer": "To enable 2FA: 1. Go to Account Settings 2. Click Security...",
  "request_id": "req-1779934664912360200",
  "duration_ms": 3836
}
```

### GET /health

Returns `200 OK`.

---

## Configuration

| Variable | Required | Description |
|---|---|---|
| `ANTHROPIC_API_KEY` | yes | Anthropic API key for generation |
| `VOYAGE_API_KEY` | yes | Voyage AI API key for embeddings |
| `DATABASE_URL` | yes | PostgreSQL connection string |
| `PORT` | no | HTTP port (default: `8081`) |

Create a `.env` file in the project root:

```env
ANTHROPIC_API_KEY=sk-ant-xxxxxx
VOYAGE_API_KEY=pa-xxxxxx
DATABASE_URL=postgres://postgres:postgres@localhost:5433/rag?sslmode=disable
PORT=8081
```

---

## Running the project

### Prerequisites

- Go 1.26+
- PostgreSQL with pgvector extension
- Docker (recommended for pgvector)

### Start PostgreSQL with pgvector

```bash
docker run -d \
  --name pgvector \
  -e "POSTGRES_PASSWORD=postgres" \
  -e "POSTGRES_DB=rag" \
  -p 5433:5432 \
  pgvector/pgvector:pg16
```

### Run migrations

Execute `migrations/001_init.sql` against your database.

### Ingest documents

```bash
go run ./cmd/ingest
```

Add your own `.md` files to the `docs/` folder before running.

### Start the server

```bash
go run ./cmd/server
```

### Build

```bash
go build -o bin/server ./cmd/server
go build -o bin/ingest ./cmd/ingest
```

---

## Adding your own documents

1. Add `.md` files to the `docs/` folder
2. Run `go run ./cmd/ingest`
3. Query via `POST /v1/query`

The ingestor automatically infers the category from the filename:
- Files containing `billing`, `invoice`, or `payment` → `billing`
- Files containing `api`, `error`, or `technical` → `technical`
- Everything else → `general`

---

## Key design decisions

### Embedder interface in retriever
The retriever depends on an `Embedder` interface, not the concrete `embedding.Embedder`. Switching embedding providers (Voyage → Gemini → OpenAI) requires changing one file.

### float64SliceToString
pgvector expects vectors in `[0.1,0.2,0.3]` format. Go's `pq` driver doesn't handle this natively — we serialize manually to avoid introducing ORM dependencies.

### Grounded generation
The system prompt hard-constrains the LLM to answer only from context. Without this, the LLM blends retrieved context with general knowledge and responses become unreliable.

### Two binaries
`cmd/server` and `cmd/ingest` are separate binaries. Ingestion is an offline batch process — it doesn't need to run inside the HTTP server.

---

## RAG patterns demonstrated

| Pattern | Where |
|---|---|
| Semantic search | `store.go` — `<=>` cosine distance operator |
| Embedding pipeline | `embedder.go` → `retriever.go` |
| Grounded generation | `generator.go` — system prompt constraint |
| Context window management | `pipeline.go` — top K documents |
| Provider-agnostic embedder | `retriever.go` — `Embedder` interface |
| Offline ingestion | `cmd/ingest/main.go` |

---

## What's next

- [ ] Chunking strategy — split large documents into smaller chunks before embedding
- [ ] Metadata filtering — filter by category before vector search
- [ ] Reranking — use a second model to rerank retrieved documents
- [ ] Hybrid search — combine vector search with full-text search (BM25)
- [ ] Integrate with support-agent as the ResolverAgent knowledge base
