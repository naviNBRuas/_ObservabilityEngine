# ML Observability

> AI/ML model monitoring and performance tracking

## Overview

The **ML Observability** platform provides comprehensive monitoring for machine learning models in production. Track model drift, data quality, inference performance, feature distributions, and business metrics to ensure ML systems remain reliable and accurate.

## Features

### Model Monitoring
- **Model drift detection** — Identify when model accuracy degrades
- **Data drift detection** — Monitor input distribution changes
- **Concept drift** — Detect changes in underlying patterns
- **Prediction monitoring** — Track prediction distributions
- **Feature drift** — Monitor feature value changes

### Performance Tracking
- **Inference latency** — P50, P95, P99 latency metrics
- **Throughput** — Requests per second
- **Resource usage** — CPU, GPU, memory consumption
- **Error rates** — Failed predictions and exceptions
- **Cost tracking** — Inference costs per model/request

### Data Quality
- **Input validation** — Schema and range checking
- **Missing values** — Track missing feature values
- **Outlier detection** — Identify anomalous inputs
- **Feature correlation** — Monitor feature relationships

## Quick Start

```yaml
# config.yaml
ml_observability:
  models:
    - name: "recommendation-model"
      version: "v1.2.3"
      endpoint: "http://model-server:8080/predict"
      
      monitoring:
        drift_detection:
          enabled: true
          window: 24h
          threshold: 0.1
        
        performance:
          latency_p99_threshold: 100  # ms
          error_rate_threshold: 1.0  # %
```

### Track Predictions

```python
from ml_observability import ModelMonitor

monitor = ModelMonitor(
    model_name="recommendation-model",
    model_version="v1.2.3"
)

# Log prediction
monitor.log_prediction(
    features={"user_id": 123, "item_id": 456, "context": "homepage"},
    prediction={"score": 0.87, "rank": 1},
    ground_truth=1,  # Optional: actual outcome
    latency_ms=45
)
```

### Detect Drift

```python
# Check for model drift
drift = monitor.check_drift(window="7d")

if drift.detected:
    print(f"Drift detected! Severity: {drift.severity}")
    print(f"Features affected: {drift.affected_features}")
    print(f"Recommendation: {drift.recommendation}")
```

### Monitor Performance

```python
# Get performance metrics
metrics = monitor.get_metrics(time_range="24h")

print(f"Latency P99: {metrics.latency_p99}ms")
print(f"Throughput: {metrics.throughput_rps} req/s")
print(f"Error rate: {metrics.error_rate}%")
print(f"Model accuracy: {metrics.accuracy}%")
```

## Versioning

Current version: **0.1.0**

See [CHANGELOG.md](CHANGELOG.md)

## License

MIT License - See [LICENSE](LICENSE)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/ml-observability
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/ml-observability"
```

## Configuration
See the Configuration section above for `ml_observability` settings.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.
