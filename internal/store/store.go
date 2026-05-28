package store

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

// Document represents a stored document with its embedding
type Document struct {
	ID        int64   `db:"id"`
	Title     string  `db:"title"`
	Content   string  `db:"content"`
	Category  string  `db:"category"`
	Embedding []float64
}

// Store handles all database operations
type Store struct {
	db *sqlx.DB
}

// New creates a new Store and verifies the connection
func New(databaseURL string) (*Store, error) {
	db, err := sqlx.Connect("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connecting to database: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	return &Store{db: db}, nil
}

// Close closes the database connection pool
func (s *Store) Close() error {
	return s.db.Close()
}

// InsertDocument stores a document with its embedding
func (s *Store) InsertDocument(ctx context.Context, doc Document) error {
	embedding := float64SliceToString(doc.Embedding)

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO documents (title, content, category, embedding)
		VALUES ($1, $2, $3, $4::vector)
	`, doc.Title, doc.Content, doc.Category, embedding)
	if err != nil {
		return fmt.Errorf("inserting document: %w", err)
	}

	return nil
}

// SearchSimilar finds the top k documents most similar to the query embedding
func (s *Store) SearchSimilar(ctx context.Context, embedding []float64, k int) ([]Document, error) {
	embeddingStr := float64SliceToString(embedding)

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, title, content, category
		FROM documents
		ORDER BY embedding <=> $1::vector
		LIMIT $2
	`, embeddingStr, k)
	if err != nil {
		return nil, fmt.Errorf("searching similar documents: %w", err)
	}
	defer rows.Close()

	var docs []Document
	for rows.Next() {
		var doc Document
		if err := rows.Scan(&doc.ID, &doc.Title, &doc.Content, &doc.Category); err != nil {
			return nil, fmt.Errorf("scanning document: %w", err)
		}
		docs = append(docs, doc)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating documents: %w", err)
	}

	return docs, nil
}

// float64SliceToString converts a float64 slice to PostgreSQL vector format
// e.g. [0.1, 0.2, 0.3] → "[0.1,0.2,0.3]"
func float64SliceToString(v []float64) string {
	if len(v) == 0 {
		return "[]"
	}

	result := "["
	for i, f := range v {
		if i > 0 {
			result += ","
		}
		result += fmt.Sprintf("%f", f)
	}
	result += "]"

	return result
}