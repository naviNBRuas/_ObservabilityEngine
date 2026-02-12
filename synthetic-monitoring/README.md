# Synthetic Monitoring

> Proactive monitoring through automated endpoint testing and health checks

## Overview

The **Synthetic Monitoring** platform enables proactive monitoring by continuously testing your services from multiple global locations. Detect issues before users do with automated API tests, uptime checks, performance baselines, and user journey simulations.

## Features

### Check Types
- **HTTP/HTTPS checks** — Test API endpoints and web pages
- **TCP/UDP checks** — Port availability monitoring
- **DNS checks** — DNS resolution monitoring
- **SSL certificate checks** — Expiration monitoring
- **Ping checks** — Basic connectivity
- **Browser tests** — Full page load and user journey simulation
- **Multi-step API flows** — Test complex workflows

### Monitoring
- **Multi-location** — Test from 50+ global locations
- **Frequency control** — 30s to 24h intervals
- **Performance baselines** — Track historical performance
- **Assertions** — Validate responses, status codes, content
- **Failure detection** — Smart alerting with retry logic

### Analytics
- **Uptime tracking** — 99.9% SLA monitoring
- **Performance metrics** — Response time, TTFB, DNS time
- **Geographic performance** — Performance by location
- **Incident timeline** — Historical downtime tracking
- **Compliance reporting** — SLA compliance reports

## Quick Start

```yaml
# monitors.yaml
monitors:
  - name: "API Health Check"
    type: http
    url: "https://api.example.com/health"
    interval: 60s
    locations:
      - us-east-1
      - us-west-2
      - eu-west-1
      - ap-southeast-1
    
    assertions:
      - type: status_code
        value: 200
      - type: response_time
        operator: "<"
        value: 500  # ms
      - type: body
        contains: "healthy"
    
    alert:
      threshold: 2  # Alert after 2 failures
      channels: ["pagerduty", "slack"]
  
  - name: "Login Flow"
    type: api_test
    interval: 5m
    locations: ["us-east-1", "eu-west-1"]
    
    steps:
      - name: "Get login page"
        request:
          method: GET
          url: "https://app.example.com/login"
        assertions:
          - status_code: 200
      
      - name: "Submit login"
        request:
          method: POST
          url: "https://app.example.com/api/auth"
          json:
            username: "founder@nbr.company"
            password: "{{ env.TEST_PASSWORD }}"
        assertions:
          - status_code: 200
          - json_path: "$.token"
            exists: true
        extract:
          token: "$.token"
      
      - name: "Access protected resource"
        request:
          method: GET
          url: "https://app.example.com/api/profile"
          headers:
            Authorization: "Bearer {{ token }}"
        assertions:
          - status_code: 200
```

### Create Monitor Programmatically

```python
from synthetic_monitoring import SyntheticMonitor, HTTPCheck

# Create HTTP check
monitor = SyntheticMonitor(
    name="API Endpoint Check",
    check_type="http",
    url="https://api.example.com/users",
    interval="60s",
    locations=["us-east-1", "eu-west-1", "ap-southeast-1"]
)

# Add assertions
monitor.add_assertion("status_code", equals=200)
monitor.add_assertion("response_time", less_than=1000)
monitor.add_assertion("body", contains="users")

# Configure alerts
monitor.set_alert(
    threshold=2,
    channels=["email", "slack"],
    recipients=["founder@nbr.company"]
)

# Save and start monitoring
monitor.save()
```

### Browser Test (User Journey)

```python
from synthetic_monitoring import BrowserTest

# Create browser test
test = BrowserTest(
    name="E-commerce Checkout Flow",
    interval="15m",
    locations=["us-east-1"]
)

# Define steps
test.navigate("https://shop.example.com")
test.click("#search-button")
test.type("#search-input", "laptop")
test.submit("#search-form")
test.wait_for(".product-list")
test.click(".product:first-child .add-to-cart")
test.click("#cart-icon")
test.click("#checkout-button")

# Add assertions
test.assert_text_visible("Order Summary")
test.assert_response_time(less_than=3000)

# Save test
test.save()
```

## Check Configuration

### HTTP Check

```yaml
check:
  type: http
  method: GET
  url: "https://api.example.com/endpoint"
  headers:
    Authorization: "Bearer ${API_TOKEN}"
    Content-Type: "application/json"
  
  timeout: 10s
  follow_redirects: true
  verify_ssl: true
  
  assertions:
    - type: status_code
      value: 200
    
    - type: response_time
      operator: "<"
      value: 1000
    
    - type: header
      name: "Content-Type"
      contains: "application/json"
    
    - type: json_path
      path: "$.status"
      equals: "ok"
```

### SSL Certificate Check

```yaml
check:
  type: ssl
  url: "https://example.com"
  
  assertions:
    - type: expiry
      warn_days: 30
      critical_days: 7
    
    - type: valid
      check_revocation: true
```

### DNS Check

```yaml
check:
  type: dns
  hostname: "example.com"
  record_type: A
  
  assertions:
    - type: resolves_to
      value: "93.184.216.34"
    
    - type: response_time
      operator: "<"
      value: 100
```

## Multi-Location Testing

```python
from synthetic_monitoring import locations

# List available locations
all_locations = locations.list_all()

# Create check with specific locations
monitor = SyntheticMonitor(
    name="Global API Check",
    url="https://api.example.com/health",
    locations=[
        "us-east-1",      # Virginia
        "us-west-2",      # Oregon
        "eu-west-1",      # Ireland
        "eu-central-1",   # Frankfurt
        "ap-southeast-1", # Singapore
        "ap-northeast-1", # Tokyo
        "sa-east-1"       # São Paulo
    ]
)
```

## Performance Metrics

```python
from synthetic_monitoring import metrics

# Get performance data
perf = metrics.get_performance(
    monitor_id="mon_123",
    time_range="7d"
)

print(f"Average response time: {perf.avg_response_time}ms")
print(f"P95 response time: {perf.p95_response_time}ms")
print(f"Uptime: {perf.uptime_percentage}%")
print(f"Total requests: {perf.total_checks}")
print(f"Failed requests: {perf.failed_checks}")

# By location
for location in perf.by_location:
    print(f"{location.name}: {location.avg_response_time}ms")
```

## Uptime Reporting

```python
from synthetic_monitoring import reports

# Generate SLA report
report = reports.generate_sla_report(
    monitor_id="mon_123",
    period="30d"
)

print(f"Uptime: {report.uptime}%")
print(f"Downtime: {report.downtime_minutes} minutes")
print(f"Incidents: {report.incident_count}")
print(f"MTTR: {report.mean_time_to_recovery} minutes")
```

## Versioning

Current version: **0.1.0**

See [CHANGELOG.md](CHANGELOG.md)

## License

MIT License - See [LICENSE](LICENSE)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/synthetic-monitoring
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/synthetic-monitoring"
```

## Configuration

Synthetic Monitoring supports YAML configuration and programmatic monitor creation.
Use config files for checks, locations, and alert routing.

## Version

Current version: **0.1.0** (see `VERSION.md`).

## Changelog

See `CHANGELOG.md` for release history.

## License

MIT License - See [LICENSE](LICENSE).
