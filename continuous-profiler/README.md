# Continuous Profiler

> Production profiling at scale with minimal overhead

## Overview

The **Continuous Profiler** enables always-on profiling in production environments with minimal performance impact. It captures CPU, memory, goroutine, and I/O profiles continuously, generates flame graphs, performs diff analysis, and detects performance regressions automatically.

## Features

### Profile Types
- **CPU profiling** — Identify hot code paths
- **Memory profiling** — Track allocations and leaks
- **Goroutine profiling** — Detect goroutine leaks (Go)
- **Block profiling** — Find blocking operations
- **Mutex profiling** — Identify lock contention
- **I/O profiling** — Track filesystem and network operations

### Analysis
- **Flame graphs** — Interactive visualization
- **Profile diff** — Compare profiles over time
- **Regression detection** — Automatic performance degradation alerts
- **Top-N analysis** — Identify worst offenders
- **Timeline view** — Profile history and trends

### Integration
- Language support: Go, Python, Java, Node.js, Rust, C++
- Continuous collection (< 1% overhead)
- Cloud-native (Kubernetes, containers)
- Storage: S3, GCS, local filesystem

## Quick Start

```yaml
# config.yaml
profiler:
  enabled: true
  sample_rate: 100  # Hz
  upload_interval: 60s
  
  profiles:
    - type: cpu
      enabled: true
      duration: 30s
    
    - type: memory
      enabled: true
      duration: 30s
    
    - type: goroutine
      enabled: true

storage:
  backend: s3
  bucket: "profiles-prod"
  retention: 30d
```

### Enable Profiling

```python
from continuous_profiler import Profiler

# Initialize profiler
profiler = Profiler(
    service_name="api-gateway",
    version="1.2.3",
    environment="production",
    upload_url="https://profiler.example.com"
)

# Start profiling
profiler.start()

# Your application code runs here...

# Profiler automatically collects and uploads profiles
```

### Analyze Profiles

```python
from continuous_profiler import ProfileAnalyzer

analyzer = ProfileAnalyzer()

# Get flame graph
flame_graph = analyzer.flame_graph(
    service="api-gateway",
    profile_type="cpu",
    time_range="1h"
)

# Compare profiles
diff = analyzer.compare(
    baseline="2026-01-04T10:00:00Z",
    current="2026-01-05T10:00:00Z"
)

print(f"CPU increase: {diff.cpu_delta:.2f}%")
print(f"Memory increase: {diff.memory_delta:.2f}%")
print(f"Top regressions: {diff.regressions}")
```

## Flame Graph Generation

```python
# Generate flame graph
flame_graph = profiler.generate_flame_graph(
    profile_id="abc123",
    format="svg"  # svg, html, json
)

# Save to file
with open("flame_graph.svg", "w") as f:
    f.write(flame_graph)
```

## Performance Overhead

| Profile Type | Overhead | Frequency |
|--------------|----------|-----------|
| CPU | < 1% | Continuous |
| Memory | < 0.5% | Every 60s |
| Goroutine | < 0.1% | Every 60s |
| Block | < 0.5% | Continuous |

## Versioning

Current version: **0.1.0**

See [CHANGELOG.md](CHANGELOG.md)

## License

MIT License - See [LICENSE](LICENSE)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/continuous-profiler
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/continuous-profiler"
```

## Configuration
No mandatory configuration. Optional settings are documented in the package code and examples.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.
