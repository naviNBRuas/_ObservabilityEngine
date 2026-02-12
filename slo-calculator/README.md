# SLO Calculator

A high-performance, production-ready Go library and microservice for Service Level Objective (SLO) tracking, error budget calculation, and burn rate alerting.

## Features

- **SLO Types supported**:
  - **Availability**: Percentage of successful requests.
  - **Latency**: Percentage of requests below a specified threshold.
- **Error Budget Management**: Automatically tracks remaining budget based on target.
- **Burn Rate Alerting**: Detects critical (fast burn) and warning (slow burn) states.
- **Sliding Window**: Built-in time window management (auto-trimming old data).
- **Thread-safe**: Designed for concurrent use.
- **HTTP API**: Ready-to-deploy microservice for remote SLO tracking.

## Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/slo-calculator
```

## Library Usage

```go
package main

import (
    "fmt"
    "time"
    "github.com/navinBRuas/_ObservabilityEngine/slo-calculator"
)

func main() {
    calc := slocalculator.NewCalculator()

    // Define an Availability SLO (99.9% target over 30 days)
    calc.DefineSLO(slocalculator.SLOConfig{
        Name:   "api-uptime",
        Type:   slocalculator.AvailabilitySLO,
        Target: 99.9,
        Window: 30 * 24 * time.Hour,
    })

    // Record a successful event
    calc.RecordSLI("api-uptime", &slocalculator.SLI{
        Timestamp: time.Now(),
        Success:   true,
    })

    // Check status
    slo, _ := calc.GetSLO("api-uptime")
    fmt.Printf("Current Availability: %.4f%%\n", slo.CurrentAvailability)
    fmt.Printf("Error Budget Remaining: %.2f%%\n", slo.BudgetRemaining * 100)
}
```

## Running the Server

The project includes a standalone HTTP server.

### Build and Run

```bash
make build
./bin/server
```

The server listens on `:8080`.

### API Endpoints

#### 1. Define SLO

**POST** `/slo`

```json
{
  "name": "payment-api-latency",
  "type": "latency",
  "target": 99.0,
  "window_seconds": 3600,
  "latency_threshold": "200ms"
}
```

#### 2. Record SLI

**POST** `/sli?name=payment-api-latency`

```json
{
  "latency": "150ms"
}
```

(For availability SLOs, use `{"success": true}`)

#### 3. Get Status

**GET** `/status?name=payment-api-latency`

Response:
```json
{
  "Name": "payment-api-latency",
  "Type": "latency",
  "Target": 99,
  "Window": 3600000000000,
  "LatencyThreshold": 200000000,
  "ErrorBudget": 0.01,
  "BudgetRemaining": 1,
  "CurrentAvailability": 100,
  "BurnRate": 0,
  "Status": "healthy"
}
```

## Metrics

Prometheus metrics are available at `/metrics`.

## Testing

Run unit tests:

```bash
make test
```

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/slo-calculator
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/slo-calculator"
```

## Configuration

SLO Calculator is configured programmatically via `slocalculator.SLOConfig`.
Use the HTTP server for remote SLO tracking.

## Version

Current version: **0.1.0** (see `VERSION.md`).

## Changelog

See `CHANGELOG.md` for release history.

## License

MIT License - See [LICENSE](LICENSE).