# Todo Sync Server Design

**Date:** 2024-08-06

**Author:** User

**Status:** Approved

---

## Overview

A personal cloud todo service written in Golang, designed to be deployed on a Proxmox homelab using Docker. The service provides full synchronization of todo notes via two simple REST endpoints with API key authentication.

### Goals

- Simple, minimal API (only GET and PUT)
- File-based storage (no database overhead)
- Easy deployment via Docker
- Secure API key authentication
- Suitable for personal use on homelab infrastructure

### Non-Goals

- User authentication/authorization
- Real-time synchronization
- Complex query capabilities
- Mobile app integration
- CORS support (to be added later if needed)

---

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Docker Container (Go Server)             │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌──────────────┐  ┌─────────────────────┐ │
│  │  API Layer  │  │   Storage    │  │     Config/Keys     │ │
│  │ (GET/PUT)   │◄─│  (JSON file) │──│  (api_keys.txt)     │ │
│  └─────────────┘  └──────────────┘  └─────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

### Components

1. **HTTP Server**: Built-in Go `net/http` server with chi router
2. **API Layer**: Two endpoints (`GET /todos`, `PUT /todos`)
3. **Storage**: Single JSON file with array of todo objects
4. **Configuration**: API keys loaded from file at startup

---

## Data Model

### Todo Object

```json
{
  "id": "uuid",
  "title": "string (required)",
  "completed": "boolean (optional)",
  "content": "string (optional)",
  "created_at": "ISO 8601 timestamp (required)",
  "completed_at": "ISO 8601 timestamp or null (optional)",
  "tags": ["string"] (optional)
}
```

### Field Descriptions

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | string (UUID v4) | Yes | Unique identifier, client-generated |
| `title` | string | Yes | Todo title |
| `completed` | boolean | No | Completion status |
| `content` | string | No | Optional content/description |
| `created_at` | ISO 8601 | Yes | Creation timestamp (client-provided) |
| `completed_at` | ISO 8601 or null | No | Completion timestamp (client-provided) |
| `tags` | string[] | No | Optional tags array |

### Storage Format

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
  },
  {
    "id": "660e8400-e29b-41d4-a716-446655440001",
    "title": "Call mom",
    "completed": true,
    "content": "",
    "created_at": "2024-01-14T08:00:00Z",
    "completed_at": "2024-01-14T19:30:00Z",
    "tags": []
  }
]
```

---

## API Endpoints

### GET /todos

Fetches all todos for the authenticated user.

**Request:**
```
GET /todos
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

**Error Responses:**
- `401 Unauthorized` - Invalid or missing API key
- `500 Internal Server Error` - File read error

---

### PUT /todos

Full sync - replaces all todos on the server with the provided list.

**Request:**
```
PUT /todos
Authorization: X-API-Key: <your-key>
Content-Type: application/json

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

**Response (204 No Content):**
```
(no body)
```

### Validation Rules

1. `id` is required and must be unique
2. `title` is required
3. `created_at` is required (must be ISO 8601 timestamp)
4. `completed_at` is optional, but if provided:
   - Must be ISO 8601 timestamp
   - Must be after `created_at`
5. `content` is optional (string or null)
6. `tags` is optional (array of strings)
7. `completed` is optional (boolean)
8. If `completed` is `true`, `completed_at` must be provided and valid
9. If `completed` is `false`, `completed_at` must be `null` or not provided

### Error Responses

All errors return JSON with `code` and `message` fields:

```json
{"code": "ERROR_CODE", "message": "error message"}
```

| Code | HTTP | Description |
|------|------|-------------|
| `INVALID_KEY` | 401 | API key missing or invalid |
| `BAD_REQUEST` | 400 | Invalid JSON format |
| `MISSING_FIELD` | 400 | Required field missing |
| `DUPLICATE_ID` | 422 | Note with same ID already exists |
| `TIMESTAMP_INVALID` | 422 | `created_at` or `completed_at` is not valid ISO 8601 |
| `TIMESTAMP_ORDER` | 422 | `completed_at` is before or equal to `created_at` |
| `COMPLETION_MISSING` | 422 | `completed_at` required when `completed` is `true` |
| `COMPLETION_MISMATCH` | 422 | `completed_at` must be null when `completed` is `false` |
| `SERVER_ERROR` | 500 | File I/O error or unexpected failure |

### Example Error Responses

```json
// Missing field
{"code": "MISSING_FIELD", "message": "title", "object": {"id": "uuid", "title": "", "created_at": "2024-01-15T10:30:00Z"}}

