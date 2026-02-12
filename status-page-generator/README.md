# Status Page Generator

> Public and internal status communication

## Overview

The **Status Page Generator** creates beautiful, customizable status pages for communicating system health to users and stakeholders. Automated updates, incident timelines, uptime display, and subscriber notifications.

## Features

- **Public/private pages** — External and internal status pages
- **Component status** — Track individual service/component status
- **Incident timeline** — Real-time incident updates
- **Uptime display** — 90-day uptime history
- **Subscriber notifications** — Email/SMS/Slack notifications
- **Custom branding** — Match your company branding
- **API** — Programmatic status updates

## Quick Start

```python
from status_page import StatusPage, Component

# Create status page
page = StatusPage(
    name="My Service Status",
    url="status.example.com",
    public=True
)

# Add components
api = Component(name="API", description="REST API")
database = Component(name="Database", description="PostgreSQL")
page.add_components([api, database])

# Update component status
api.set_status("operational")  # operational, degraded, partial_outage, major_outage

# Create incident
incident = page.create_incident(
    title="API Slowness",
    status="investigating",
    components=[api],
    message="We're investigating reports of slow API responses"
)

# Update incident
incident.add_update(
    status="identified",
    message="Identified database connection pool issue"
)

# Resolve incident
incident.resolve(message="Issue resolved. API performance back to normal")
```

## Status Types

- **Operational** — All systems operational
- **Degraded Performance** — System slower than normal
- **Partial Outage** — Some components affected
- **Major Outage** — Significant impact to service

## Versioning

Current version: **0.1.0** - See [CHANGELOG.md](CHANGELOG.md)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/status-page-generator
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/status-page-generator"
```

## Configuration

Status Page Generator supports programmatic configuration and custom branding.
Use the API for programmatic status updates and incident management.

## Version

Current version: **0.1.0** (see `VERSION.md`).

## Changelog

See `CHANGELOG.md` for release history.

## License

MIT License - See [LICENSE](LICENSE).
