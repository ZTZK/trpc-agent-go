# OpenViking Memory Example

This example demonstrates how to use OpenViking as the memory backend for trpc-agent-go.

## Prerequisites

1. **OpenViking Server**: You need a running OpenViking server. You can:
   - Run OpenViking locally following the [OpenViking documentation](https://github.com/volcengine/OpenViking)
   - Use a hosted OpenViking instance

2. **OpenAI API Key**: For the LLM model to work.

## Setup

1. Set environment variables:

```bash
export OPENVIKING_ENDPOINT="http://localhost:8080"
export OPENVIKING_API_KEY="your-openviking-api-key"  # Optional
export OPENAI_API_KEY="your-openai-api-key"
```

2. Run the example:

```bash
go run main.go
```

## What This Example Demonstrates

### 1. Basic Integration
Shows how to:
- Create an OpenViking memory service
- Configure it with endpoint and API key
- Integrate with `llmagent` and `runner`

### 2. Automatic Memory Storage
When you have a conversation with the agent, relevant information is automatically stored in OpenViking.

### 3. Direct Memory Operations
Shows how to:
- Add memories directly using `AddMemory()`
- Search memories using `SearchMemories()`
- Update and delete memories

### 4. Memory Tools
The agent can use memory tools (`memory_add`, `memory_search`, `memory_load`) to:
- Explicitly store information
- Retrieve relevant context
- Load specific memories

## Configuration Options

The OpenViking memory service supports various configuration options:

```go
memoryService, err := openviking.NewService(
    openviking.WithEndpoint("http://localhost:8080"),
    openviking.WithAPIKey("your-api-key"),
    openviking.WithTimeout(60 * time.Second),
    openviking.WithUseSession(false),        // Use resource-based storage
    openviking.WithAutoCommit(false),        // Auto-commit sessions
    openviking.WithDefaultTokenBudget(128000),
    openviking.WithMaxRetrieveDepth(3),
    openviking.WithMaxRetrieveResults(10),
)
```

### Storage Modes

- **Resource-based** (`WithUseSession(false)`): Memories are stored as resources in OpenViking's file system. This is the recommended mode for long-term memory.

- **Session-based** (`WithUseSession(true)`): Memories are stored as session messages. Enable `WithAutoCommit(true)` to automatically extract and archive memories.

## Architecture

```
┌─────────────────┐     ┌──────────────────┐     ┌─────────────────┐
│   trpc-agent-go │────▶│  memory/openviking│────▶│ OpenViking      │
│   Agent/Runner  │     │  Service         │     │ Server          │
└─────────────────┘     └──────────────────┘     └─────────────────┘
                               │
                               ▼
                        ┌──────────────────┐
                        │  HTTP Client     │
                        │  (REST API)      │
                        └──────────────────┘
```

## API Mapping

| trpc-agent-go | OpenViking API |
|---------------|----------------|
| `AddMemory()` | `POST /resources` or `POST /sessions/{id}/messages` |
| `SearchMemories()` | `POST /retrieve` |
| `UpdateMemory()` | `DELETE /resources` + `POST /resources` |
| `DeleteMemory()` | `DELETE /resources` |
| `ClearMemory()` | `DELETE /sessions/{id}` |
| `ReadMemory()` | `GET /resources?path=...` |

## Troubleshooting

### Connection Refused
Make sure OpenViking server is running and accessible at the configured endpoint.

### Authentication Failed
If your OpenViking instance requires authentication, set the `OPENVIKING_API_KEY` environment variable.

### Memory Not Found
- Check that the user ID and app name are consistent
- Verify that memories were successfully stored (check OpenViking logs)
- Ensure the retrieval query is relevant to stored memories

## Further Reading

- [OpenViking Documentation](https://github.com/volcengine/OpenViking)
- [trpc-agent-go Memory Module](../../memory/README.md)
- [OpenViking Memory Service Documentation](../../memory/openviking/README.md)
