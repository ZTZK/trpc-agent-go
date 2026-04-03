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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"trpc.group/trpc-go/trpc-agent-go/memory"
)

func TestNewService(t *testing.T) {
	tests := []struct {
		name    string
		opts    []ServiceOption
		wantErr bool
	}{
		{
			name:    "default options",
			opts:    nil,
			wantErr: false,
		},
		{
			name: "with endpoint",
			opts: []ServiceOption{
				WithEndpoint("http://localhost:9090"),
			},
			wantErr: false,
		},
		{
			name: "with API key",
			opts: []ServiceOption{
				WithAPIKey("test-api-key"),
			},
			wantErr: false,
		},
		{
			name: "with multiple options",
			opts: []ServiceOption{
				WithEndpoint("http://localhost:9090"),
				WithAPIKey("test-api-key"),
				WithTimeout(60 * time.Second),
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, err := NewService(tt.opts...)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewService() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if svc == nil && !tt.wantErr {
				t.Error("NewService() returned nil service")
			}
		})
	}
}

func TestService_AddMemory(t *testing.T) {
	// Create a mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/resources":
			if r.Method == http.MethodPost {
				var req AddResourceRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Errorf("Failed to decode request: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				resp := AddResourceResponse{
					Resource: Resource{
						Path:    req.Path,
						Content: req.Content,
						Metadata: req.Metadata,
					},
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(resp)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	svc, err := NewService(
		WithEndpoint(server.URL),
	)
	if err != nil {
		t.Fatalf("Failed to create service: %v", err)
	}

	ctx := context.Background()
	userKey := memory.UserKey{
		AppName: "test-app",
		UserID:  "test-user",
	}

	err = svc.AddMemory(ctx, userKey, "Test memory content", []string{"test"})
	if err != nil {
		t.Errorf("AddMemory() error = %v", err)
	}
}

func TestService_SearchMemories(t *testing.T) {
	// Create a mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/retrieve":
			if r.Method == http.MethodPost {
				var req RetrieveRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Errorf("Failed to decode request: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				resp := RetrieveResult{
					Items: []RetrieveItem{
						{
							ID:      "1",
							Type:    "resource",
							Content: "Test memory content",
							Score:   0.95,
							Metadata: map[string]any{
								"app_name": "test-app",
								"user_id":  "test-user",
								"topics":   []string{"test"},
							},
						},
					},
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(resp)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	svc, err := NewService(
		WithEndpoint(server.URL),
	)
	if err != nil {
		t.Fatalf("Failed to create service: %v", err)
	}

	ctx := context.Background()
	userKey := memory.UserKey{
		AppName: "test-app",
		UserID:  "test-user",
	}

	entries, err := svc.SearchMemories(ctx, userKey, "test query")
	if err != nil {
		t.Errorf("SearchMemories() error = %v", err)
		return
	}

	if len(entries) != 1 {
		t.Errorf("Expected 1 entry, got %d", len(entries))
	}

	if entries[0].Memory.Memory != "Test memory content" {
		t.Errorf("Expected 'Test memory content', got '%s'", entries[0].Memory.Memory)
	}
}

func TestService_ReadMemory(t *testing.T) {
	// Create a mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/resources" && r.Method == http.MethodGet {
			path := r.URL.Query().Get("path")
			if path == "/memories/test-app/test-user/test-id" {
				resp := Resource{
					ID:      "test-id",
					Path:    path,
					Content: "Test memory content",
					Metadata: map[string]any{
						"app_name": "test-app",
						"user_id":  "test-user",
						"topics":   []string{"test"},
					},
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(resp)
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	svc, err := NewService(
		WithEndpoint(server.URL),
	)
	if err != nil {
		t.Fatalf("Failed to create service: %v", err)
	}

	ctx := context.Background()
	memoryKey := memory.Key{
		AppName: "test-app",
		UserID:  "test-user",
		ID:      "test-id",
	}

	entry, err := svc.ReadMemory(ctx, memoryKey)
	if err != nil {
		t.Errorf("ReadMemory() error = %v", err)
		return
	}

	if entry.Memory.Memory != "Test memory content" {
		t.Errorf("Expected 'Test memory content', got '%s'", entry.Memory.Memory)
	}
}

func TestService_DeleteMemory(t *testing.T) {
	deleted := false
	// Create a mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/resources" && r.Method == http.MethodDelete {
			path := r.URL.Query().Get("path")
			if path == "/memories/test-app/test-user/test-id" {
				deleted = true
				w.WriteHeader(http.StatusOK)
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	svc, err := NewService(
		WithEndpoint(server.URL),
	)
	if err != nil {
		t.Fatalf("Failed to create service: %v", err)
	}

	ctx := context.Background()
	memoryKey := memory.Key{
		AppName: "test-app",
		UserID:  "test-user",
		ID:      "test-id",
	}

	err = svc.DeleteMemory(ctx, memoryKey)
	if err != nil {
		t.Errorf("DeleteMemory() error = %v", err)
		return
	}

	if !deleted {
		t.Error("Memory was not deleted")
	}
}

func TestService_Tools(t *testing.T) {
	svc, err := NewService()
	if err != nil {
		t.Fatalf("Failed to create service: %v", err)
	}

	tools := svc.Tools()
	if len(tools) == 0 {
		t.Error("Expected tools to be returned")
	}

	// Verify that tools are cached
	tools2 := svc.Tools()
	if len(tools) != len(tools2) {
		t.Error("Tools should be cached and return same results")
	}
}

func TestService_UpdateMemory(t *testing.T) {
	// Create a mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/resources":
			switch r.Method {
			case http.MethodDelete:
				w.WriteHeader(http.StatusOK)
			case http.MethodPost:
				var req AddResourceRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Errorf("Failed to decode request: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				resp := AddResourceResponse{
					Resource: Resource{
						Path:    req.Path,
						Content: req.Content,
						Metadata: req.Metadata,
					},
				}
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(resp)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	svc, err := NewService(
		WithEndpoint(server.URL),
	)
	if err != nil {
		t.Fatalf("Failed to create service: %v", err)
	}

	ctx := context.Background()
	memoryKey := memory.Key{
		AppName: "test-app",
		UserID:  "test-user",
		ID:      "test-id",
	}

	err = svc.UpdateMemory(ctx, memoryKey, "Updated memory content", []string{"updated"})
	if err != nil {
		t.Errorf("UpdateMemory() error = %v", err)
	}
}
