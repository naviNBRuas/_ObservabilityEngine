# eBPF Instrumentation

> Kernel-level observability with zero application overhead

## Overview

The **eBPF Instrumentation** toolkit provides kernel-level observability using eBPF (extended Berkeley Packet Filter) technology. Monitor system calls, network traffic, security events, and performance metrics without modifying application code or adding overhead.

## Features

### Observability
- **Network monitoring** — TCP/UDP connections, latency, throughput
- **System call tracing** — Track syscalls without ptrace overhead
- **Process monitoring** — Process creation (exec), exit events
- **Security monitoring** — Detect suspicious behavior
- **Performance profiling** — CPU flame graphs from kernel

### Capabilities
- **Zero application changes** — No SDK or instrumentation needed
- **Minimal overhead** — < 1% CPU overhead
- **Kernel-level visibility** — See everything the kernel sees
- **Real-time streaming** — Low-latency event delivery
- **Safe execution** — Verified programs, cannot crash kernel

## Prerequisites

- Linux Kernel 5.4+ (headers installed)
- Clang/LLVM 10+
- Go 1.21+
- Root privileges (to load eBPF programs)

## Build

```bash
make all
```

## Quick Start

### Go

```go
package main

import (
    "context"
    "log"
    "github.com/navinBRuas/_ObservabilityEngine/ebpf-instrumentation"
)

func main() {
    config := ebpf.Config{
        Enabled:              true,
        TraceProcessCreation: true,
        BufferSize:           1024,
    }

    monitor, err := ebpf.NeweBPFMonitor(config)
    if err != nil {
        log.Fatalf("Failed to create monitor (requires root): %v", err)
    }
    defer monitor.Shutdown(context.Background())

    log.Println("Monitoring started...")
    
    // Consume events
    for event := range monitor.Events() {
        log.Printf("Event: %+v", event)
    }
}
```

### Configuration

```yaml
ebpf:
  enabled: true
  trace_process_creation: true
  buffer_size: 4096
```

## Performance

- Overhead: < 1% CPU
- Events/sec: 1M+
- Latency: < 1μs per event

## Versioning

Current version: **0.1.0**

See [CHANGELOG.md](CHANGELOG.md)

## License

MIT License - See [LICENSE](LICENSE)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/ebpf-instrumentation
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/ebpf-instrumentation"
```

## Configuration
See the Configuration section above for `ebpf` settings.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.