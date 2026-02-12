# Alert Fatigue Reducer

> Signal-to-noise optimization engine for intelligent alert management and noise reduction

## Overview

The **Alert Fatigue Reducer** is an intelligent alerting system (Go module) that combats alert fatigue by reducing noise, correlating related alerts, and ensuring that only actionable, high-value alerts reach on-call engineers.

## Features

- **Alert deduplication** — Merge identical or similar alerts based on configurable fingerprints.
- **Correlation engine** — Group related alerts (e.g., by service or similarity).
- **Priority scoring** — Rank alerts by business impact and severity using configurable weights.
- **Intelligent routing** — Route alerts to the right destination based on rules.
- **Suppression** — Silence alerts during maintenance windows or for known issues (via configuration).

## Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/alert-fatigue-reducer
```

## Quick Start

### Configuration

Create a `config.yaml` file:

```yaml
reducer:
  enabled: true

deduplication:
  enabled: true
  window: 5m
  fingerprint_fields:
    - alertname
    - service
    - severity

correlation:
  enabled: true
  max_group_size: 10
  window: 10m

priority:
  enabled: true
  factors:
    severity_weight: 1.0
    business_impact_weight: 1.0
  severity_scores:
    critical: 10
    warning: 5
  business_impact:
    payment_service: 10

routing:
  default_destination: "slack-general"
  rules:
    - name: "critical_payments"
      match:
        severity: "critical"
        service: "payment_service"
      destination: "pagerduty-payments"
```

### Go Usage

```go
package main

import (
    "fmt"
    "log"
    "time"

    "github.com/navinBRuas/_ObservabilityEngine/alert-fatigue-reducer"
)

func main() {
    // Load configuration
    config, err := reducer.LoadConfig("config.yaml")
    if err != nil {
        log.Fatal(err)
    }

    // Initialize reducer
    r := reducer.NewAlertFatigueReducer(*config)

    // Create an alert
    alert := &reducer.Alert{
        Name:      "HighCPUUsage",
        Severity:  "critical",
        Source:    "prometheus",
        Timestamp: time.Now(),
        Labels: map[string]string{
            "service": "payment_service",
            "host":    "server-01",
        },
    }

    // Process alert
    // This will deduplicate, correlate, calculate priority, and route the alert.
    processedAlert := r.ProcessAlert(alert)

    if processedAlert.IsDuplicate {
        fmt.Println("Alert is a duplicate or suppressed")
        return
    }

    fmt.Printf("Alert Processed!\n")
    fmt.Printf("Priority Score: %d\n", processedAlert.Priority)
    fmt.Printf("Destination: %s\n", processedAlert.Destination)
    fmt.Printf("Group ID: %s\n", processedAlert.GroupID)
}
```

## Development

### Test

```bash
make test
```

### Build

```bash
make build
```

## License

MIT License

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/alert-fatigue-reducer
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/alert-fatigue-reducer"
```

## Configuration
No mandatory configuration. Optional settings are documented in the package code and examples.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.

```