package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// Pipeline is the interface the handler depends on
type Pipeline interface {
	Run(ctx context.Context, query string) (string, error)
}

// Handler handles incoming query requests
type Handler struct {
	pipeline Pipeline
}

// New creates a new Handler
func New(pipeline Pipeline) *Handler {
	return &Handler{pipeline: pipeline}
}

// queryRequest is the expected JSON body
type queryRequest struct {
	Query string `json:"query"`
}

// queryResponse is the JSON response shape
type queryResponse struct {
	Query      string `json:"query"`
	Answer     string `json:"answer"`
	RequestID  string `json:"request_id"`
	DurationMs int64  `json:"duration_ms"`
}

// errorResponse is the standard error envelope
type errorResponse struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}

// Query handles a RAG query request
func (h *Handler) Query(w http.ResponseWriter, r *http.Request) {
	requestID := fmt.Sprintf("req-%d", time.Now().UnixNano())
	start := time.Now()

	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only POST is accepted", requestID)
		return
	}

	var req queryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON", requestID)
		return
	}
	defer r.Body.Close()

	if req.Query == "" {
		writeError(w, http.StatusBadRequest, "missing_field", "query is required", requestID)
		return
	}

	slog.Info("query received",
		"request_id", requestID,
		"query_length", len(req.Query),
	)

	answer, err := h.pipeline.Run(r.Context(), req.Query)
	if err != nil {
		slog.Error("pipeline failed",
			"request_id", requestID,
			"error", err,
		)
		writeError(w, http.StatusInternalServerError, "pipeline_error", "failed to process query", requestID)
		return
	}

	duration := time.Since(start)

	slog.Info("query completed",
		"request_id", requestID,
		"duration_ms", duration.Milliseconds(),
	)

	writeJSON(w, http.StatusOK, queryResponse{
		Query:      req.Query,
		Answer:     answer,
		RequestID:  requestID,
		DurationMs: duration.Milliseconds(),
	})
}

// writeJSON serializes v as JSON and writes it to w
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("failed to write response", "error", err)
	}
}

// writeError writes a standard error envelope
func writeError(w http.ResponseWriter, status int, code, message, requestID string) {
	writeJSON(w, status, errorResponse{
		Code:      code,
		Message:   message,
		RequestID: requestID,
	})
}