# Rate Limiter

HTTP rate limiting middleware for Go servers using the Token Bucket algorithm.

## Overview

A simple rate limiter that restricts requests per client (by IP address). Uses Token Bucket for handling burst traffic while enforcing rate limits.

## Features

- Token Bucket algorithm
- Per-IP rate limiting
- Thread-safe
- In-memory, no dependencies
- Easy HTTP middleware integration
- Configurable capacity and refill rate

## Architecture

Four main components:

1. **Token Bucket** (`limiter/token_bucket.go`) - Core algorithm that tracks tokens and refill rate
2. **Memory Storage** (`storage/memory.go`) - Stores token buckets per client IP
3. **Rate Limit Middleware** (`middleware/rate_limiter.go`) - HTTP middleware that blocks requests when limit exceeded
4. **HTTP Server** (`cmd/server/main.go`) - Example server with rate limiting enabled

## Installation

Need Go 1.25.5+

```bash
git clone https://github.com/yourusername/rate-limiter.git
cd rate-limiter
go build -o server ./cmd/server
```

## Quick Start

Run the server:
```bash
./server
```

Server starts on `http://localhost:8080`

Test it:
```bash
for i in {1..10}; do curl -s http://localhost:8080/api; echo; done
```

First 3 requests return 200, rest return 429.

## Configuration

Edit `storage/memory.go` to adjust rate limiting parameters:

```go
// Line 28 - Adjust capacity and refill rate
NewTokenBucket(capacity, rate)
```

### Parameters

- **Capacity**: Max requests allowed in burst (default: 3)
- **Rate**: Tokens refilled per second (default: 0, no refill)

### Examples

```go
NewTokenBucket(5, 1)   // 5 per burst, 1 per sec
NewTokenBucket(10, 2)  // 10 per burst, 2 per sec
NewTokenBucket(3, 0)   // No refill
```

After modifying configuration, rebuild:

```bash
go build -o server ./cmd/server
./server
```

## How It Works

Request flow:
1. Extract client IP
2. Get or create token bucket for that IP
3. Check if tokens available
4. If yes, consume token and pass request through
5. If no, return 429

Tokens are refilled at the configured rate (tokens/second).

## Project Structure

```
rate-limiter/
├── cmd/
│   └── server/
│       └── main.go              # HTTP server entry point
├── limiter/
│   ├── limiter.go               # RateLimiter interface
│   └── token_bucket.go          # Token bucket implementation
├── middleware/
│   └── rate_limiter.go          # HTTP middleware
├── storage/
│   └── memory.go                # In-memory bucket storage
├── go.mod                       # Go module definition
└── README.md                    # This file
```

## Usage Examples

### Using the Middleware in Your Own Server

```go
package main

import (
	"net/http"
	"github.com/user/rate-limiter/middleware"
	"github.com/user/rate-limiter/storage"
)

func main() {
	// Create in-memory storage
	store := storage.NewMemoryStore()

	// Create your router/mux
	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Request allowed"))
	})

	// Apply rate limiting middleware
	handler := middleware.RateLimit(store)(mux)

	// Start server
	http.ListenAndServe(":8080", handler)
}
```

### Customizing Client Identification

By default, clients are identified by IP address. To customize (e.g., by API key or user ID), modify `middleware/rate_limiter.go`:

```go
// Instead of:
key := strings.Split(r.RemoteAddr, ":")[0]

// Use:
key := r.Header.Get("X-API-Key")
// or
key := r.Header.Get("Authorization")
```

## Testing

Test with curl:
```bash
./server &
for i in {1..10}; do curl -s http://localhost:8080/api; echo; done
pkill server
```

## Performance

- Memory: O(n) for n unique IPs
- Per-request: O(1) constant time
- No external dependencies

## Limitations

- In-memory only (lost on restart)
- Single instance (no cross-server sharing)
- IP-based (NAT users share limits)

## Future Ideas

- Redis backend for distributed setups
- Custom client identification
- Rate limit headers (RateLimit-Limit, RateLimit-Remaining, etc.)
- Sliding window alternative to token bucket
- Metrics/monitoring

## License

MIT

## Contributing

Fork, branch, commit, push, open a PR.

## Issues

Open a GitHub issue for bugs or questions.
