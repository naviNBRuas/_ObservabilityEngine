# Dashboard Engine

> Interactive visualization and dashboarding platform for observability data

## Overview

The **Dashboard Engine** provides a powerful, flexible platform for creating interactive dashboards and visualizations. Build custom dashboards with code or UI, embed visualizations, share dashboards, and manage dashboard-as-code with version control.

## Features

### Visualization Types
- **Time series graphs** — Line, area, bar charts
- **Heatmaps** — Density and correlation visualization
- **Flame graphs** — Performance profiling visualization
- **Gauges & meters** — Single-value displays
- **Tables** — Tabular data with sorting/filtering
- **Logs panels** — Structured log viewing
- **Trace timeline** — Distributed trace visualization
- **Topology maps** — Service dependency graphs
- **Pie & donut charts** — Distribution visualization

### Dashboard Features
- **Template variables** — Dynamic filtering
- **Time range picker** — Flexible time selection
- **Auto-refresh** — Real-time updates
- **Annotations** — Mark deployments and incidents
- **Drill-down** — Click to explore details
- **Alerts overlay** — Show alerts on graphs
- **Dark/light themes** — Customizable appearance

### Management
- **Dashboard-as-code** — YAML/JSON definitions
- **Version control** — Git integration
- **Folders & tags** — Organization
- **Permissions** — Role-based access control
- **Sharing** — Public/private links
- **Export** — PDF, PNG, CSV export
- **Embedding** — Embed in external apps

## Quick Start

### Dashboard Definition (YAML)

```yaml
# dashboard.yaml
dashboard:
  title: "API Service Overview"
  tags: ["api", "production"]
  refresh: "30s"
  time_range: "1h"
  
  variables:
    - name: environment
      type: query
      query: "label_values(environment)"
      default: "production"
    
    - name: service
      type: query
      query: "label_values(service)"
      default: "api-gateway"
  
  rows:
    - title: "Request Metrics"
      panels:
        - title: "Requests per Second"
          type: graph
          datasource: prometheus
          query: 'rate(http_requests_total{service="$service"}[5m])'
          legend: true
          
        - title: "Error Rate"
          type: graph
          datasource: prometheus
          query: 'rate(http_requests_total{service="$service",status=~"5.."}[5m])'
          threshold:
            value: 0.01
            color: red
    
    - title: "Latency"
      panels:
        - title: "Request Duration"
          type: heatmap
          datasource: prometheus
          query: 'histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))'
```

### Programmatic Dashboard Creation

```python
from dashboard_engine import Dashboard, Graph, Table, Heatmap

# Create dashboard
dashboard = Dashboard(
    title="Service Monitoring",
    refresh_interval="30s",
    time_range="1h"
)

# Add time series graph
dashboard.add_panel(
    Graph(
        title="Request Rate",
        query="rate(http_requests_total[5m])",
        datasource="prometheus",
        legend=True,
        fill=1
    ),
    row=0, col=0, width=6, height=4
)

# Add heatmap
dashboard.add_panel(
    Heatmap(
        title="Latency Distribution",
        query="http_request_duration_seconds_bucket",
        datasource="prometheus"
    ),
    row=0, col=6, width=6, height=4
)

# Add logs panel
dashboard.add_panel(
    Table(
        title="Recent Errors",
        query='level="error"',
        datasource="elasticsearch",
        columns=["timestamp", "service", "message"]
    ),
    row=1, col=0, width=12, height=4
)

# Save dashboard
dashboard.save("service-monitoring.json")
```

### Using the API

```python
from dashboard_engine import DashboardAPI

api = DashboardAPI(endpoint="http://dashboard:3000")

# Create dashboard
dashboard_id = api.create_dashboard({
    "title": "My Dashboard",
    "panels": [...]
})

# Get dashboard
dashboard = api.get_dashboard(dashboard_id)

# Update dashboard
api.update_dashboard(dashboard_id, updated_dashboard)

# Share dashboard
share_link = api.create_share_link(dashboard_id, expires="7d")
```

### Embedding Dashboards

```html
<!-- Embed dashboard in iframe -->
<iframe
  src="http://dashboard:3000/embed/dashboard/abc123"
  width="100%"
  height="600"
  frameborder="0">
</iframe>

<!-- Embed single panel -->
<iframe
  src="http://dashboard:3000/embed/panel/xyz789"
  width="800"
  height="400"
  frameborder="0">
</iframe>
```

### Dashboard Variables

```yaml
variables:
  # Query-based variable
  - name: datacenter
    type: query
    datasource: prometheus
    query: label_values(datacenter)
    multi: true
    include_all: true
  
  # Custom variable
  - name: environment
    type: custom
    options:
      - production
      - staging
      - development
    default: production
  
  # Interval variable
  - name: interval
    type: interval
    options:
      - 1m
      - 5m
      - 15m
      - 1h
    default: 5m

# Use in queries
panels:
  - query: 'rate(requests_total{datacenter="$datacenter"}[$interval])'
```

## Panel Types

### Graph Panel

```yaml
panel:
  type: graph
  title: "CPU Usage"
  queries:
    - query: 'rate(cpu_usage[5m])'
      legend: "{{instance}}"
  
  axes:
    left:
      unit: percent
      min: 0
      max: 100
  
  display:
    lines: true
    fill: 1
    points: false
    stack: false
```

### Stat Panel (Single Value)

```yaml
panel:
  type: stat
  title: "Active Users"
  query: 'sum(active_users)'
  
  thresholds:
    - value: 0
      color: red
    - value: 100
      color: yellow
    - value: 1000
      color: green
  
  sparkline: true
```

### Logs Panel

```yaml
panel:
  type: logs
  title: "Application Logs"
  datasource: loki
  query: '{job="api-service"} |= "error"'
  
  display:
    time: true
    level: true
    show_labels: true
    wrap_lines: true
  
  highlight:
    - pattern: "error"
      color: red
    - pattern: "warning"
      color: yellow
```

## Alerting Integration

```yaml
panel:
  type: graph
  title: "Error Rate"
  query: 'rate(errors_total[5m])'
  
  alerts:
    - name: "High Error Rate"
      condition: "avg() > 0.01"
      for: "5m"
      severity: warning
      
    - name: "Critical Error Rate"
      condition: "avg() > 0.05"
      for: "2m"
      severity: critical
```

## Export & Sharing

```python
from dashboard_engine import export

# Export to PDF
export.to_pdf(
    dashboard_id="abc123",
    output="dashboard.pdf",
    time_range="24h"
)

# Export to PNG
export.to_image(
    panel_id="xyz789",
    output="panel.png",
    width=1920,
    height=1080
)

# Export data to CSV
export.to_csv(
    panel_id="xyz789",
    output="data.csv"
)
```

## Versioning

Current version: **0.1.0**

See [CHANGELOG.md](CHANGELOG.md)

## License

MIT License - See [LICENSE](LICENSE)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/dashboard-engine
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/dashboard-engine"
```

## Configuration
No mandatory configuration. Optional settings are documented in the package code and examples.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.
