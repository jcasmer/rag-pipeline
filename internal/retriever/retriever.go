package retriever

import (
	"context"
	"fmt"

	"github.com/jcasmer/rag-pipeline/internal/store"
)

// Embedder is the interface the retriever depends on
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float64, error)
}

// Retriever finds relevant documents for a given query
type Retriever struct {
	embedder Embedder
	store    *store.Store
	topK     int
}

// New creates a new Retriever
// topK is the number of documents to retrieve per query
func New(embedder Embedder, store *store.Store, topK int) *Retriever {
	return &Retriever{
		embedder: embedder,
		store:    store,
		topK:     topK,
	}
}

// RetrievedDoc is a document returned by the retriever
type RetrievedDoc struct {
	Title    string
	Content  string
	Category string
}

// Retrieve finds the most relevant documents for the given query
func (r *Retriever) Retrieve(ctx context.Context, query string) ([]RetrievedDoc, error) {
	// Step 1: embed the query
	embedding, err := r.embedder.Embed(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("embedding query: %w", err)
	}

	// Step 2: search for similar documents
	docs, err := r.store.SearchSimilar(ctx, embedding, r.topK)
	if err != nil {
		return nil, fmt.Errorf("searching similar documents: %w", err)
	}

	// Step 3: translate to retriever's output type
	results := make([]RetrievedDoc, len(docs))
	for i, doc := range docs {
		results[i] = RetrievedDoc{
			Title:    doc.Title,
			Content:  doc.Content,
			Category: doc.Category,
		}
	}

	return results, nil
}