//
// Tencent is pleased to support the open source community by making trpc-agent-go available.
//
// Copyright (C) 2025 Tencent.  All rights reserved.
//
// trpc-agent-go is licensed under the Apache License Version 2.0.
//
//

// Package openviking provides OpenViking integration for trpc-agent-go memory system.
package openviking

import (
	"time"
)

// Session represents an OpenViking session.
type Session struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Messages  []Message `json:"messages,omitempty"`
}

// Message represents a message in an OpenViking session.
type Message struct {
	ID        string    `json:"id,omitempty"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

// Resource represents a resource stored in OpenViking.
type Resource struct {
	ID        string         `json:"id,omitempty"`
	Path      string         `json:"path"`
	Content   string         `json:"content,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	CreatedAt time.Time      `json:"created_at,omitempty"`
	UpdatedAt time.Time      `json:"updated_at,omitempty"`
}

// RetrieveRequest represents a retrieval request.
type RetrieveRequest struct {
	Query        string   `json:"query"`
	ContextTypes []string `json:"context_types,omitempty"`
	MaxDepth     int      `json:"max_depth,omitempty"`
	Limit        int      `json:"limit,omitempty"`
}

// RetrieveResult represents a retrieval result.
type RetrieveResult struct {
	Items []RetrieveItem `json:"items"`
}

// RetrieveItem represents a single retrieval result item.
type RetrieveItem struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`
	Content  string         `json:"content"`
	Score    float64        `json:"score"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

// CreateSessionRequest represents a request to create a session.
type CreateSessionRequest struct {
	SessionID string `json:"session_id,omitempty"`
}

// CreateSessionResponse represents the response from creating a session.
type CreateSessionResponse struct {
	Session Session `json:"session"`
}

// AddMessageRequest represents a request to add a message.
type AddMessageRequest struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// AddMessageResponse represents the response from adding a message.
type AddMessageResponse struct {
	Message Message `json:"message"`
}

// GetSessionContextRequest represents a request to get session context.
type GetSessionContextRequest struct {
	TokenBudget int `json:"token_budget,omitempty"`
}

// GetSessionContextResponse represents the response with session context.
type GetSessionContextResponse struct {
	Context Context `json:"context"`
}

// Context represents the assembled context from a session.
type Context struct {
	Messages []Message `json:"messages"`
	Tokens   int       `json:"tokens"`
}

// AddResourceRequest represents a request to add a resource.
type AddResourceRequest struct {
	Path     string         `json:"path"`
	Content  string         `json:"content,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

// AddResourceResponse represents the response from adding a resource.
type AddResourceResponse struct {
	Resource Resource `json:"resource"`
}

// ErrorResponse represents an error response from the API.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}
