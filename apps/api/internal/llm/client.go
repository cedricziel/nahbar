// Package llm is a minimal client for OpenAI-compatible Chat Completions
// endpoints with function calling.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxResponseBytes = 1 << 20

type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	// Refusal is set by the server when the model declines; Content is then null.
	Refusal string `json:"refusal,omitempty"`
}

type ToolCall struct {
	ID       string   `json:"id"`
	Type     string   `json:"type"`
	Function Function `json:"function"`
}

// Function carries the tool name and its arguments as a JSON-encoded string.
type Function struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Tool describes a callable function; Parameters is a JSON Schema object.
type Tool struct {
	Name        string
	Description string
	Parameters  map[string]any
}

type Client struct {
	baseURL string
	apiKey  string
	model   string
	http    *http.Client
}

// New returns a client for baseURL (e.g. https://api.openai.com/v1). apiKey may be empty.
func New(baseURL, apiKey, model string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		model:   model,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

type toolSpec struct {
	Type     string `json:"type"`
	Function struct {
		Name        string         `json:"name"`
		Description string         `json:"description"`
		Parameters  map[string]any `json:"parameters"`
	} `json:"function"`
}

type chatRequest struct {
	Model    string     `json:"model"`
	Messages []Message  `json:"messages"`
	Tools    []toolSpec `json:"tools,omitempty"`
}

type chatResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
}

// Chat sends one completion request and returns the assistant message. Errors
// never include the response body or the API key.
func (c *Client) Chat(ctx context.Context, messages []Message, tools []Tool) (Message, error) {
	req := chatRequest{Model: c.model, Messages: messages}
	for _, t := range tools {
		var spec toolSpec
		spec.Type = "function"
		spec.Function.Name, spec.Function.Description, spec.Function.Parameters = t.Name, t.Description, t.Parameters
		req.Tools = append(req.Tools, spec)
	}
	body, err := json.Marshal(req)
	if err != nil {
		return Message{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return Message{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	resp, err := c.http.Do(httpReq)
	if err != nil {
		// Drop the url.Error wrapper so the request URL stays out of logs.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return Message{}, fmt.Errorf("llm request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return Message{}, fmt.Errorf("llm response unreadable: %w", err)
	}
	if resp.StatusCode/100 != 2 {
		return Message{}, fmt.Errorf("llm returned status %d", resp.StatusCode)
	}
	var out chatResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return Message{}, errors.New("llm returned invalid JSON")
	}
	if len(out.Choices) == 0 {
		return Message{}, errors.New("llm returned no choices")
	}
	msg := out.Choices[0].Message
	if msg.Content == "" && len(msg.ToolCalls) == 0 && msg.Refusal != "" {
		msg.Content = msg.Refusal
	}
	return msg, nil
}
