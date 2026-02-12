# APM Tracer

> Application Performance Monitoring with deep transaction tracing

## Overview

**APM Tracer** provides deep application performance monitoring with automatic transaction tracing, database query analysis, error tracking, and performance bottleneck identification across your entire application stack.

## Features

- **Transaction tracing** — End-to-end request tracking
- **Database query analysis** — Slow query detection with explain plans
- **Error tracking** — Automatic error capture and grouping
- **Performance profiling** — Identify bottlenecks and hotspots
- **External service tracking** — HTTP, gRPC, message queue calls
- **Memory leak detection** — Track memory allocation patterns

## Quick Start

```go
import (
    "github.com/navinBRuas/_ObservabilityEngine/apm-tracer"
)

func main() {
    config := apmtracer.Config{
        ServiceName: "my-service",
        ServerURL:   "http://apm:8200",
    }
    
    tracer, err := apmtracer.NewAPM(config)
    if err != nil {
        panic(err)
    }
    defer tracer.Shutdown(context.Background())

    // Start a transaction
    tx := tracer.StartTransaction("GET /api/users", "request")
    defer tx.End()
    
    // ... your code ...
}
```

## Performance Overhead

- < 2% CPU overhead
- < 100MB memory overhead
- Sampling configurable

## Versioning

Current version: **0.1.0** - See [CHANGELOG.md](CHANGELOG.md)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/apm-tracer
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/apm-tracer"
```

## Configuration
No mandatory configuration. Optional settings are documented in the package code and examples.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.

## License
MIT License. See repo root `LICENSE`.
