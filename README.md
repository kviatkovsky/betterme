# Profile Service
```

## Build & Run

```bash
# Build
go build -o profile-service .

# Run
./profile-service

# Server starts on http://localhost:8080
```

## API Endpoint

### Get Profile

```
GET /profiles/:id
```

- **id**: UUID format (e.g., `550e8400-e29b-41d4-a716-446655440000`)

### Example Request

```bash
curl http://localhost:8080/profiles/550e8400-e29b-41d4-a716-446655440000
```

### Example Response

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "test@test.com",
  "name": "John Foo",
  "avatar_url": "https://i.pravatar.cc/300",
  "unknown": "alien"
}
```

## Extensibility

### Adding a New Source

1. Create `infrastructure/repositories/source5.go`
2. Implement `ProfileSource` interface:

```go
type Source5 struct{}

func (s *Source5) Name() string     { return "source5" }
func (s *Source5) Priority(field string) int { /* priorities map */ }
func (s *Source5) FetchProfile(ctx context.Context, id string) (map[string]interface{}, error) {
    return map[string]interface{}{}, nil
}
```

3. Register in `infrastructure/repositories/registry.go`:

```go
func init() {
    // ... existing sources
    GlobalRegistry.Register(NewSource5())
}
```

### Adding a New Known Field

1. Add field to `domain/entities/profile.go` struct
2. Add priority to each source's `Priority()` method
3. Add field handling in `application/usecases/get_profile.go`

## UUID Type

Uses UUIDv4 as primary key identifier (stored as string in JSON response).

## Error Handling

- Invalid UUID returns `400 Bad Request`
- Source unavailable returns empty data for that source's fields
- Other errors return `500 Internal Server Error`
