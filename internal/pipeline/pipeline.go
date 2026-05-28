package pipeline

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jcasmer/rag-pipeline/internal/retriever"
)

// Retriever is the interface the pipeline depends on
type Retriever interface {
	Retrieve(ctx context.Context, query string) ([]retriever.RetrievedDoc, error)
}

// Generator is the interface the pipeline depends on
type Generator interface {
	Answer(ctx context.Context, query string, docs []retriever.RetrievedDoc) (string, error)
}

// Pipeline orchestrates the RAG flow: retrieve → generate
type Pipeline struct {
	retriever Retriever
	generator Generator
}

// New creates a new Pipeline
func New(retriever Retriever, generator Generator) *Pipeline {
	return &Pipeline{
		retriever: retriever,
		generator: generator,
	}
}

// Run executes the full RAG pipeline for a given query
func (p *Pipeline) Run(ctx context.Context, query string) (string, error) {
	slog.Info("pipeline started", "query_length", len(query))

	// Step 1: retrieve relevant documents
	docs, err := p.retriever.Retrieve(ctx, query)
	if err != nil {
		return "", fmt.Errorf("retrieval step: %w", err)
	}

	slog.Info("retrieval complete", "docs_found", len(docs))

	if len(docs) == 0 {
		return "I could not find any relevant information for your query.", nil
	}

	// Step 2: generate answer with context
	answer, err := p.generator.Answer(ctx, query, docs)
	if err != nil {
		return "", fmt.Errorf("generation step: %w", err)
	}

	slog.Info("generation complete", "answer_length", len(answer))

	return answer, nil
}