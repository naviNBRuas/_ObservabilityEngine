# Data Retention Manager

> Automated data lifecycle and tiering management

## Overview

The **Data Retention Manager** automates data lifecycle management for observability data. Implement intelligent tiering (hot/warm/cold storage), enforce retention policies, optimize compression, and reduce storage costs while maintaining data accessibility.

## Features

### Data Persistence
- **File-based Storage**: Persist data to disk using `StoragePath` configuration.
- **State Recovery**: Automatically loads policies and metadata on restart.

### Compression
- **Gzip Support**: Transparently compress data to save space.
- **Configurable**: Set compression levels and thresholds.

### Data Tiering
- **Hot storage** — Recent, frequently accessed data (SSD)
- **Warm storage** — Older, occasionally accessed data (HDD)
- **Cold storage** — Archive data (S3, Glacier)
- **Automatic tiering** — Move data based on age and access patterns

### Retention Policies
- **Time-based retention** — Delete data after X days
- **Size-based retention** — Keep only last X GB
- **Importance-based** — Retain critical data longer
- **Compliance-aware** — Meet regulatory requirements

## Quick Start

### Go Usage

```go
package main

import (
	"fmt"
	"time"
	"github.com/navinBRuas/_ObservabilityEngine/data-retention-manager"
)

func main() {
	// Configure the manager
	config := retention.Config{
		StoragePath:           "./data", // Enable persistence
		HotRetentionDays:      7,
		WarmRetentionDays:     30,
		EnableAutoTiering:     true,
		AutoTierCheckInterval: 1 * time.Hour,
		EnableCompression:     true, // Enable Gzip compression
		CompressionLevel:      6,
	}

	// Create manager
	manager, err := retention.NewRetentionManager(config)
	if err != nil {
		panic(err)
	}
	defer manager.Shutdown()

	// Store data
	data := map[string]interface{}{
		"metric_name": "cpu_usage",
		"value":       42.5,
		"tags":        map[string]string{"host": "server-1"},
	}
	
dp, err := manager.StoreData("metrics", "agent-1", data)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Stored data ID: %s (Compressed: %v)\n", dp.ID, dp.Compressed)

	// Retrieve data
	retrieved, err := manager.GetData(dp.ID)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Retrieved: %v\n", retrieved)
	
	// Get stats
	stats := manager.GetTieringStats()
	fmt.Printf("Total items: %d\n", stats["total_data_points"])
}
```

## Versioning

Current version: **0.1.0**

See [CHANGELOG.md](CHANGELOG.md)

## License

MIT License - See [LICENSE](LICENSE)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/data-retention-manager
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/data-retention-manager"
```

## Configuration
No mandatory configuration. Optional settings are documented in the package code and examples.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.