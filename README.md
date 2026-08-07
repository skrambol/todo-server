# Todo Sync Server

A personal cloud todo service written in Go. Provides full synchronization of todo notes via REST API using a layered architecture.

## Features

- 🏗️ **Layered Architecture** - Separated handler, service, and repository layers
- 🔄 **Full Synchronization** - PUT /todos replaces all todos
- 🔐 **API Key Authentication** - Secure key-based authentication
- 💾 **JSON File Storage** - Simple file-based persistence
- 🐳 **Docker Deployment** - Production-ready container images
- ⏱️ **ISO 8601 Timestamps** - Proper timestamp validation
- 🆔 **UUID v4 IDs** - Unique identifier generation
- 🧪 **Comprehensive Tests** - 13 unit tests covering all layers

## Prerequisites

- Go 1.23+
- Docker and Docker Compose

## Quick Start

1. **Clone and setup**

```bash
git clone <repo>
cd todo
```

2. **Configure API keys**

```bash
# Copy example file
cp api_keys.txt.example api_keys.txt

# Add your API key
echo "your-super-secret-key" >> api_keys.txt

# Set permissions
chmod 640 api_keys.txt
```

3. **Start server**

```bash
docker build -t todo-server .
docker run -d -p 8081:8081 -v $(pwd)/api_keys.txt:/app/api_keys.txt todo-server
```

4. **Test API**

```bash
# Create a todo
curl -X PUT http://localhost:8081/api/todos \
  -H "X-API-Key: your-super-secret-key" \
  -H "Content-Type: application/json" \
  -d '[
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "title": "Buy groceries",
      "completed": false,
      "content": "Milk, eggs, bread",
      "tags": ["shopping"],
      "created_at": "2024-01-15T10:30:00Z"
    }
  ]'

# Fetch todos
curl -X GET http://localhost:8081/api/todos \
  -H "X-API-Key: your-super-secret-key"
```

## Architecture

The server uses a **layered architecture** with three main layers:

```
┌─────────────────────────────────────────────┐
│           Handler Layer                     │
│   (cmd/server, internal/todo/handler.go)   │
│   • HTTP request handling                   │
│   • Response formatting                     │
└─────────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────────┐
│           Service Layer                     │
│   (internal/todo/service.go)                │
│   • Business logic                          │
│   • Validation                             │
└─────────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────────┐
│          Repository Layer                   │
│   (internal/todo/repository.go)             │
│   • Data persistence                        │
│   • File I/O operations                     │
└─────────────────────────────────────────────┘
```

### Middleware

Authentication middleware protects all API endpoints:
- `internal/middleware/auth.go` - API key validation

### Model

Todo model with JSON marshaling:
- `internal/todo/model.go`

## API Reference

### GET /api/todos

Returns all todos as JSON array.

**Request:**
```
GET /api/todos
Authorization: X-API-Key: <your-key>
```

**Response (200 OK):**
```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Buy groceries",
    "completed": false,
    "content": "Milk, eggs, bread",
    "created_at": "2024-01-15T10:30:00Z",
    "completed_at": null,
    "tags": ["shopping"]
  }
]
```

### PUT /api/todos

Full sync - replaces all todos with the provided list.

**Request:**
```
PUT /api/todos
Authorization: X-API-Key: <your-key>
Content-Type: application/json
```

**Response (204 No Content):**
```
(no body)
```

## Todo Schema

```json
{
  "id": "string (UUID v4, required)",
  "title": "string (required)",
  "completed": "boolean (optional)",
  "content": "string (optional)",
  "created_at": "ISO 8601 timestamp (required)",
  "completed_at": "ISO 8601 timestamp or null (optional)",
  "tags": ["string"] (optional)
}
```

## Validation Rules

1. `id` is required and must be unique
2. `title` is required
3. `created_at` is required (ISO 8601)
4. If `completed_at` provided, must be after `created_at`
5. If `completed` is `true`, `completed_at` must be provided
6. If `completed` is `false`, `completed_at` must be null
7. `content` is optional (string)
8. `tags` is optional (array of strings)

## Error Responses

| Code | HTTP | Description |
|------|------|-------------|
| `INVALID_KEY` | 401 | Invalid or missing API key |
| `BAD_REQUEST` | 400 | Invalid JSON or missing required fields |
| `DUPLICATE_ID` | 422 | Note with same ID already exists |
| `TIMESTAMP_INVALID` | 422 | Invalid ISO 8601 timestamp |
| `TIMESTAMP_ORDER` | 422 | `completed_at` before `created_at` |
| `COMPLETION_MISSING` | 422 | `completed_at` required when `completed` is `true` |
| `COMPLETION_MISMATCH` | 422 | `completed_at` must be null when `completed` is `false` |
| `SERVER_ERROR` | 500 | File I/O error |

## Deployment

### Docker

**Build:**
```bash
docker build -t todo-server .
```

**Run with volume mount:**
```bash
docker run -d -p 8081:8081 -v $(pwd)/api_keys.txt:/app/api_keys.txt todo-server
```

**Docker Compose:**

```yaml
services:
  todo-server:
    build: .
    container_name: todo-server
    user: "1000:1000"
    volumes:
      - ./api_keys.txt:/app/api_keys.txt:ro
    ports:
      - "8081:8081"
    restart: unless-stopped
```

### Testing

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Test with Docker
docker build -t todo-server .
docker run -d -p 8081:8081 -v $(pwd)/api_keys.txt:/app/api_keys.txt todo-server
sleep 2
curl -H "X-API-Key: your-key" http://localhost:8081/api/todos
docker stop $(docker ps -q)
docker rm $(docker ps -aq)
```

## Security

- API keys stored at `api_keys.txt` (permissions 640)
- Data stored at `todos.json` (permissions 640)
- Run as non-root user (1000:1000)
- Secrets mounted read-only in Docker
- No external dependencies beyond chi router

## Project Structure

```
todo-server/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── middleware/
│   │   └── auth.go              # Authentication middleware
│   └── todo/
│       ├── model.go             # Todo model
│       ├── repository.go        # Data persistence
│       ├── service.go           # Business logic
│       ├── handler.go           # HTTP handlers
│       ├── routes.go            # Route definitions
│       └── *_test.go            # Unit tests
├── api_keys.txt                 # API keys (root level)
├── api_keys.txt.example         # Example API keys file
├── todos.json                   # Todo data (root level)
├── go.mod
├── go.sum
├── Dockerfile
└── README.md
```

## License

MIT
