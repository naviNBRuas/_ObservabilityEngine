# Real User Monitoring (RUM)

> Frontend observability and user experience monitoring

## Overview

**Real User Monitoring** captures actual user experiences in web browsers and mobile apps. Track page load times, user interactions, JavaScript errors, and Core Web Vitals to optimize frontend performance.

## Features

- **Page load metrics** — DOM load, first paint, time to interactive
- **Core Web Vitals** — LCP, FID, CLS tracking
- **User session tracking** — Complete session replay capability
- **JavaScript error tracking** — Stack traces with source maps
- **AJAX/Fetch monitoring** — API call performance from browser
- **User journey analytics** — Track user flows and drop-offs

## Quick Start

```html
<script src="https://cdn.observability.com/rum.js"></script>
<script>
  RUM.init({
    applicationId: 'my-app',
    endpoint: 'https://rum.observability.com',
    sessionRecording: true
  });
</script>
```

## Metrics Collected

- **Performance** — Page load, resource timing, navigation timing
- **Vitals** — LCP (< 2.5s), FID (< 100ms), CLS (< 0.1)
- **Errors** — JS exceptions, unhandled promise rejections
- **User** — Sessions, page views, custom events

## Versioning

Current version: **0.1.0** - See [CHANGELOG.md](CHANGELOG.md)

## Backend Usage (Go)

The `rum` package provides a collector for handling RUM data on the server side.

```go
package main

import (
	"context"
	"log"
	"time"

	"github.com/navinBRuas/_ObservabilityEngine/real-user-monitoring/rum"
)

// ExampleExporter implements rum.Exporter
type ExampleExporter struct{}

func (e *ExampleExporter) Export(ctx context.Context, data rum.ExportData) error {
	log.Printf("Exporting %d page views, %d events", len(data.PageMetrics), len(data.Events))
	return nil
}

func main() {
	config := rum.Config{
		ApplicationID:      "my-app",
		Enabled:            true,
		EventFlushInterval: 10 * time.Second,
	}

	// Create collector with an exporter
	collector, err := rum.NewRUMCollector(config, &ExampleExporter{})
	if err != nil {
		log.Fatal(err)
	}

	// Start background processing (flushing, cleanup)
	collector.Start()
	defer collector.Stop()

	// ... Handle incoming data ...
}
```

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/real-user-monitoring
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/real-user-monitoring/rum"
```

## Configuration

RUM supports server-side configuration via `rum.Config` and client-side initialization
for browser and mobile collectors.

## Version

Current version: **0.1.0** (see `VERSION.md`).

## Changelog

See `CHANGELOG.md` for release history.

## License

MIT License - See [LICENSE](LICENSE).
