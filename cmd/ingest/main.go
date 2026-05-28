package main

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/jcasmer/rag-pipeline/internal/embedding"
	"github.com/jcasmer/rag-pipeline/internal/store"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Warn("no .env file found, reading from environment")
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	anthropicKey := os.Getenv("ANTHROPIC_API_KEY")
	if anthropicKey == "" {
		slog.Error("ANTHROPIC_API_KEY is required")
		os.Exit(1)
	}

	voyageKey := os.Getenv("VOYAGE_API_KEY")
	if voyageKey == "" {
		slog.Error("VOYAGE_API_KEY is required")
		os.Exit(1)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		slog.Error("DATABASE_URL is required")
		os.Exit(1)
	}

	// Build dependencies
	db, err := store.New(databaseURL)
	if err != nil {
		slog.Error("connecting to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	embedder := embedding.New(anthropicKey, voyageKey)
	ctx := context.Background()

	// Read all .md files from docs/
	entries, err := os.ReadDir("docs")
	if err != nil {
		slog.Error("reading docs directory", "error", err)
		os.Exit(1)
	}

	ingested := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		path := filepath.Join("docs", entry.Name())
		content, err := os.ReadFile(path)
		if err != nil {
			slog.Error("reading file", "file", path, "error", err)
			continue
		}

		title := strings.TrimSuffix(entry.Name(), ".md")

		slog.Info("ingesting document", "title", title)

		// Generate embedding for the document
		emb, err := embedder.Embed(ctx, string(content))
		if err != nil {
			slog.Error("embedding document", "title", title, "error", err)
			continue
		}

		// Store in database
		doc := store.Document{
			Title:     title,
			Content:   string(content),
			Category:  inferCategory(title),
			Embedding: emb,
		}

		if err := db.InsertDocument(ctx, doc); err != nil {
			slog.Error("storing document", "title", title, "error", err)
			continue
		}

		slog.Info("document ingested", "title", title)
		ingested++
	}

	slog.Info("ingestion complete", "total", ingested)
}

// inferCategory guesses the category from the filename
func inferCategory(title string) string {
	title = strings.ToLower(title)
	switch {
	case strings.Contains(title, "billing") || strings.Contains(title, "invoice") || strings.Contains(title, "payment"):
		return "billing"
	case strings.Contains(title, "api") || strings.Contains(title, "error") || strings.Contains(title, "technical"):
		return "technical"
	default:
		return "general"
	}
}