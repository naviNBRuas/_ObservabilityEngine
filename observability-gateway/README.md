# Observability Gateway

> Universal data ingestion gateway with protocol translation

## Overview

The **Observability Gateway** provides a unified ingestion point for all observability data. Protocol translation, data routing, filtering, rate limiting, multi-tenant ingestion, and buffering for reliable data collection.

## Features

- **Protocol support** — OTLP, Prometheus, StatsD, Graphite, InfluxDB, JSON
- **Data routing** — Route data to multiple backends
- **Data transformation** — Filter, enrich, aggregate data in-flight
- **Rate limiting** — Per-tenant rate limits
- **Buffering** — Handle downstream outages
- **Multi-tenancy** — Tenant isolation and quotas

## Quick Start

```yaml
# config.yaml
gateway:
  receivers:
    - protocol: otlp
      port: 4317
    - protocol: prometheus
      port: 9090
    - protocol: statsd
      port: 8125
  
  processors:
    - type: batch
      batch_size: 1000
    - type: filter
      drop_metrics: [".*_debug"]
  
  exporters:
    - type: prometheus
      endpoint: "http://prometheus:9090"
    - type: s3
      bucket: "observability-backup"
```

## Data Flow

```
Clients → Gateway → [Processing] → Backends
          ↓
      Buffering
```

## Versioning

Current version: **0.1.0** - See [CHANGELOG.md](CHANGELOG.md)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/observability-gateway
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/observability-gateway"
```

## Configuration
See the Configuration section above for `gateway` settings.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.

## License
MIT License. See repo root `LICENSE`.
