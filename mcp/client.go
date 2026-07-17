package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Client is an HTTP client for the Engram API.
type Client struct {
	baseURL       string
	apiKey        string
	agentID       string
	defaultAnchor string
	http          *http.Client
}

// NewClient creates an Engram API client.
// agentID is the default agent used when the caller does not supply one.
func NewClient(baseURL, apiKey, agentID string) *Client {
	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		agentID: agentID,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

// NewClientWithHTTP is like NewClient but uses the supplied *http.Client. The
// embedded MCP endpoint passes a client backed by an in-process transport so
// tool calls reuse the REST stack without a network hop. A nil hc falls back to
// the default client.
func NewClientWithHTTP(baseURL, apiKey, agentID string, hc *http.Client) *Client {
	c := NewClient(baseURL, apiKey, agentID)
	if hc != nil {
		c.http = hc
	}
	return c
}

func (c *Client) AgentID() string { return c.agentID }

// SetDefaultAnchor binds this client to a subject so any tool call that omits an
// anchor is scoped to that subject. Used for a per-connection default subject
// (the ?subject= param on the hosted /mcp URL), so a client that never passes an
// anchor still writes/reads per-subject instead of into the agent's general memory.
func (c *Client) SetDefaultAnchor(anchor string) { c.defaultAnchor = anchor }

// ResolveAnchor returns the supplied anchor, or the connection's default subject
// when the caller omitted one.
func (c *Client) ResolveAnchor(anchor string) string {
	if anchor == "" {
		return c.defaultAnchor
	}
	return anchor
}

// MemoryResult is returned by Remember.
type MemoryResult struct {
	ID               string  `json:"id"`
	Content          string  `json:"content"`
	Type             string  `json:"type"`
	Confidence       float64 `json:"confidence"`
	Currency         float64 `json:"currency"`
	Tier             string  `json:"tier"`
	TierReason       string  `json:"tier_reason"`
	Reinforced       bool    `json:"reinforced"`
	Quarantined      bool    `json:"quarantined"`
	QuarantineReason string  `json:"quarantine_reason"`
}

// RecallMemory is a single memory in a recall result.
type RecallMemory struct {
	ID         string  `json:"id"`
	Content    string  `json:"content"`
	Type       string  `json:"type"`
	Confidence float64 `json:"confidence"`
	Currency   float64 `json:"currency"`
	Stale      bool    `json:"stale"`
	Score      float64 `json:"score"`
	Source     string  `json:"source"`
}

// AgentResult is returned by ListAgents.
type AgentResult struct {
	ID         string `json:"id"`
	ExternalID string `json:"external_id"`
	Name       string `json:"name"`
	CreatedAt  string `json:"created_at"`
}

// Remember stores a memory in Engram. confidence=0 lets the server assign the
// default. anchor is the caller's own id for who/what the memory is about; when
// set, the trace is bound to that anchor (which must already exist).
func (c *Client) Remember(ctx context.Context, agentID, content, memType, source, anchor, session string, confidence float32, quarantine bool) (*MemoryResult, error) {
	if agentID == "" {
		agentID = c.agentID
	}
	anchor = c.ResolveAnchor(anchor)
	body := map[string]interface{}{
		"agent_id": agentID,
		"content":  content,
		"source":   source,
	}
	if quarantine {
		body["quarantine"] = true
	}
	// `source` carries the belief's origin (user/agent/inferred/tool); send it as
	// provenance too so the server records it and derives the initial confidence.
	if source != "" {
		body["provenance"] = source
	}
	if memType != "" {
		body["type"] = memType
	}
	if confidence > 0 {
		body["confidence"] = confidence
	}
	if anchor != "" {
		body["anchor_external_id"] = anchor
	}
	if session != "" {
		body["session_id"] = session
	}

	var result MemoryResult
	if err := c.post(ctx, "/v1/memories", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Recall retrieves memories matching a query. anchor (the caller's own id for a
// subject) restricts recall to traces about that anchor.
func (c *Client) Recall(ctx context.Context, agentID, query string, topK int, graphWeight float64, anchor, session string) ([]RecallMemory, error) {
	if agentID == "" {
		agentID = c.agentID
	}
	anchor = c.ResolveAnchor(anchor)
	if topK <= 0 {
		topK = 10
	}

	params := url.Values{}
	params.Set("agent_id", agentID)
	params.Set("query", query)
	params.Set("top_k", strconv.Itoa(topK))
	if graphWeight > 0 {
		params.Set("graph_weight", strconv.FormatFloat(graphWeight, 'f', 2, 64))
	}
	if anchor != "" {
		params.Set("anchor_external_id", anchor)
	}
	if session != "" {
		params.Set("session_id", session)
	}

	var resp struct {
		Memories []RecallMemory `json:"memories"`
		Results  []RecallMemory `json:"results"`
	}
	if err := c.get(ctx, "/v1/memories/recall?"+params.Encode(), &resp); err != nil {
		return nil, err
	}
	if resp.Memories != nil {
		return resp.Memories, nil
	}
	return resp.Results, nil
}

// Forget deletes a memory by ID.
func (c *Client) Forget(ctx context.Context, memoryID string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.baseURL+"/v1/memories/"+memoryID, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("engram API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusOK {
		return nil
	}
	body, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("engram API: status %d: %s", resp.StatusCode, body)
}

// ListAgents returns the agents for the authenticated tenant.
func (c *Client) ListAgents(ctx context.Context) ([]AgentResult, error) {
	var resp struct {
		Agents []AgentResult `json:"agents"`
	}
	if err := c.get(ctx, "/v1/agents", &resp); err != nil {
		return nil, err
	}
	return resp.Agents, nil
}

// GetHotMemories returns the hot-tier memories for an agent.
func (c *Client) GetHotMemories(ctx context.Context, agentID string, limit int) ([]RecallMemory, error) {
	if agentID == "" {
		agentID = c.agentID
	}
	if limit <= 0 {
		limit = 10
	}
	params := url.Values{}
	params.Set("limit", strconv.Itoa(limit))

	var resp struct {
		Memories []RecallMemory `json:"memories"`
	}
	path := fmt.Sprintf("/v1/agents/%s/hot-memories?%s", agentID, params.Encode())
	if err := c.get(ctx, path, &resp); err != nil {
		return nil, err
	}
	return resp.Memories, nil
}

// ResolveAgent returns the given agent id or the client default if empty.
func (c *Client) ResolveAgent(agentID string) string {
	if agentID == "" {
		return c.agentID
	}
	return agentID
}

// GetRaw performs a GET and returns the raw JSON body. Used by the broader tool
// surface where a typed struct adds no value over passing the structured result
// straight back to the model.
func (c *Client) GetRaw(ctx context.Context, path string) (json.RawMessage, error) {
	return c.doRaw(ctx, http.MethodGet, path, nil)
}

// PostRaw performs a POST with a JSON body and returns the raw JSON response.
func (c *Client) PostRaw(ctx context.Context, path string, body interface{}) (json.RawMessage, error) {
	return c.doRaw(ctx, http.MethodPost, path, body)
}

// DeleteRaw performs a DELETE and returns the raw JSON response (if any).
func (c *Client) DeleteRaw(ctx context.Context, path string) (json.RawMessage, error) {
	return c.doRaw(ctx, http.MethodDelete, path, nil)
}

func (c *Client) doRaw(ctx context.Context, method, path string, body interface{}) (json.RawMessage, error) {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("engram API: %w", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("engram API: status %d: %s", resp.StatusCode, respBody)
	}
	if len(bytes.TrimSpace(respBody)) == 0 {
		return json.RawMessage(`{"ok":true}`), nil
	}
	return json.RawMessage(respBody), nil
}

func (c *Client) post(ctx context.Context, path string, body interface{}, result interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("engram API: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("engram API: status %d: %s", resp.StatusCode, respBody)
	}
	return json.Unmarshal(respBody, result)
}

func (c *Client) get(ctx context.Context, path string, result interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("engram API: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("engram API: status %d: %s", resp.StatusCode, body)
	}
	return json.Unmarshal(body, result)
}
