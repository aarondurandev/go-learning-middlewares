# go-learning-middlewares

Standalone Go middleware library compatible with any `http.Handler` — stdlib, Chi, Gin, or custom routers.

## Installation

```bash
go get github.com/aarondurandev/go-learning-middlewares
```

## Middlewares

### Logger

Logs the method, path, status code, and duration of each request.

```go
import "github.com/aarondurandev/go-learning-middlewares/logger"

http.Handle("/", logger.LoggerMiddleware(myHandler))
```

### Recovery

Recovers from panics and writes a `500 Internal Server Error` response.

```go
import "github.com/aarondurandev/go-learning-middlewares/recovery"

http.Handle("/", recovery.RecoveryMiddleware(myHandler))
```

### Request ID

Generates a unique request ID per request and stores it in the context.

```go
import "github.com/aarondurandev/go-learning-middlewares/requestid"

http.Handle("/", requestid.RequestIDMiddleware(myHandler))

// Retrieve inside a handler:
id := requestid.GetRequestID(r.Context())
```

### Timeout

Cancels the request context after the specified duration.

```go
import (
    "time"
    "github.com/aarondurandev/go-learning-middlewares/timeout"
)

http.Handle("/", timeout.TimeoutMiddleware(5*time.Second, myHandler))
```

### Rate Limiter

Rejects requests with `429 Too Many Requests` once the limit is exceeded within the time window.

```go
import (
    "time"
    "github.com/aarondurandev/go-learning-middlewares/ratelimiter"
)

rl := ratelimiter.NewRateLimiter(100, time.Minute)
http.Handle("/", rl.Middleware(myHandler))
```

## Chaining

Middlewares can be chained together:

```go
handler := logger.LoggerMiddleware(
    recovery.RecoveryMiddleware(
        requestid.RequestIDMiddleware(
            myHandler,
        ),
    ),
)
http.Handle("/", handler)
```
