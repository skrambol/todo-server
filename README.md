# Todo Sync Server

A personal cloud todo service written in Go. Provides full synchronization of todo notes via REST API.

## Features

- Simple REST API (GET/PUT /todos)
- API key authentication
- JSON file storage
- Docker deployment
- ISO 8601 timestamp validation
- UUID v4 IDs

## Prerequisites

- Go 1.22+
- Docker and Docker Compose
- Proxmox LXC (optional)

## Quick Start

1. **Clone and setup**

```bash
git clone <repo>
cd todo
```

2. **Configure API keys**

```bash
# Copy example file
cp secrets/api_keys.txt.example secrets/api_keys.txt

# Add your API key
echo "your-super-secret-key" >> secrets/api_keys.txt

# Set permissions
chmod 600 secrets/api_keys.txt
```

3. **Start server**

```bash
docker compose up -d
```

4. **Test API**

```bash
# Create a todo
curl -X PUT http://localhost:8080/todos \
  -H "X-API-Key: your-super-secret-key" \
  -H "Content-Type: application/json" \
  -d '[
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "title": "Buy groceries",
      "completed": false,
      "content": "Milk, eggs, bread",
      "tags": ["shopping"],
      "created_at": "2024-01-15T10:30:00Z",
      "completed_at": null
    }
  ]'

# Fetch todos
curl -X GET http://localhost:8080/todos \
  -H "X-API-Key: your-super-secret-key"
```

## API Reference

### GET /todos

Returns all todos as JSON array.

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

### PUT /todos

Full sync - replaces all todos with the provided list.

**Request:**
```
PUT /todos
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
| `MISSING_FIELD` | 400 | Required field missing |
| `DUPLICATE_ID` | 422 | Note with same ID already exists |
| `TIMESTAMP_INVALID` | 422 | Invalid ISO 8601 timestamp |
| `TIMESTAMP_ORDER` | 422 | `completed_at` before `created_at` |
| `COMPLETION_MISSING` | 422 | `completed_at` required when `completed` is `true` |
| `COMPLETION_MISMATCH` | 422 | `completed_at` must be null when `completed` is `false` |
| `SERVER_ERROR` | 500 | File I/O error |

## Deployment

### Docker Compose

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
```

### Proxmox LXC

```
rootfs: /var/lib/vz/images/<lxc-id>/rootfs
cores: 2
memory: 1024
ostemplate: debian-12-standard-cloudimg-rootfs-qcow2
features: nesting=1, keyctrl=1
```

## Security

- API keys stored in `/app/secrets/api_keys.txt` (permissions 600)
- Data stored in `/app/data/todos.json` (permissions 640)
- Run as non-root user (1000:1000)
- Secrets mounted read-only in Docker

## Testing

```bash
# Run tests
go test ./...

# Run integration tests
go test -v ./tests/integration/

# Test with Docker
docker compose up -d
curl -H "X-API-Key: your-key" http://localhost:8080/todos
docker compose down
```

## License

MIT