// Duplicate ID
{"code": "DUPLICATE_ID", "message": "550e8400-e29b-41d4-a716-446655440000", "object": {"id": "550e8400-e29b-41d4-a716-446655440000", "title": "Test"}}

// Invalid timestamp
{"code": "TIMESTAMP_INVALID", "message": "created_at must be ISO 8601 timestamp", "object": {"id": "uuid", "title": "Test", "created_at": "not-a-date"}}

// Timestamp order
{"code": "TIMESTAMP_ORDER", "message": "completed_at must be after created_at", "object": {"id": "uuid", "title": "Test", "created_at": "2024-01-15T10:30:00Z", "completed_at": "2024-01-14T08:00:00Z"}}

// Completion missing
{"code": "COMPLETION_MISSING", "message": "completed_at required when completed is true", "object": {"id": "uuid", "title": "Test", "completed": true, "created_at": "2024-01-15T10:30:00Z"}}

// Completion mismatch
{"code": "COMPLETION_MISMATCH", "message": "completed_at must be null when completed is false", "object": {"id": "uuid", "title": "Test", "completed": false, "completed_at": "2024-01-15T10:30:00Z"}}

// Server error
{"code": "SERVER_ERROR", "message": "failed to write todos file"}
```

---

## Authentication

### API Key File

API keys are stored in `/app/secrets/api_keys.txt` with one key per line.

```
my-super-secret-key-1
another-key-for-another-device
```

### File Permissions

| File | Permissions | Purpose |
|------|-------------|---------|
| `/app/secrets/api_keys.txt` | 600 | API keys (owner only) |
| `/app/data/todos.json` | 640 | Todo data (owner + group read) |

### Validation

- Keys loaded once at startup
- Key check runs before request processing
- Keys not exposed via HTTP or filesystem

---

## Error Handling

### Error Response Format

```json
{
  "code": "ERROR_CODE",
  "message": "human-readable message",
  "object": { ... } // Optional: the todo that caused the error
}
```

### HTTP Status Codes

| Code | When |
|------|------|
| 200 | Successful GET/PUT |
| 204 | Successful PUT (no content) |
| 400 | Invalid JSON or missing required fields |
| 401 | Invalid or missing API key |
| 422 | Business logic validation failed |
| 500 | Server-side failure |

---

## Security Considerations

### 1. API Key Authentication
- Keys stored in `/app/secrets/api_keys.txt` with permissions `600`
- Key validation on every request before processing
- Keys loaded once at startup (no file I/O per request)

### 2. Docker Security
- Run container as non-root user (UID 1000:GID 1000)
- Mount secrets directory with correct permissions
- Use Docker secrets or bind mount with `:ro` where possible

### 3. File Security
- Store `todos.json` and `api_keys.txt` in `/app/data`
- Set directory permissions to `750`, files to `640`
- Only owner can read/write

### 4. CORS (Deferred)
- CORS not implemented initially
- Add CORS middleware when deploying frontends across machines
- Start with `localhost` only, expand as needed

### 5. Network Security
- Only expose port 8080
- No public IP exposure (internal network only)
- Use reverse proxy (nginx/Traefik) if external access needed

---

## Deployment

### Directory Structure

```
homelab/todo-server/
├── Dockerfile
├── docker-compose.yml
├── .gitignore
├── secrets/
│   └── api_keys.txt
└── data/
    └── todos.json
```

### Dockerfile

```dockerfile
FROM golang:1.22-alpine AS builder

WORKDIR /build
COPY . .
RUN go build -o /app/main .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/main .
COPY secrets/api_keys.txt secrets/api_keys.txt
COPY data/todos.json data/todos.json

