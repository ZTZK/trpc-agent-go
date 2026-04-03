# OpenViking Memory Service

This package provides an integration between trpc-agent-go and [OpenViking](https://github.com/volcengine/OpenViking), an open-source Agent-native context database.

## Overview

OpenViking is a context database designed specifically for AI Agents, using a file-system paradigm to unify memory, resources, and skills management. It features:

- **L0/L1/L2 Three-tier Storage**: Hot, warm, and cold storage for optimized cost and performance
- **Intent-driven Retrieval**: Hierarchical context retrieval based on query intent
- **Automatic Memory Extraction**: AI-powered compression and archival of session memories
- **Visual Retrieval Traces**: Observable context assembly for debugging

## Installation

```bash
go get trpc.group/trpc-go/trpc-agent-go/memory/openviking
```

## Quick Start

```go
package main

import (
    "context"
    "log"
    
    "trpc.group/trpc-go/trpc-agent-go/agent/llmagent"
    "trpc.group/trpc-go/trpc-agent-go/memory/openviking"
    "trpc.group/trpc-go/trpc-agent-go/model/openai"
    "trpc.group/trpc-go/trpc-agent-go/runner"
)

func main() {
    ctx := context.Background()
    
    // Create OpenViking memory service
    memoryService, err := openviking.NewService(
        openviking.WithEndpoint("http://localhost:8080"),
        openviking.WithAPIKey("your-api-key"),
    )
    if err != nil {
        log.Fatal(err)
    }
    
    // Create agent with OpenViking memory
    model := openai.New("gpt-4o-mini")
    agent := llmagent.New("assistant",
        llmagent.WithModel(model),
        llmagent.WithMemoryService(memoryService),
    )
    
    // Create runner
    r := runner.NewRunner("my-app", agent,
        runner.WithMemoryService(memoryService),
    )
    
    // Run with automatic memory management
    events, err := r.Run(ctx, "user-001", "session-001",
        model.NewUserMessage("Remember that I like coffee"),
    )
    // ...
}
```

## Configuration

### Service Options

| Option | Description | Default |
|--------|-------------|---------|
| `WithEndpoint(url)` | OpenViking server endpoint | `http://localhost:8080` |
| `WithAPIKey(key)` | API key for authentication | `""` |
| `WithTimeout(duration)` | HTTP request timeout | `30s` |
| `WithHTTPClient(client)` | Custom HTTP client | `nil` |
| `WithUseSession(bool)` | Use session-based storage | `false` |
| `WithAutoCommit(bool)` | Auto-commit sessions | `false` |
| `WithDefaultTokenBudget(n)` | Token budget for context | `128000` |
| `WithMaxRetrieveDepth(n)` | Max retrieval depth | `3` |
| `WithMaxRetrieveResults(n)` | Max retrieval results | `10` |

### Storage Modes

#### Resource-based Storage (Default)

Memories are stored as resources in OpenViking's file system:

```go
memoryService, err := openviking.NewService(
    openviking.WithEndpoint("http://localhost:8080"),
    openviking.WithUseSession(false), // Default
)
```

**Advantages:**
- Direct access to individual memories
- Better for long-term storage
- Supports metadata and topics

#### Session-based Storage

Memories are stored as session messages:

```go
memoryService, err := openviking.NewService(
    openviking.WithEndpoint("http://localhost:8080"),
    openviking.WithUseSession(true),
    openviking.WithAutoCommit(true), // Enable automatic memory extraction
)
```

**Advantages:**
- Automatic memory extraction and archival
- Better for conversation history
- Leverages OpenViking's AI compression

## API Reference

### Memory Service Interface

The `Service` type implements the `memory.Service` interface:

```go
// AddMemory stores a memory
type Service struct{}
func (s *Service) AddMemory(ctx context.Context, userKey memory.UserKey, 
    memory string, topics []string, opts ...memory.AddOption) error

// SearchMemories searches for memories
func (s *Service) SearchMemories(ctx context.Context, userKey memory.UserKey,
    query string, opts ...memory.SearchOption) ([]*memory.Entry, error)

// UpdateMemory updates an existing memory
func (s *Service) UpdateMemory(ctx context.Context, memoryKey memory.Key,
    memory string, topics []string, opts ...memory.UpdateOption) error

// DeleteMemory deletes a memory
func (s *Service) DeleteMemory(ctx context.Context, memoryKey memory.Key) error

// ClearMemory clears all memories for a user
func (s *Service) ClearMemory(ctx context.Context, userKey memory.UserKey, reason string) error

// ReadMemory reads a single memory
func (s *Service) ReadMemory(ctx context.Context, memoryKey memory.Key) (*memory.Entry, error)

// Tools returns memory tools for agents
func (s *Service) Tools() []tool.Tool
```

### HTTP Client

For direct OpenViking API access:

```go
client := openviking.NewClient("http://localhost:8080",
    openviking.WithAPIKey("your-api-key"),
)

// Session operations
session, err := client.CreateSession(ctx, "session-id")
err = client.AddMessage(ctx, "session-id", "user", "Hello")
err = client.CommitSession(ctx, "session-id")
context, err := client.GetSessionContext(ctx, "session-id", 128000)

// Resource operations
resource, err := client.AddResource(ctx, "/path", "content", metadata)
resource, err := client.GetResource(ctx, "/path")
err = client.DeleteResource(ctx, "/path")

// Retrieval
result, err := client.Retrieve(ctx, "query", []string{"memory", "resource"}, 3, 10)
```

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                     trpc-agent-go                               │
│                                                                 │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐             │
│  │   Agent     │  │   Runner    │  │   Memory    │             │
│  │             │  │             │  │   Tools     │             │
│  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘             │
│         │                │                │                     │
│         └────────────────┼────────────────┘                     │
│                          │                                      │
│  ┌───────────────────────┴───────────────────────┐              │
│  │         memory/openviking/Service              │              │
│  │              (implements memory.Service)       │              │
│  └───────────────────────┬───────────────────────┘              │
│                          │                                      │
│  ┌───────────────────────┴───────────────────────┐              │
│  │         OpenViking HTTP Client                 │              │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐          │              │
│  │  │ Session │ │ Resource│ │ Retrieve│          │              │
│  │  │   API   │ │   API   │ │   API   │          │              │
│  │  └─────────┘ └─────────┘ └─────────┘          │              │
│  └───────────────────────┬───────────────────────┘              │
└──────────────────────────┼──────────────────────────────────────┘
                           │
┌──────────────────────────┼──────────────────────────────────────┐
│                     OpenViking Server                           │
│                                                                 │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐             │
│  │   Session   │  │   Memory    │  │   Resource  │             │
│  │   Manager   │  │   System    │  │   Manager   │             │
│  └─────────────┘  └─────────────┘  └─────────────┘             │
│                                                                 │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │              AGFS (Agent File System)                    │   │
│  └─────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
```

## Data Mapping

| trpc-agent-go | OpenViking | Notes |
|---------------|------------|-------|
| `memory.UserKey` | Session ID | `AppName_UserID` format |
| `memory.Entry` | Resource / Message | Depends on storage mode |
| `memory.Memory` | Content | Direct mapping |
| `memory.Topics` | Metadata | Stored in resource metadata |
| `memory.Metadata` | Metadata | Additional fields |

## Examples

See the [examples/memory/openviking](../../examples/memory/openviking) directory for a complete working example.

## Testing

Run the tests:

```bash
go test ./memory/openviking/...
```

Run with coverage:

```bash
go test -cover ./memory/openviking/...
```

## Troubleshooting

### Connection Issues

```
dial tcp localhost:8080: connect: connection refused
```

Make sure OpenViking server is running:

```bash
curl http://localhost:8080/health
```

### Authentication Errors

```
request failed with status 401: Unauthorized
```

Check your API key:

```go
memoryService, err := openviking.NewService(
    openviking.WithAPIKey("correct-api-key"),
)
```

### Memory Not Found

- Verify user ID and app name are consistent
- Check OpenViking server logs
- Ensure the retrieval query is semantically similar to stored memories

## Contributing

Contributions are welcome! Please see the [Contributing Guide](../../CONTRIBUTING.md) for details.

## License

This package is part of trpc-agent-go and is licensed under the Apache License 2.0.
