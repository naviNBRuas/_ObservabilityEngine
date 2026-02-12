# Log Normalization

> Structured logging framework with schema enforcement for consistent log ingestion

## Overview

The **Log Normalization** engine provides a production-ready system for parsing, validating, and transforming logs from diverse sources into a consistent structured format. It enforces schemas, extracts fields, enriches data, and ensures downstream systems receive clean, standardized log events.

## Features

### Core Capabilities
- **Multi-format parsing** — JSON, syslog, CEF, Apache, Nginx, custom formats
- **Schema validation** — Enforce required fields and data types
- **Field extraction** — Regex, grok patterns, JSON path, structured parsing
- **Data enrichment** — Add geolocation, user agent parsing, lookups
- **Pipeline transformations** — Filter, rename, cast, mask, aggregate
- **High throughput** — Process 100k+ logs per second per node

### Parsers
- JSON logs (with nested field extraction)
- Syslog (RFC3164, RFC5424)
- Common Event Format (CEF)
- Apache/Nginx access logs
- Custom regex patterns
- Multiline log aggregation

### Transformations
- Field renaming and aliasing
- Type casting (string, int, float, bool, timestamp)
- Field masking (PII redaction)
- Timestamp normalization
- Conditional transformations
- Custom processors

### Validation
- Required field enforcement
- Type checking
- Value range validation
- Regex pattern matching
- Custom validation rules

## Architecture

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│ Log Sources  │────▶│   Parsers    │────▶│  Validators  │
│ (Raw Logs)   │     │  (Extract)   │     │  (Enforce)   │
└──────────────┘     └──────────────┘     └──────────────┘
                                                  │
                                                  ▼
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│   Outputs    │◀────│  Enrichers   │◀────│ Transformers │
│ (Normalized) │     │  (Augment)   │     │  (Process)   │
└──────────────┘     └──────────────┘     └──────────────┘
```

## Installation

### As a Dependency

```bash
# As Git submodule
git submodule add https://github.com/navinBRuas/_ObservabilityEngine.git/log-normalization

