# Distributed Cache with Consistent Hashing

A small Go project that demonstrates deterministic key placement with consistent hashing, virtual nodes, thread-safe cache operations, and HTTP cache APIs.

## Features

- Consistent hashing ring with configurable virtual nodes
- Thread-safe in-memory cache
- Deterministic routing from key to owner node
- HTTP APIs for `PUT`, `GET`, and `DELETE`
- Unit tests for ring behavior and cache routing

## Run

```bash
go run ./cmd/cache
```

The server starts on `:8080` with three simulated cache nodes.

## API

```bash
curl -X PUT http://localhost:8080/cache/customer-123 -d "cached value"
curl http://localhost:8080/cache/customer-123
curl -X DELETE http://localhost:8080/cache/customer-123
curl http://localhost:8080/nodes
```

## Test

```bash
go test ./...
```
