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
	"context"
	"fmt"
	"sync"
	"time"

	"trpc.group/trpc-go/trpc-agent-go/memory"
	memorytool "trpc.group/trpc-go/trpc-agent-go/memory/tool"
	"trpc.group/trpc-go/trpc-agent-go/tool"
)

// Service implements memory.Service using OpenViking as the backend.
type Service struct {
	client *Client
	opts   ServiceOpts

	// Cache for tools
	toolsOnce sync.Once
	tools     []tool.Tool
}

// NewService creates a new OpenViking memory service.
func NewService(opts ...ServiceOption) (*Service, error) {
	optsConfig := DefaultServiceOpts()
	for _, opt := range opts {
		opt(&optsConfig)
	}

	clientOpts := []ClientOption{
		WithAPIKey(optsConfig.APIKey),
	}

	if optsConfig.HTTPClient != nil {
		clientOpts = append(clientOpts, WithHTTPClient(optsConfig.HTTPClient))
	}

	client := NewClient(optsConfig.Endpoint, clientOpts...)

	return &Service{
		client: client,
		opts:   optsConfig,
	}, nil
}

// AddMemory stores a memory in OpenViking.
func (s *Service) AddMemory(ctx context.Context, userKey memory.UserKey, memoryStr string,
	topics []string, opts ...memory.AddOption) error {

	config := memory.AddOpts{
		Metadata: make(map[string]any),
	}
	for _, opt := range opts {
		opt(&config)
	}

	entry := &memory.Entry{
		ID:      generateID(),
		AppName: userKey.AppName,
		UserID:  userKey.UserID,
		Memory: &memory.Memory{
			Memory:   memoryStr,
			Topics:   topics,
			Metadata: config.Metadata,
		},
		CreatedAt: time.Now(),
	}

	if s.opts.UseSession {
		// Store as session message
		sessionID := UserKeyToSessionID(userKey)

		// Ensure session exists
		_, err := s.client.GetSession(ctx, sessionID)
		if err != nil {
			// Session doesn't exist, create it
			_, err = s.client.CreateSession(ctx, sessionID)
			if err != nil {
				return fmt.Errorf("failed to create session: %w", err)
			}
		}

		_, err = s.client.AddMessage(ctx, sessionID, "assistant", memoryStr)
		if err != nil {
			return fmt.Errorf("failed to add message to session: %w", err)
		}

		// Auto-commit if enabled
		if s.opts.AutoCommit {
			if err := s.client.CommitSession(ctx, sessionID); err != nil {
				return fmt.Errorf("failed to commit session: %w", err)
			}
		}
	} else {
		// Store as resource
		resource := EntryToResource(entry)
		_, err := s.client.AddResource(ctx, resource.Path, resource.Content, resource.Metadata)
		if err != nil {
			return fmt.Errorf("failed to add resource: %w", err)
		}
	}

	return nil
}

// UpdateMemory updates an existing memory in OpenViking.
func (s *Service) UpdateMemory(ctx context.Context, memoryKey memory.Key, memoryStr string,
	topics []string, opts ...memory.UpdateOption) error {

	config := memory.UpdateOpts{
		Metadata: make(map[string]any),
	}
	for _, opt := range opts {
		opt(&config)
	}

	// In OpenViking, we delete the old resource and create a new one
	// First, try to find and delete the existing memory
	path := fmt.Sprintf("/memories/%s/%s/%s", memoryKey.AppName, memoryKey.UserID, memoryKey.ID)
	_ = s.client.DeleteResource(ctx, path) // Ignore error if resource doesn't exist

	// Create updated entry
	entry := &memory.Entry{
		ID:      memoryKey.ID,
		AppName: memoryKey.AppName,
		UserID:  memoryKey.UserID,
		Memory: &memory.Memory{
			Memory:   memoryStr,
			Topics:   topics,
			Metadata: config.Metadata,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Add as new resource
	resource := EntryToResource(entry)
	_, err := s.client.AddResource(ctx, resource.Path, resource.Content, resource.Metadata)
	if err != nil {
		return fmt.Errorf("failed to update resource: %w", err)
	}

	return nil
}

// DeleteMemory deletes a memory from OpenViking.
func (s *Service) DeleteMemory(ctx context.Context, memoryKey memory.Key) error {
	path := fmt.Sprintf("/memories/%s/%s/%s", memoryKey.AppName, memoryKey.UserID, memoryKey.ID)
	err := s.client.DeleteResource(ctx, path)
	if err != nil {
		return fmt.Errorf("failed to delete memory: %w", err)
	}
	return nil
}

// ClearMemory clears all memories for a user.
func (s *Service) ClearMemory(ctx context.Context, userKey memory.UserKey, reason string) error {
	if s.opts.UseSession {
		// Delete the entire session
		sessionID := UserKeyToSessionID(userKey)
		err := s.client.DeleteSession(ctx, sessionID)
		if err != nil {
			return fmt.Errorf("failed to clear session: %w", err)
		}
	}

	// For resources, we would need to list and delete them
	// This is a simplified implementation - in production, you'd want to
	// use OpenViking's batch delete or list API
	return nil
}

// SearchMemories searches for memories in OpenViking.
func (s *Service) SearchMemories(ctx context.Context, userKey memory.UserKey,
	query string, opts ...memory.SearchOption) ([]*memory.Entry, error) {

	config := memory.SearchOpts{
		Limit: s.opts.MaxRetrieveResults,
	}
	for _, opt := range opts {
		opt(&config)
	}

	// Use OpenViking's retrieval API
	contextTypes := []string{"memory", "resource"}
	result, err := s.client.Retrieve(ctx, query, contextTypes, s.opts.MaxRetrieveDepth, config.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve memories: %w", err)
	}

	// Convert results to memory entries
	entries := make([]*memory.Entry, 0, len(result.Items))
	for _, item := range result.Items {
		entry := RetrieveItemToEntry(item)
		// Filter by user if specified
		if userKey.AppName != "" && entry.AppName != userKey.AppName {
			continue
		}
		if userKey.UserID != "" && entry.UserID != userKey.UserID {
			continue
		}
		entries = append(entries, entry)
	}

	return entries, nil
}

// ReadMemory reads a single memory from OpenViking.
func (s *Service) ReadMemory(ctx context.Context, memoryKey memory.Key) (*memory.Entry, error) {
	path := fmt.Sprintf("/memories/%s/%s/%s", memoryKey.AppName, memoryKey.UserID, memoryKey.ID)
	resource, err := s.client.GetResource(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("failed to read memory: %w", err)
	}

	return ResourceToEntry(*resource), nil
}

// Tools returns the memory tools for use by agents.
func (s *Service) Tools() []tool.Tool {
	s.toolsOnce.Do(func() {
		s.tools = []tool.Tool{
			memorytool.NewAddTool(s),
			memorytool.NewSearchTool(s),
			memorytool.NewLoadTool(s),
		}
	})
	return s.tools
}

// generateID generates a unique ID for memory entries.
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// Ensure Service implements memory.Service interface.
var _ memory.Service = (*Service)(nil)
