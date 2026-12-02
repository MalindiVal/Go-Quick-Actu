package ia

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// Defaults for the local model served by Ollama. Both can be overridden
// with OLLAMA_HOST and OLLAMA_MODEL.
const (
	defaultOllamaHost  = "http://localhost:11434"
	defaultOllamaModel = "qwen3.5:4b"
	// ollamaContextSize is large enough for a synthesis prompt over 20
	// articles; Ollama's own default window would truncate it silently.
	ollamaContextSize = 16384
)

func ollamaHost() string {
	if h := strings.TrimSpace(os.Getenv("OLLAMA_HOST")); h != "" {
		if !strings.HasPrefix(h, "http://") && !strings.HasPrefix(h, "https://") {
			h = "http://" + h
		}
		return strings.TrimRight(h, "/")
	}
	return defaultOllamaHost
}

func ollamaModel() string {
	if m := strings.TrimSpace(os.Getenv("OLLAMA_MODEL")); m != "" {
		return m
	}
	return defaultOllamaModel
}

type ollamaChatRequest struct {
	Model    string          `json:"model"`
	Messages []ollamaMessage `json:"messages"`
	Stream   bool            `json:"stream"`
	Format   string          `json:"format,omitempty"`
	Think    bool            `json:"think"`
	Options  map[string]any  `json:"options,omitempty"`
}

type ollamaMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ollamaChatResponse struct {
	Message    ollamaMessage `json:"message"`
	DoneReason string        `json:"done_reason"`
	Error      string        `json:"error"`
}

// askOllama sends prompt to the local model served by Ollama and returns
// its raw text response. It forces JSON output (every prompt in this
// package expects JSON) and turns thinking off, which keeps a small local
// model fast without hurting these extraction/summary tasks much.
func askOllama(ctx context.Context, prompt string, maxTokens int64) (string, error) {
	body, err := json.Marshal(ollamaChatRequest{
		Model:    ollamaModel(),
		Messages: []ollamaMessage{{Role: "user", Content: prompt}},
		Stream:   false,
		Format:   "json",
		Think:    false,
		Options: map[string]any{
			"temperature": 0.2,
			"num_predict": maxTokens,
			"num_ctx":     ollamaContextSize,
		},
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ollamaHost()+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("ollama: %w", err)
	}
	defer resp.Body.Close()

	var parsed ollamaChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", fmt.Errorf("ollama: decoding response (HTTP %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ollama: HTTP %d: %s", resp.StatusCode, parsed.Error)
	}
	if parsed.DoneReason == "length" {
		return "", fmt.Errorf("ollama: response truncated (num_predict=%d)", maxTokens)
	}

	return parsed.Message.Content, nil
}
