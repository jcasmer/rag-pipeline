package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const (
	apiURL     = "https://api.anthropic.com/v1/messages"
	apiVersion = "2023-06-01"
	// We use claude to generate embeddings via a trick:
	// ask it to represent the text as a semantic summary,
	// then use the OpenAI embeddings API shape via a compatible endpoint.
	// For real embeddings we use the voyage-3 model via Anthropic.
	embeddingURL = "https://api.voyageai.com/v1/embeddings"
	embeddingModel = "voyage-3"
)

// Embedder generates vector embeddings for text
type Embedder struct {
	anthropicKey string
	voyageKey    string
	httpClient   *http.Client
}

// New creates a new Embedder
func New(anthropicKey, voyageKey string) *Embedder {
	return &Embedder{
		anthropicKey: anthropicKey,
		voyageKey:    voyageKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// --- Voyage API request/response shapes ---

type embedRequest struct {
	Input []string `json:"input"`
	Model string   `json:"model"`
}

type embedData struct {
	Embedding []float64 `json:"embedding"`
	Index     int       `json:"index"`
}

type embedUsage struct {
	TotalTokens int `json:"total_tokens"`
}

type embedResponse struct {
	Data  []embedData `json:"data"`
	Usage embedUsage  `json:"usage"`
	Error *embedError `json:"error,omitempty"`
}

type embedError struct {
	Message string `json:"message"`
}

// Embed generates a vector embedding for the given text
func (e *Embedder) Embed(ctx context.Context, text string) ([]float64, error) {
	body := embedRequest{
		Input: []string{text},
		Model: embeddingModel,
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshaling embed request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, embeddingURL, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("creating embed request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.voyageKey)

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing embed request: %w", err)
	}
	defer resp.Body.Close()

	var embedResp embedResponse
	if err := json.NewDecoder(resp.Body).Decode(&embedResp); err != nil {
		return nil, fmt.Errorf("decoding embed response: %w", err)
	}

	if embedResp.Error != nil {
		return nil, fmt.Errorf("voyage api error: %s", embedResp.Error.Message)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	if len(embedResp.Data) == 0 {
		return nil, fmt.Errorf("empty embedding response")
	}

	return embedResp.Data[0].Embedding, nil
}