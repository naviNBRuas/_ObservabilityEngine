# Infrastructure Monitor

> Comprehensive host, container, and Kubernetes monitoring

## Overview

The **Infrastructure Monitor** is a Go library that provides deep visibility into infrastructure health and performance. Monitor hosts, containers, and Kubernetes clusters with auto-discovery and real-time metrics.

## Features

### Monitoring Targets
- **Host monitoring** — CPU, memory, disk, network for physical/virtual machines
- **Container monitoring** — Docker metrics and events
- **Kubernetes** — Pods, nodes, and cluster health
- **Process monitoring** — Per-process CPU, memory, I/O metrics

### Metrics
- **System metrics** — CPU, memory, disk, network, load average
- **Container metrics** — Resource usage, limits, status
- **Kubernetes metrics** — Cluster stats, node readiness, pod status
- **Process metrics** — CPU, memory, I/O, status

## Quick Start

### Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/infrastructure-monitor
```

### Usage

```go
package main

import (
	"fmt"
	time "time"
	
	"github.com/navinBRuas/_ObservabilityEngine/infrastructure-monitor/infra"
)

func main() {
	config := infra.Config{
		EnableHostMonitoring:       true,
		EnableContainerMonitoring:  true,
		EnableKubernetesMonitoring: true, // Requires KubeConfig or in-cluster config
		TrackProcesses:             true,
		MetricsInterval:            10 * time.Second,
	}

	monitor, err := infra.NewInfrastructureMonitor(config)
	if err != nil {
		panic(err)
	}
	defer monitor.Shutdown()

	// Give some time for collection
	time.Sleep(2 * time.Second)

	// Get Host Metrics
	hosts := monitor.ListHosts()
	for _, host := range hosts {
		fmt.Printf("Host: %s\n", host.Hostname)
		fmt.Printf("  CPU Usage: %.2f%%\n", host.CPUUsage)
		fmt.Printf("  Memory Usage: %.2f%%\n", host.MemoryPercent)
		fmt.Printf("  Uptime: %s\n", host.Uptime)
	}

	// Get Inventory
	inventory := monitor.GetResourceInventory()
	fmt.Printf("Inventory: %+v\n", inventory)
}
```

## Configuration

The `Config` struct allows customizing the monitor:

```go
type Config struct {
	// Host monitoring
	EnableHostMonitoring     bool
	TrackCPU                 bool
	TrackMemory              bool
	TrackDisk                bool
	TrackNetwork             bool
	TrackProcesses           bool
	
	// Container monitoring
	EnableContainerMonitoring bool
	DockerSocketPath         string
	
	// Kubernetes monitoring
	EnableKubernetesMonitoring bool
	KubeConfig               string
	
	// Collection
	MetricsInterval          time.Duration
	ProcessSampling          bool
	ProcessSamplingRate      float64
	
	// Auto-discovery
	EnableAutoDiscovery      bool
	DiscoveryInterval        time.Duration
}
```

## Dependencies

- [gopsutil](https://github.com/shirou/gopsutil) for system metrics
- [client-go](https://github.com/kubernetes/client-go) for Kubernetes integration

## Versioning

Current version: **0.1.0**

See [CHANGELOG.md](CHANGELOG.md)

## License

MIT License

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/infrastructure-monitor
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/infrastructure-monitor"
```

## Configuration
See the Configuration section above for `Config` settings.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.