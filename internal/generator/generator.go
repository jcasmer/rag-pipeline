package generator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jcasmer/rag-pipeline/internal/retriever"
)

const (
	apiURL     = "https://api.anthropic.com/v1/messages"
	apiVersion = "2023-06-01"
	model      = "claude-haiku-4-5-20251001"
	maxTokens  = 1024
)

const systemPrompt = `You are a helpful support assistant.
Answer the user's question using ONLY the context provided below.
If the context does not contain enough information to answer the question, say so clearly.
Do not make up information that is not in the context.
Be concise and direct.`

// Generator builds prompts and generates answers using retrieved context
type Generator struct {
	apiKey     string
	httpClient *http.Client
}

// New creates a new Generator
func New(apiKey string) *Generator {
	return &Generator{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Answer generates a response for the query using the retrieved documents as context
func (g *Generator) Answer(ctx context.Context, query string, docs []retriever.RetrievedDoc) (string, error) {
	if len(docs) == 0 {
		return "", fmt.Errorf("no documents provided for context")
	}

	prompt := buildPrompt(query, docs)

	answer, err := g.complete(ctx, prompt)
	if err != nil {
		return "", fmt.Errorf("generating answer: %w", err)
	}

	return answer, nil
}

// buildPrompt constructs the full prompt with retrieved context
func buildPrompt(query string, docs []retriever.RetrievedDoc) string {
	var sb strings.Builder

	sb.WriteString("Context:\n")
	sb.WriteString("---\n")

	for i, doc := range docs {
		sb.WriteString(fmt.Sprintf("[%d] %s\n", i+1, doc.Title))
		sb.WriteString(doc.Content)
		sb.WriteString("\n---\n")
	}

	sb.WriteString(fmt.Sprintf("\nQuestion: %s", query))

	return sb.String()
}

// --- Anthropic API shapes ---

type apiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type apiRequest struct {
	Model     string       `json:"model"`
	MaxTokens int          `json:"max_tokens"`
	System    string       `json:"system,omitempty"`
	Messages  []apiMessage `json:"messages"`
}

type apiContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type apiResponse struct {
	Content []apiContent `json:"content"`
	Error   *apiError    `json:"error,omitempty"`
}

type apiError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// complete sends a completion request to the Anthropic API
func (g *Generator) complete(ctx context.Context, prompt string) (string, error) {
	body := apiRequest{
		Model:     model,
		MaxTokens: maxTokens,
		System:    systemPrompt,
		Messages: []apiMessage{
			{Role: "user", Content: prompt},
		},
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("marshaling request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiURL, bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", g.apiKey)
	req.Header.Set("anthropic-version", apiVersion)

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return "", fmt.Errorf("decoding response: %w", err)
	}

	if apiResp.Error != nil {
		return "", fmt.Errorf("anthropic api error [%s]: %s", apiResp.Error.Type, apiResp.Error.Message)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	if len(apiResp.Content) == 0 {
		return "", fmt.Errorf("empty response from api")
	}

	return apiResp.Content[0].Text, nil
}