# Observability SDK

> Multi-language client instrumentation libraries for seamless observability integration

## Overview

The **Observability SDK** provides production-ready client libraries for instrumenting applications across multiple programming languages. Built on OpenTelemetry standards with enhanced features, it offers automatic instrumentation, manual instrumentation APIs, and zero-config setup for popular frameworks.

## Features

### Core Capabilities
- **Auto-instrumentation** — Zero-code instrumentation for popular frameworks
- **Manual instrumentation** — Fine-grained control with clean APIs
- **Multi-language support** — Go, Python, Java, Node.js, Rust, .NET, Ruby, PHP
- **OpenTelemetry compatible** — Full OTLP support
- **Batteries included** — Metrics, traces, and logs in one SDK
- **Performance optimized** — < 1% overhead, async collection

### Framework Support
- **Web frameworks** — Express, Flask, Django, Gin, Spring Boot, FastAPI
- **Databases** — PostgreSQL, MySQL, MongoDB, Redis, Elasticsearch
- **Message queues** — Kafka, RabbitMQ, SQS, Pub/Sub
- **HTTP clients** — Built-in client instrumentation
- **gRPC** — Automatic span creation for RPC calls

### Features
- Context propagation across services
- Baggage and metadata support
- Sampling strategies
- Custom span attributes
- Error tracking
- Performance profiling hooks

## Quick Start

### Python

```bash
pip install observability-sdk
```

```python
from observability_sdk import init_observability

# One-line initialization
init_observability(
    service_name="my-service",
    endpoint="http://collector:4317",
    auto_instrument=True
)

# Your application code runs here
# All HTTP, database, and framework calls are automatically instrumented
```

### Auto-Instrumentation

```python
from observability_sdk.auto import instrument

# Auto-instrument all supported libraries
instrument()

# Start your application - instrumentation is automatic
from flask import Flask
app = Flask(__name__)

@app.route('/api/users')
def get_users():
    # This request is automatically traced, logged, and metered
    return {"users": []}
```

### Manual Instrumentation

```python
from observability_sdk import tracer, meter, logger

# Tracing
with tracer.start_span("process_order") as span:
    span.set_attribute("order_id", order_id)
    span.set_attribute("user_id", user_id)
    result = process_order(order_id)
    span.set_attribute("status", "success")

# Metrics
counter = meter.create_counter("orders.processed")
counter.add(1, {"status": "success", "payment_method": "card"})

histogram = meter.create_histogram("order.processing_time")
histogram.record(duration_ms, {"order_type": "standard"})

# Logging
logger.info("Order processed", extra={
    "order_id": order_id,
    "user_id": user_id,
    "amount": 99.99
})
```

### Go

```go
import sdk "github.com/navinBRuas/_ObservabilityEngine/observability-sdk"

func main() {
    // Initialize SDK
    sdk.Init(sdk.Config{
        ServiceName: "my-service",
        Endpoint:    "http://collector:4317",
        AutoInstrument: true,
    })
    defer sdk.Shutdown()
    
    // Your application code
    http.HandleFunc("/api/users", getUsersHandler)
    http.ListenAndServe(":8080", nil)
}

// Manual span
func processOrder(ctx context.Context, orderID string) error {
    ctx, span := sdk.Tracer.Start(ctx, "process_order")
    defer span.End()
    
    span.SetAttributes(sdk.Attribute("order_id", orderID))
    
    // Business logic
    return nil
}
```

### Java

```java
import io.observability.sdk.ObservabilitySDK;
import io.observability.sdk.Tracer;

public class MyApp {
    public static void main(String[] args) {
        // Initialize SDK
        ObservabilitySDK.init(
            ObservabilityConfig.builder()
                .serviceName("my-service")
                .endpoint("http://collector:4317")
                .autoInstrument(true)
                .build()
        );
        
        // Your application
        SpringApplication.run(MyApp.class, args);
    }
}

// Manual instrumentation
@WithSpan
public void processOrder(String orderId) {
    Span span = Tracer.getCurrentSpan();
    span.setAttribute("order_id", orderId);
    // Business logic
}
```

