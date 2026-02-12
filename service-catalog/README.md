# Service Catalog

> Service inventory and dependency management

## Overview

The **Service Catalog** provides a centralized registry of all services in your infrastructure. Track service ownership, dependencies, SLOs, documentation, and observability configuration for service-centric observability.

## Features

- **Service registry** — Centralized service inventory
- **Dependency mapping** — Visualize service dependencies
- **Ownership tracking** — Teams, owners, on-call contacts
- **SLO management** — Define and track SLOs per service
- **Documentation** — Runbooks, architecture diagrams, links
- **Auto-discovery** — Kubernetes, service mesh integration

## Quick Start

```go
package main

import (
	"fmt"
	"log"

	"github.com/navinBRuas/_ObservabilityEngine/service-catalog"
)

func main() {
	// Initialize catalog with default in-memory storage
	sc := catalog.NewServiceCatalog(catalog.Config{
		EnableAutoDiscovery: true,
	}, nil)

	// Register a service
	service := &catalog.Service{
		Name:        "payment-service",
		Description: "Payment processing service",
		Team:        "payments",
		Owner:       "founder@nbr.company",
		Language:    "Go",
		Repository:  "github.com/org/payment-service",
	}

	registered, err := sc.RegisterService(service)
	if err != nil {
		log.Fatalf("Failed to register service: %v", err)
	}
	fmt.Printf("Registered service ID: %s\n", registered.ID)

	// Register another service
	userService, _ := sc.RegisterService(&catalog.Service{
		Name:  "user-service",
		Owner: "founder@nbr.company",
	})

	// Add dependency: payment-service depends on user-service
	err = sc.RecordDependency(registered.ID, userService.ID, "http")
	if err != nil {
		log.Printf("Failed to record dependency: %v", err)
	}

	// Define SLO
	slo, err := sc.CreateSLO(registered.ID, "availability", "availability", 99.9)
	if err != nil {
		log.Printf("Failed to create SLO: %v", err)
	}
	fmt.Printf("Created SLO: %s target: %.1f%%\n", slo.Name, slo.Target)
}
```

## Service Discovery

```go
// List all services
services, _ := sc.SearchServices(nil)

// Find service by ID
service, err := sc.GetService("svc_12345")

// Find services by criteria
criteria := map[string]string{
    "team": "payments",
    "type": "api",
}
paymentServices, _ := sc.SearchServices(criteria)

// Get dependencies
graph, _ := sc.GetDependencyGraph()
```

## Architecture

The Service Catalog is designed with a clean separation of concerns:

- **Catalog**: Core business logic and validation.
- **Store**: Interface for data persistence (default in-memory implementation provided).
- **Models**: Domain entities.

### Storage Interface

To use a persistent storage (e.g., PostgreSQL, Redis), implement the `Store` interface:

```go
type Store interface {
    CreateService(service *Service) error
    GetService(id string) (*Service, error)
    // ... other methods
}
```

Then inject it during initialization:

```go
sc := catalog.NewServiceCatalog(config, myPostgresStore)
```

## Versioning

Current version: **0.1.0** - See [CHANGELOG.md](CHANGELOG.md)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/service-catalog
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/service-catalog"
```

## Configuration

Service Catalog supports programmatic configuration via `catalog.Config` and storage
customization by implementing the `Store` interface.

## Version

Current version: **0.1.0** (see `VERSION.md`).

## Changelog

See `CHANGELOG.md` for release history.

## License

MIT License - See [LICENSE](LICENSE).

```