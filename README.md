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

### Static Configuration (Go)

Edit [storage/memory.go](storage/memory.go) to adjust rate limiting parameters:

```go
// Line 28 - Adjust capacity and refill rate
NewTokenBucket(capacity, rate)
```

**Parameters:**
- **Capacity**: Max requests allowed in burst (default: 3)
- **Rate**: Tokens refilled per second (default: 0, no refill)

**Examples:**
```go
NewTokenBucket(5, 1)   // 5 per burst, 1 per sec
NewTokenBucket(10, 2)  // 10 per burst, 2 per sec
NewTokenBucket(3, 0)   // No refill
```

### Dynamic Configuration (Lua)

Use Lua scripts to define rate limits based on client IP:

```bash
./server    # Automatically loads ./config.lua
```

Or specify a custom Lua file:
```bash
LUA_CONFIG=./config_advanced.lua ./server
```

**Lua Script Example:**
```lua
-- config.lua
function get_limits(ip)
    -- Localhost gets high limits
    if ip == "127.0.0.1" then
        return 1000, 100  -- capacity, rate
    end
    
    -- Known premium clients
    local premium_ips = {["192.168.1.100"] = true}
    if premium_ips[ip] then
        return 100, 10
    end
    
    -- Default for others
    return 10, 1
end
```

**Available Functions:**
- `get_limits(ip)` - Returns (capacity, rate) for a client IP
- `should_block(ip)` (optional) - Returns true to block client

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

## Lua Integration

The rate-limiter supports dynamic configuration via Lua scripts. This allows per-IP rate limiting without recompilation.

**How Lua Config Works:**
1. Server starts and loads `config.lua` (or custom file via `LUA_CONFIG` env var)
2. Each new client IP calls `get_limits(ip)` to determine its rate limits
3. Token bucket created with those limits
4. Optional `should_block(ip)` function for additional control

**Benefits:**
- Change limits without recompiling
- Different limits for different clients
- Tier-based access (free/premium)
- Dynamic IP-based rules

**Example: Tier-Based Limits**
```lua
function get_limits(ip)
    if is_premium_client(ip) then
        return 1000, 100
    else
        return 20, 2
    end
end

function is_premium_client(ip)
    return ip == "192.168.1.100" or ip == "10.0.0.50"
end
```

**Example Files:**
- [config.lua](config.lua) - Basic IP-based limits
- [config_advanced.lua](config_advanced.lua) - Tier-based rules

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