### Node.js

```javascript
const { init } = require('observability-sdk');

// Initialize
init({
  serviceName: 'my-service',
  endpoint: 'http://collector:4317',
  autoInstrument: true
});

// Express app is automatically instrumented
const express = require('express');
const app = express();

app.get('/api/users', (req, res) => {
  // Automatically traced and logged
  res.json({ users: [] });
});
```

## Configuration

```yaml
# observability.yaml
sdk:
  service_name: "my-service"
    service_version: "0.1.0"
  environment: "production"
  
  # Collector endpoint
  endpoint: "http://collector:4317"
  protocol: "grpc"  # grpc or http
  
  # Auto-instrumentation
  auto_instrument:
    enabled: true
    frameworks:
      - flask
      - django
      - sqlalchemy
      - redis
      - requests
  
  # Tracing
  tracing:
    enabled: true
    sampling_rate: 0.1
    max_spans_per_trace: 1000
  
  # Metrics
  metrics:
    enabled: true
    export_interval: 60s
    default_labels:
      environment: "production"
      region: "us-west-2"
  
  # Logging
  logging:
    enabled: true
    level: "info"
    structured: true
    correlation: true  # Correlate logs with traces
```

## Supported Integrations

### Web Frameworks
- Python: Flask, Django, FastAPI, Tornado, Pyramid
- Go: Gin, Echo, Chi, net/http
- Java: Spring Boot, Micronaut, Quarkus
- Node.js: Express, Koa, Fastify, NestJS
- .NET: ASP.NET Core
- Ruby: Rails, Sinatra
- PHP: Laravel, Symfony

### Databases
- SQL: PostgreSQL, MySQL, MSSQL, Oracle
- NoSQL: MongoDB, Cassandra, DynamoDB
- Cache: Redis, Memcached
- Search: Elasticsearch, Solr

### Message Queues
- Kafka, RabbitMQ, AWS SQS, Google Pub/Sub, Azure Service Bus

### Cloud SDKs
- AWS SDK, GCP SDK, Azure SDK

## Performance

| Operation | Overhead | Memory |
|-----------|----------|--------|
| Span creation | < 1μs | 1KB |
| Metric recording | < 0.5μs | < 1KB |
| Log correlation | < 0.1μs | Negligible |
| Total app overhead | < 1% | < 50MB |

## Advanced Features

### Context Propagation

```python
# Automatically propagates trace context across HTTP calls
import requests
from observability_sdk import tracer

with tracer.start_span("api_call"):
    # Trace context automatically injected in headers
    response = requests.get("https://api.example.com/data")
```

### Custom Metrics

```python
from observability_sdk import meter

# Custom business metrics
revenue_counter = meter.create_counter("business.revenue")
revenue_counter.add(99.99, {"product": "premium", "currency": "USD"})

# SLI metrics
latency_histogram = meter.create_histogram("http.server.duration")
latency_histogram.record(request_duration_ms)
```

### Error Tracking

```python
from observability_sdk import tracer

with tracer.start_span("risky_operation") as span:
    try:
        result = risky_function()
    except Exception as e:
        span.record_exception(e)
        span.set_status("error", str(e))
        raise
```

## Versioning

Current version: **0.1.0**

See [CHANGELOG.md](CHANGELOG.md)

## License

MIT License - See [LICENSE](LICENSE)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/observability-sdk
```

## Usage

```go
import sdk "github.com/navinBRuas/_ObservabilityEngine/observability-sdk"
```

## Configuration

The SDK supports YAML configuration and programmatic configuration via `sdk.Config`.
Set `service_name`, `service_version`, endpoints, and auto-instrumentation options.

## Version

Current version: **0.1.0** (see `VERSION.md`).

## Changelog

See `CHANGELOG.md` for release history.

## License

MIT License - See [LICENSE](LICENSE).