RUN chown 1000:1000 /app/main /app/secrets /app/data
RUN chmod 600 /app/secrets/api_keys.txt
RUN chmod 640 /app/data/todos.json

USER 1000:1000
EXPOSE 8080
CMD ["./main"]
```

### docker-compose.yml

```yaml
services:
  todo-server:
    build: .
    container_name: todo-server
    user: "1000:1000"
    volumes:
      - ./secrets:/app/secrets:ro
      - ./data:/app/data
    ports:
      - "8080:8080"
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/todos"]
      interval: 30s
      timeout: 10s
      retries: 3
```

### Proxmox LXC Configuration

```
# rootfs: /var/lib/vz/images/<lxc-id>/rootfs
# cores: 2
# memory: 1024
# ostemplate: debian-12-standard-cloudimg-rootfs-qcow2
# features: nesting=1, keyctrl=1
```

### API Key Setup

1. Create `secrets/api_keys.txt`:
```
your-api-key-here
```

2. Set permissions:
```bash
chmod 600 secrets/api_keys.txt
```

3. Start the server:
```bash
docker compose up -d
```

---

## Testing

### Manual Testing

```bash
# Generate API key
KEY="test-key-123"

# Create todos.json
echo '[{"id":"uuid-1","title":"Test","completed":false,"created_at":"2024-01-15T10:30:00Z","content":"Test content","tags":[]}]' > data/todos.json

# Start server
docker compose up -d

# Test GET
curl -H "X-API-Key: $KEY" http://localhost:8080/todos

# Test PUT
curl -X PUT -H "X-API-Key: $KEY" -H "Content-Type: application/json" \
  -d '[{"id":"uuid-2","title":"New Todo","completed":false,"created_at":"2024-01-15T11:00:00Z","content":"New content","tags":["test"]}]' \
  http://localhost:8080/todos

# Check 204 response
echo "Response code: $(curl -s -o /dev/null -w '%{http_code}' \
  -H "X-API-Key: $KEY" \
  -X PUT \
  -H "Content-Type: application/json" \
  -d '[{"id":"uuid-3","title":"Another Todo","completed":true,"created_at":"2024-01-15T12:00:00Z","completed_at":"2024-01-15T13:00:00Z"}]' \
  http://localhost:8080/todos)"
```

### Validation Tests

Test cases for error handling:
- Missing required fields (`id`, `title`, `created_at`)
- Duplicate IDs
- Invalid timestamp format
- `completed_at` before `created_at`
- Invalid API key

---

## Future Enhancements

### Phase 2
- [ ] CORS support with config file
- [ ] Rate limiting per API key
- [ ] Request logging
- [ ] Backup/restore functionality

### Phase 3
- [ ] Web frontend
- [ ] Neovim frontend
- [ ] Tailscale integration for remote access
- [ ] Mobile app support

### Phase 4
- [ ] Database migration (SQLite)
- [ ] User authentication
- [ ] Advanced queries
- [ ] Real-time sync (WebSocket)

---

## Appendix

### ISO 8601 Timestamp Format

Example valid timestamps:
- `2024-01-15T10:30:00Z`
- `2024-01-15T10:30:00+00:00`
- `2024-01-15T10:30:00-05:00`

Invalid examples:
- `2024-01-15` (missing time)
- `not-a-date`
- `2024-13-01T10:30:00Z` (invalid month)

### UUID Generation

Use RFC 4122 UUID v4 for IDs. Example in Go:
```go
import "crypto/rand"
import "encoding/hex"

func generateUUID() string {
    uuid := make([]byte, 16)
    _, err := rand.Read(uuid)
    if err != nil {
        panic(err)
    }
    uuid[6] = (uuid[6] & 0x0f) | 0x40
    uuid[8] = (uuid[8] & 0x3f) | 0x80
    return hex.EncodeToString(uuid)
}
```

### Go Dependencies

```
github.com/go-chi/chi/v5      // Router
github.com/go-chi/cors        // CORS (optional, Phase 2)
```

---

## Approval

This design has been reviewed and approved for implementation.

**Date:** 2024-08-06
**Approved by:** User
