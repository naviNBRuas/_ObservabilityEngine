# Cost Attribution Engine

> Infrastructure cost tracking and optimization

## Overview

The **Cost Attribution Engine** provides comprehensive cost tracking, allocation, and optimization for cloud infrastructure and observability systems. Track costs per service, team, environment, and feature. Get actionable recommendations to reduce spending while maintaining performance.

## Features

### Cost Tracking
- **Per-service attribution** — Cost breakdown by service
- **Team/project allocation** — Chargeback and showback
- **Resource-level tracking** — Compute, storage, network, observability
- **Tag-based allocation** — Flexible cost grouping
- **Multi-cloud support** — AWS, GCP, Azure

### Analysis
- **Cost anomaly detection** — Identify unexpected spending spikes
- **Trend analysis** — Historical cost trends and forecasting
- **Optimization recommendations** — Actionable cost-saving suggestions
- **Budget tracking** — Monitor budgets and set alerts
- **What-if scenarios** — Model cost changes


### Usage (Go)

```go
package main

import (
	"fmt"
	"github.com/navinBRuas/_ObservabilityEngine/cost-attribution-engine"
)

func main() {
	// Initialize the engine
	config := costing.Config{
		BillingCurrency:    "USD",
		ComputeHourlyRate:  0.05,
		StorageMonthlyRate: 0.023,
	}
	engine := costing.NewCostAttributionEngine(config)

	// Register services
	engine.RegisterService("api-gateway", "platform-team", "founder@nbr.company")
	engine.RegisterService("auth-service", "security-team", "founder@nbr.company")

	// Record resource usage
	resource := &costing.ResourceCost{
		ResourceType: "compute",
		Usage:        720, // 720 hours
	}
	engine.RecordResourceUsage("api-gateway", resource)

	// Allocate shared costs
	allocations := map[string]float64{
		"auth-service": 50.0,
	}
	engine.AllocateCost("api-gateway", allocations, "proportional")

	// Get cost breakdown
	breakdown := engine.GetCostBreakdown()

	fmt.Printf("Total Cost: $%.2f\n", breakdown.TotalCost)
	for _, service := range breakdown.Services {
		fmt.Printf("Service: %s\n", service.ServiceName)
		fmt.Printf("  Direct Cost: $%.2f\n", service.DirectCost)
		fmt.Printf("  Allocated Cost: $%.2f\n", service.AllocatedCost)
		fmt.Printf("  Total: $%.2f\n", service.Cost)
	}

	// Check for recommendations
	for _, rec := range breakdown.Recommendations {
		fmt.Printf("Recommendation: %s (Savings: $%.2f)\n", rec.Title, rec.PotentialSavings)
	}
}
```

## Versioning

Current version: **0.1.0**

See [CHANGELOG.md](CHANGELOG.md)

## License

MIT License - See [LICENSE](LICENSE)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/cost-attribution-engine
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/cost-attribution-engine"
```

## Configuration
No mandatory configuration. Optional settings are documented in the package code and examples.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.
