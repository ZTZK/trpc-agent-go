//
// Tencent is pleased to support the open source community by making trpc-agent-go available.
//
// Copyright (C) 2025 Tencent.  All rights reserved.
//
// trpc-agent-go is licensed under the Apache License Version 2.0.
//
//

package openviking

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client is the HTTP client for communicating with OpenViking server.
type Client struct {
	endpoint   string
	apiKey     string
	httpClient *http.Client
}

// ClientOption is a function that configures a Client.
type ClientOption func(*Client)

// NewClient creates a new OpenViking HTTP client.
func NewClient(endpoint string, opts ...ClientOption) *Client {
	c := &Client{
		endpoint: endpoint,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// WithAPIKey sets the API key for authentication.
func WithAPIKey(apiKey string) ClientOption {
	return func(c *Client) {
		c.apiKey = apiKey
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// doRequest performs an HTTP request and returns the response body.
func (c *Client) doRequest(ctx context.Context, method, path string, body any) ([]byte, error) {
	url := c.endpoint + path

	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		var errResp ErrorResponse
		if err := json.Unmarshal(respBody, &errResp); err != nil {
			return nil, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(respBody))
		}
		return nil, fmt.Errorf("request failed with status %d: %s - %s", resp.StatusCode, errResp.Error, errResp.Message)
	}

	return respBody, nil
}

// CreateSession creates a new session in OpenViking.
func (c *Client) CreateSession(ctx context.Context, sessionID string) (*Session, error) {
	req := CreateSessionRequest{
		SessionID: sessionID,
	}

	respBody, err := c.doRequest(ctx, http.MethodPost, "/sessions", req)
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	var resp CreateSessionResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &resp.Session, nil
}

// GetSession retrieves a session by ID.
func (c *Client) GetSession(ctx context.Context, sessionID string) (*Session, error) {
	respBody, err := c.doRequest(ctx, http.MethodGet, "/sessions/"+sessionID, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	var session Session
	if err := json.Unmarshal(respBody, &session); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &session, nil
}

// AddMessage adds a message to a session.
func (c *Client) AddMessage(ctx context.Context, sessionID, role, content string) (*Message, error) {
	req := AddMessageRequest{
		Role:    role,
		Content: content,
	}

	respBody, err := c.doRequest(ctx, http.MethodPost, "/sessions/"+sessionID+"/messages", req)
	if err != nil {
		return nil, fmt.Errorf("failed to add message: %w", err)
	}

	var resp AddMessageResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &resp.Message, nil
}

// CommitSession commits a session, triggering memory extraction and archival.
func (c *Client) CommitSession(ctx context.Context, sessionID string) error {
	_, err := c.doRequest(ctx, http.MethodPost, "/sessions/"+sessionID+"/commit", nil)
	if err != nil {
		return fmt.Errorf("failed to commit session: %w", err)
	}

	return nil
}

// GetSessionContext retrieves the assembled context from a session.
func (c *Client) GetSessionContext(ctx context.Context, sessionID string, tokenBudget int) (*Context, error) {
	req := GetSessionContextRequest{
		TokenBudget: tokenBudget,
	}

	respBody, err := c.doRequest(ctx, http.MethodPost, "/sessions/"+sessionID+"/context", req)
	if err != nil {
		return nil, fmt.Errorf("failed to get session context: %w", err)
	}

	var resp GetSessionContextResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &resp.Context, nil
}

// AddResource adds a resource to OpenViking.
func (c *Client) AddResource(ctx context.Context, path, content string, metadata map[string]any) (*Resource, error) {
	req := AddResourceRequest{
		Path:     path,
		Content:  content,
		Metadata: metadata,
	}

	respBody, err := c.doRequest(ctx, http.MethodPost, "/resources", req)
	if err != nil {
		return nil, fmt.Errorf("failed to add resource: %w", err)
	}

	var resp AddResourceResponse
	if err := json.Unmarshal(respBody, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &resp.Resource, nil
}

// GetResource retrieves a resource by path.
func (c *Client) GetResource(ctx context.Context, path string) (*Resource, error) {
	respBody, err := c.doRequest(ctx, http.MethodGet, "/resources?path="+path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get resource: %w", err)
	}

	var resource Resource
	if err := json.Unmarshal(respBody, &resource); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &resource, nil
}

// DeleteResource deletes a resource by path.
func (c *Client) DeleteResource(ctx context.Context, path string) error {
	_, err := c.doRequest(ctx, http.MethodDelete, "/resources?path="+path, nil)
	if err != nil {
		return fmt.Errorf("failed to delete resource: %w", err)
	}

	return nil
}

// Retrieve performs a retrieval query against OpenViking.
func (c *Client) Retrieve(ctx context.Context, query string, contextTypes []string, maxDepth, limit int) (*RetrieveResult, error) {
	req := RetrieveRequest{
		Query:        query,
		ContextTypes: contextTypes,
		MaxDepth:     maxDepth,
		Limit:        limit,
	}

	respBody, err := c.doRequest(ctx, http.MethodPost, "/retrieve", req)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve: %w", err)
	}

	var result RetrieveResult
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// DeleteSession deletes a session by ID.
func (c *Client) DeleteSession(ctx context.Context, sessionID string) error {
	_, err := c.doRequest(ctx, http.MethodDelete, "/sessions/"+sessionID, nil)
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}

	return nil
}
