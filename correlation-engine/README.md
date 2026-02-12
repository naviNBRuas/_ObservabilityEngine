# Correlation Engine

> Intelligent cross-signal correlation and root cause analysis

## Overview

The **Correlation Engine** automatically correlates metrics, logs, and traces to identify root causes, detect patterns, map dependencies, and provide actionable insights for faster incident resolution.

## Features

- **Automatic correlation** — Connect related signals across metrics, logs, traces
- **Root cause analysis** — Identify probable root causes of issues
- **Dependency mapping** — Visualize service dependencies and impact
- **Pattern detection** — Recognize recurring issue patterns
- **Impact analysis** — Understand cascading effects of failures
- **Anomaly correlation** — Link anomalies across different data sources

## Quick Start

```go
package main

import (
	"fmt"
	"time"
	"github.com/navinBRuas/_ObservabilityEngine/correlation-engine/correlation"
)

func main() {
	// Initialize engine
	config := correlation.Config{
		EnableAutoCorrelation: true,
		TimeWindowSize:        5 * time.Minute,
	}
	engine := correlation.NewCorrelationEngine(config)

	// Add signals
	err := engine.AddSignal(&correlation.Signal{
		ID:        "sig_1",
		Name:      "cpu_high",
		Source:    "web-server-01",
		Timestamp: time.Now(),
		Value:     95.0,
		Tags:      map[string]string{"env": "prod"},
	})
	if err != nil {
		panic(err)
	}

	// Analyze
	analysis := engine.AnalyzeRootCause(
		"inc_123",
		"performance_degradation",
		[]*correlation.Signal{ /* ... list of signals ... */ },
	)

	fmt.Printf("Root cause confidence: %.2f\n", analysis.OverallConfidence)
}
```

## Correlation Strategies

- **Time-based** — Events occurring in temporal proximity
- **Service-based** — Related via service dependency graph
- **Metric-based** — Correlated metric patterns
- **Trace-based** — Shared trace context
- **Log-based** — Shared correlation IDs

## Versioning

Current version: **0.1.0** - See [CHANGELOG.md](CHANGELOG.md)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/correlation-engine
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/correlation-engine"
```

## Configuration
No mandatory configuration. Optional settings are documented in the package code and examples.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.

## License
MIT License. See repo root `LICENSE`.
