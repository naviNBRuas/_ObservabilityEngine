# Anomaly Detector

> ML-based anomaly detection for time-series and log data

## Overview

The **Anomaly Detector** uses machine learning to automatically detect anomalies in metrics, logs, and traces. Learn normal baselines, detect seasonality, and alert on true anomalies while reducing false positives by 80-95%.

## Features

- **Time-series anomaly detection** — Statistical and ML-based detection
- **Baseline learning** — Automatically learn normal behavior
- **Seasonality awareness** — Handle daily, weekly patterns
- **Multi-metric correlation** — Detect anomalies across related metrics
- **Log anomaly detection** — Identify unusual log patterns
- **Predictive alerting** — Forecast future anomalies

## Algorithms

- **Statistical** — Z-score, IQR
- **Machine Learning** — Isolation Forest (Simplified)
- **Ensemble** — Combine multiple algorithms for better accuracy

## Quick Start

See [examples/basic](examples/basic) for a complete runnable program.

```go
package main

import (
	"fmt"
	time "time"

	anomalydetector "github.com/navinBRuas/_ObservabilityEngine/anomaly-detector"
)

func main() {
	// Configure the detector
	config := &anomalydetector.Config{
		Sensitivity:        anomalydetector.SensitivityMedium,
		WindowSize:          100,
		AdaptiveThresholds:  true,
	}

	detector := anomalydetector.NewAnomalyDetector(config)

	// Record metrics
	dataPoint := &anomalydetector.DataPoint{
		Timestamp: time.Now(),
		Value:     42.5,
		Labels:    map[string]string{"host": "server1"},
	}

	// Detect and update baseline
	anomaly := detector.RecordMetric("http_request_duration", dataPoint)

	if anomaly != nil {
		fmt.Printf("Anomaly detected! Severity: %s\n", anomaly.Severity)
		fmt.Printf("Deviation: %.2f\n", anomaly.Deviation)
	}
}
```

## Configuration

The detector can be configured with the `Config` struct:

```go
type Config struct {
	Sensitivity           Sensitivity
	EnableMLDetection     bool
	EnableStatistical     bool
	AdaptiveThresholds    bool
    // ...
}
```

## Versioning

Current version: **0.1.0** - See [CHANGELOG.md](CHANGELOG.md)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/anomaly-detector
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/anomaly-detector"
```

## Configuration
No mandatory configuration. Optional settings are documented in the package code and examples.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.

## License
MIT License. See repo root `LICENSE`.