# Or copy into your project
cp -r log-normalization/ your-project/deps/
```

### Standalone

```bash
cd log-normalization/
make build
./bin/log-normalizer --config config.yaml
```

## Quick Start

### Configuration

```yaml
# config.yaml
input:
  type: file  # file, tcp, udp, http, kafka
  path: /var/log/app/*.log
  format: json

parser:
  type: json
  timestamp_field: "@timestamp"
  message_field: "message"

schema:
  required_fields:
    - timestamp
    - level
    - message
    - service
  
  field_types:
    timestamp: timestamp
    level: string
    status_code: int
    duration_ms: float

transformations:
  - type: rename
    from: "log_level"
    to: "level"
  
  - type: cast
    field: "status_code"
    to_type: int
  
  - type: mask
    field: "credit_card"
    pattern: "\\d{4}-\\d{4}-\\d{4}-\\d{4}"
    replacement: "****-****-****-****"

output:
  type: elasticsearch
  endpoint: "http://localhost:9200"
  index: "logs-normalized"
```

### Basic Usage

#### Python

```python
from log_normalization import LogNormalizer, LogSchema

# Define schema
schema = LogSchema(
    required_fields=["timestamp", "level", "message"],
    field_types={
        "timestamp": "timestamp",
        "level": "string",
        "status_code": "int"
    }
)

# Initialize normalizer
normalizer = LogNormalizer(schema=schema)

# Process log
raw_log = '{"time": "2026-01-05T10:00:00Z", "lvl": "info", "msg": "Request processed"}'
normalized = normalizer.normalize(raw_log)

print(normalized)
# {
#   "timestamp": "2026-01-05T10:00:00Z",
#   "level": "info",
#   "message": "Request processed"
# }
```

#### Go

```go
import (
  normalizer "github.com/navinBRuas/_ObservabilityEngine/log-normalization/go"
)

func main() {
    // Load configuration
    config := normalizer.LoadConfig("config.yaml")
    
    // Create normalizer
    norm := normalizer.New(config)
    
    // Process log
    rawLog := `{"time": "2026-01-05T10:00:00Z", "lvl": "info", "msg": "Request processed"}`
    normalized, err := norm.Normalize(rawLog)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Println(normalized)
}
```

### Pipeline Processing

```yaml
# pipeline.yaml
pipeline:
  - name: parse_json
    type: parser
    parser: json
  
  - name: extract_timestamp
    type: extractor
    field: "@timestamp"
    pattern: "\\d{4}-\\d{2}-\\d{2}T\\d{2}:\\d{2}:\\d{2}"
  
  - name: normalize_level
    type: transformer
    field: level
    mapping:
      DEBUG: debug
      INFO: info
      WARN: warning
      ERROR: error
  
  - name: add_tags
    type: enricher
    tags:
      - environment: production
      - pipeline: log-normalization
  
  - name: validate
    type: validator
    schema: ./schemas/log-schema.json
```

## API Reference

### Core Components

#### `LogNormalizer`
Main entry point for log normalization.

```python
normalizer = LogNormalizer(
    schema: LogSchema,
    transformations: List[Transformation] = None,
    enrichers: List[Enricher] = None
)

normalized = normalizer.normalize(raw_log: str) -> Dict
```

#### `LogSchema`
Defines the structure and validation rules.

```python
schema = LogSchema(
    required_fields: List[str],
    field_types: Dict[str, str],
    validators: List[Validator] = None
)
```

#### `Transformation`
Applies field transformations.

```python
transformation = Transformation(
    type: str,  # rename, cast, mask, filter, etc.
    field: str,
    **options
)
```

## Parsers

### JSON Parser

```yaml
parser:
  type: json
  timestamp_field: "@timestamp"
  flatten_nested: true
  max_depth: 5
```

### Syslog Parser

```yaml
parser:
  type: syslog
  format: rfc5424  # or rfc3164
  facility_field: "facility"
  severity_field: "severity"
```

### Regex Parser

```yaml
parser:
  type: regex
  pattern: '^(?P<timestamp>\S+) (?P<level>\w+) (?P<message>.*)$'
  timestamp_format: "%Y-%m-%d %H:%M:%S"
```

### Grok Parser

```yaml
parser:
  type: grok
  patterns:
    - "%{COMMONAPACHELOG}"
    - "%{COMBINEDAPACHELOG}"
```

## Performance

### Benchmarks

| Parser Type | Throughput | CPU Usage | Memory |
|-------------|-----------|-----------|--------|
| JSON | 150k/sec | 1 core | 512MB |
| Syslog | 200k/sec | 1 core | 256MB |
| Regex | 80k/sec | 2 cores | 512MB |
| Grok | 50k/sec | 2 cores | 1GB |

### Optimization Tips

1. **Use JSON when possible** — Fastest parser
2. **Minimize transformations** — Each adds overhead
3. **Batch processing** — Process logs in batches of 100-1000
4. **Pre-compile patterns** — Regex and grok patterns cached
5. **Limit enrichment** — External lookups add latency

## Development

### Build

```bash
make build
```

### Test

```bash
make test
```

### Run locally

```bash
make run
```

### Docker

```bash
docker build -t log-normalization:latest .
docker run -v $(pwd)/config.yaml:/config.yaml log-normalization:latest
```

## Schema Examples

### Basic Schema

```json
{
  "version": "1.0",
  "required_fields": ["timestamp", "level", "message"],
  "field_types": {
    "timestamp": "timestamp",
    "level": "string",
    "message": "string",
    "user_id": "string",
    "status_code": "int",
    "duration_ms": "float"
  },
  "validators": {
    "level": {
      "allowed_values": ["debug", "info", "warning", "error", "critical"]
    },
    "status_code": {
      "min": 100,
      "max": 599
    }
  }
}
```

## Examples

- [JSON log parsing](examples/json_parsing.py)
- [Syslog normalization](examples/syslog_normalization.py)
- [Custom transformations](examples/custom_transforms.py)
- [PII masking](examples/pii_masking.py)
- [Pipeline configuration](examples/pipeline/)

## Versioning

Current version: **0.1.0**

See [CHANGELOG.md](CHANGELOG.md) for version history.

## License

MIT License - See [LICENSE](LICENSE) for details.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development guidelines.

## Support

- Issues: [GitHub Issues](https://github.com/navinBRuas/_ObservabilityEngine/issues)
- Discussions: [GitHub Discussions](https://github.com/navinBRuas/_ObservabilityEngine/discussions)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/log-normalization
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/log-normalization"
```

## Configuration
See the Configuration section above for `config.yaml` settings.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.

## License
MIT License. See repo root `LICENSE`.
