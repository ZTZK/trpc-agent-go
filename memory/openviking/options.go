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
	"net/http"
	"time"
)

// ServiceOpts holds the configuration options for the OpenViking memory service.
type ServiceOpts struct {
	// Endpoint is the OpenViking server endpoint URL.
	Endpoint string

	// APIKey is the API key for authentication.
	APIKey string

	// Timeout is the HTTP request timeout.
	Timeout time.Duration

	// HTTPClient is a custom HTTP client.
	HTTPClient *http.Client

	// UseSession determines whether to use session-based storage for memories.
	// If true, memories are stored as session messages.
	// If false, memories are stored as resources.
	UseSession bool

	// AutoCommit determines whether to automatically commit sessions after adding memories.
	AutoCommit bool

	// DefaultTokenBudget is the default token budget for session context retrieval.
	DefaultTokenBudget int

	// MaxRetrieveDepth is the maximum depth for hierarchical retrieval.
	MaxRetrieveDepth int

	// MaxRetrieveResults is the maximum number of results to return from retrieval.
	MaxRetrieveResults int
}

// DefaultServiceOpts returns the default service options.
func DefaultServiceOpts() ServiceOpts {
	return ServiceOpts{
		Endpoint:           "http://localhost:8080",
		Timeout:            30 * time.Second,
		UseSession:         false,
		AutoCommit:         false,
		DefaultTokenBudget: 128000,
		MaxRetrieveDepth:   3,
		MaxRetrieveResults: 10,
	}
}

// ServiceOption is a function that configures ServiceOpts.
type ServiceOption func(*ServiceOpts)

// WithEndpoint sets the OpenViking server endpoint.
func WithEndpoint(endpoint string) ServiceOption {
	return func(o *ServiceOpts) {
		o.Endpoint = endpoint
	}
}

// WithAPIKey sets the API key for authentication.
func WithAPIKey(apiKey string) ServiceOption {
	return func(o *ServiceOpts) {
		o.APIKey = apiKey
	}
}

// WithTimeout sets the HTTP request timeout.
func WithTimeout(timeout time.Duration) ServiceOption {
	return func(o *ServiceOpts) {
		o.Timeout = timeout
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(client *http.Client) ServiceOption {
	return func(o *ServiceOpts) {
		o.HTTPClient = client
	}
}

// WithUseSession determines whether to use session-based storage.
func WithUseSession(useSession bool) ServiceOption {
	return func(o *ServiceOpts) {
		o.UseSession = useSession
	}
}

// WithAutoCommit determines whether to automatically commit sessions.
func WithAutoCommit(autoCommit bool) ServiceOption {
	return func(o *ServiceOpts) {
		o.AutoCommit = autoCommit
	}
}

// WithDefaultTokenBudget sets the default token budget for context retrieval.
func WithDefaultTokenBudget(budget int) ServiceOption {
	return func(o *ServiceOpts) {
		o.DefaultTokenBudget = budget
	}
}

// WithMaxRetrieveDepth sets the maximum depth for hierarchical retrieval.
func WithMaxRetrieveDepth(depth int) ServiceOption {
	return func(o *ServiceOpts) {
		o.MaxRetrieveDepth = depth
	}
}

// WithMaxRetrieveResults sets the maximum number of retrieval results.
func WithMaxRetrieveResults(limit int) ServiceOption {
	return func(o *ServiceOpts) {
		o.MaxRetrieveResults = limit
	}
}
