package handler

import (
	"encoding/json"
	"net/http"

	"github.com/drldavis/chat-news/connection"
)

type DebugHandler struct {
	contentExtractor *connection.ContentExtractor
}

func NewDebugHandler(contentExtractor *connection.ContentExtractor) *DebugHandler {
	return &DebugHandler{
		contentExtractor: contentExtractor,
	}
}

// DebugContentExtraction handles GET /debug/extract?url=...
func (h *DebugHandler) DebugContentExtraction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	url := r.URL.Query().Get("url")
	if url == "" {
		http.Error(w, "Missing 'url' query parameter", http.StatusBadRequest)
		return
	}

	// Extract content using the regular method
	content, err := h.contentExtractor.ExtractArticleContent(url)
	
	// Create debug response
	response := map[string]interface{}{
		"url":                        url,
		"extraction_error":           nil,
		"final_content":              content,
		"final_content_length":       len(content),
		"validation_passed":          content != "",
		"note":                       "Check server logs with DEBUG level for detailed extraction info. Empty content means validation failed.",
	}

	if err != nil {
		response["extraction_error"] = err.Error()
	}

	// Add content preview for easy viewing
	if len(content) > 0 {
		preview := content
		if len(content) > 500 {
			preview = content[:500] + "..."
		}
		response["content_preview"] = preview
	} else {
		response["content_preview"] = ""
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// SetupRoutes configures the debug routes
func (h *DebugHandler) SetupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/debug/extract", h.DebugContentExtraction)
}