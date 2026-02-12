# _ObservabilityEngine

Foundational observability packages for metrics, tracing, logs, analysis, and operations.

## Overview

`_ObservabilityEngine` provides modular observability components that can be adopted independently or combined into a full observability stack.

## Packages

- [`alert-fatigue-reducer`](./alert-fatigue-reducer/)
- [`anomaly-detector`](./anomaly-detector/)
- [`apm-tracer`](./apm-tracer/)
- [`cardinality-controller`](./cardinality-controller/)
- [`continuous-profiler`](./continuous-profiler/)
- [`correlation-engine`](./correlation-engine/)
- [`cost-attribution-engine`](./cost-attribution-engine/)
- [`dashboard-engine`](./dashboard-engine/)
- [`data-retention-manager`](./data-retention-manager/)
- [`ebpf-instrumentation`](./ebpf-instrumentation/)
- [`incident-manager`](./incident-manager/)
- [`infrastructure-monitor`](./infrastructure-monitor/)
- [`log-normalization`](./log-normalization/)
- [`metrics-pipeline`](./metrics-pipeline/)
- [`ml-observability`](./ml-observability/)
- [`observability-gateway`](./observability-gateway/)
- [`observability-sdk`](./observability-sdk/)
- [`query-optimizer`](./query-optimizer/)
- [`real-user-monitoring`](./real-user-monitoring/)
- [`service-catalog`](./service-catalog/)
- [`slo-calculator`](./slo-calculator/)
- [`status-page-generator`](./status-page-generator/)
- [`synthetic-monitoring`](./synthetic-monitoring/)
- [`tracing-runtime`](./tracing-runtime/)

## Installation

### Option A: consume the whole repository

```bash
git submodule add https://github.com/navinBRuas/_ObservabilityEngine.git vendor/observability-engine
```

### Option B: install a single package (Go)

```bash
go get github.com/navinBRuas/_ObservabilityEngine/metrics-pipeline
go get github.com/navinBRuas/_ObservabilityEngine/observability-sdk
```

## Usage

1. Pick one package (or a small set) based on your observability needs.
2. Follow package `README.md` instructions for setup and integration.
3. Compose packages through stable interfaces and version pinning.

## Development

- Validate changes at package scope first.
- Keep contracts explicit between ingestion, analysis, and presentation packages.
- Update docs/changelog when interfaces or behavior change.

## Governance & docs

- [GOVERNANCE.md](./GOVERNANCE.md)
- [SECURITY.md](./SECURITY.md)
- [SUPPORT.md](./SUPPORT.md)
- [CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md)

## Version

`0.1.0`

## License

See [LICENSE](./LICENSE).
