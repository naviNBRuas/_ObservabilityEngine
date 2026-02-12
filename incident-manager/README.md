# Incident Manager

> Incident response coordination and lifecycle management

## Overview

The **Incident Manager** coordinates incident response from detection through resolution. Manage incident lifecycle, war room coordination, runbook automation, communication, and post-mortem generation.

## Features

- **Incident lifecycle** — Create, track, resolve, review incidents
- **War room** — Centralized collaboration space with chat, timeline
- **Runbook automation** — Execute remediation playbooks
- **Status updates** — Automated stakeholder communication
- **Post-mortem** — Auto-generate incident reports
- **On-call management** — Rotation schedules and escalations

## Quick Start

```go
package main

import (
	"fmt"
	"time"
	"github.com/navinBRuas/_ObservabilityEngine/incident-manager"
)

func main() {
	// Initialize manager
	config := &incidentmanager.Config{}
	manager := incidentmanager.NewIncidentManager(config)

	// Create incident
	incident, _ := manager.CreateIncident(
		"API Gateway High Error Rate",
		"Error rate spiked to 5% at 10:00 AM",
		incidentmanager.SeverityHigh,
		[]string{"api-gateway", "auth-service"},
	)

	// Register a responder
	responder := &incidentmanager.Responder{
		ID:    "john-doe",
		Name:  "John Doe",
		Email: "founder@nbr.company",
		Role:  "SRE",
	}
	manager.RegisterResponder(responder)

	// Assign responder
	manager.AssignResponder(incident.ID, "john-doe", "commander")

	// Update status
	manager.UpdateStatus(incident.ID, incidentmanager.StatusInvestigating, "Investigating logs")
	
	// Add update
	manager.AddUpdate(incident.ID, "founder@nbr.company", "Identified root cause: DB connection pool")

	// Resolve
	manager.UpdateStatus(incident.ID, incidentmanager.StatusResolved, "Increased connection pool size")

	// Generate post-mortem
	postMortem, _ := manager.GeneratePostMortem(incident.ID)
	fmt.Printf("Post-mortem generated for %s\n", postMortem.IncidentID)
}
```

## Incident Workflow

1. **Detection** → Automatic or manual creation
2. **Triage** → Severity assignment, responder assignment
3. **Investigation** → Runbook execution, data gathering
4. **Communication** → Status updates to stakeholders
5. **Resolution** → Fix applied, incident resolved
6. **Review** → Post-mortem and action items

## Versioning

Current version: **0.1.0** - See [CHANGELOG.md](CHANGELOG.md)

## Standalone Installation

```bash
go get github.com/navinBRuas/_ObservabilityEngine/incident-manager
```

## Usage

```go
import "github.com/navinBRuas/_ObservabilityEngine/incident-manager"
```

## Configuration
No mandatory configuration. Optional settings are documented in the package code and examples.

## Version
`0.1.0` (see `VERSION.md`)

## Changelog
See `CHANGELOG.md`.

## License
MIT License. See repo root `LICENSE`.
