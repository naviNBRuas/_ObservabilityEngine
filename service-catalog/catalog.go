// Package catalog provides service catalog and dependency mapping.
package catalog

import (
	"fmt"
	"sort"
	"time"
)

// ServiceCatalog manages service registry and metadata
type ServiceCatalog struct {
	config Config
	store  Store
}

// NewServiceCatalog creates a new service catalog
// If store is nil, a default MemoryStore is used.
func NewServiceCatalog(config Config, store Store) *ServiceCatalog {
	if store == nil {
		store = NewMemoryStore()
	}

	if config.DiscoveryInterval == 0 {
		config.DiscoveryInterval = 5 * time.Minute
	}

	if config.DefaultSLOTarget == 0 {
		config.DefaultSLOTarget = 99.9
	}

	if config.OutdatedThresholdDays == 0 {
		config.OutdatedThresholdDays = 30
	}

	return &ServiceCatalog{
		config: config,
		store:  store,
	}
}

// RegisterService registers a service in the catalog
func (sc *ServiceCatalog) RegisterService(service *Service) (*Service, error) {
	if service.Name == "" {
		return nil, fmt.Errorf("service name is required")
	}
	if service.Owner == "" {
		return nil, fmt.Errorf("service owner is required")
	}

	// Generate ID if not provided
	if service.ID == "" {
		service.ID = fmt.Sprintf("svc_%d", time.Now().UnixNano())
	}

	now := time.Now()
	service.CreatedAt = now
	service.UpdatedAt = now

	if service.Status == "" {
		service.Status = "active"
	}
	if service.HealthStatus == "" {
		service.HealthStatus = "healthy"
	}

	if service.Tags == nil {
		service.Tags = make(map[string]string)
	}
	if service.CustomAttributes == nil {
		service.CustomAttributes = make(map[string]interface{})
	}

	if err := sc.store.CreateService(service); err != nil {
		return nil, err
	}

	return service, nil
}

// RegisterTeam registers a team in the catalog
func (sc *ServiceCatalog) RegisterTeam(team *Team) (*Team, error) {
	if team.Name == "" {
		return nil, fmt.Errorf("team name is required")
	}

	if team.ID == "" {
		team.ID = fmt.Sprintf("team_%d", time.Now().UnixNano())
	}

	now := time.Now()
	team.CreatedAt = now
	team.UpdatedAt = now

	if team.Services == nil {
		team.Services = []string{}
	}

	if err := sc.store.CreateTeam(team); err != nil {
		return nil, err
	}

	return team, nil
}

// RecordDependency records a dependency between services
func (sc *ServiceCatalog) RecordDependency(sourceID, targetID string, depType string) error {
	// Verify services exist
	source, err := sc.store.GetService(sourceID)
	if err != nil {
		return fmt.Errorf("source service not found: %s", sourceID)
	}

	if _, err := sc.store.GetService(targetID); err != nil {
		return fmt.Errorf("target service not found: %s", targetID)
	}

	// Create dependency record
	dependency := &ServiceDependency{
		ID:            fmt.Sprintf("dep_%d", time.Now().UnixNano()),
		SourceService: sourceID,
		TargetService: targetID,
		Type:          depType,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := sc.store.CreateDependency(dependency); err != nil {
		return err
	}

	// Update source service dependencies list
	// Note: distinct from the dependency record which is an edge object
	source.Dependencies = append(source.Dependencies, targetID)
	source.UpdatedAt = time.Now()

	return sc.store.UpdateService(source)
}

// CreateSLO creates a service level objective
func (sc *ServiceCatalog) CreateSLO(serviceID string, name string, metric string, target float64) (*ServiceLevelObjective, error) {
	service, err := sc.store.GetService(serviceID)
	if err != nil {
		return nil, fmt.Errorf("service not found: %s", serviceID)
	}

	slo := &ServiceLevelObjective{
		ID:              fmt.Sprintf("slo_%d", time.Now().UnixNano()),
		ServiceID:       serviceID,
		Name:            name,
		Metric:          metric,
		Target:          target,
		Window:          "monthly",
		RemainingBudget: (1 - target) * 100, // heuristic
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := sc.store.CreateSLO(slo); err != nil {
		return nil, err
	}

	// Update service metadata
	if service.SLOTargets == nil {
		service.SLOTargets = make(map[string]float64)
	}
	service.SLOTargets[metric] = target
	service.UpdatedAt = time.Now()

	if err := sc.store.UpdateService(service); err != nil {
		// Try to rollback SLO creation? For now just log/error
		return slo, fmt.Errorf("failed to update service metadata: %v", err)
	}

	return slo, nil
}

// GetService returns a service by ID
func (sc *ServiceCatalog) GetService(serviceID string) (*Service, error) {
	return sc.store.GetService(serviceID)
}

// SearchServices searches for services by criteria
func (sc *ServiceCatalog) SearchServices(criteria map[string]string) ([]*Service, error) {
	allServices, err := sc.store.ListServices()
	if err != nil {
		return nil, err
	}

	results := []*Service{}
	for _, service := range allServices {
		match := true

		if team, ok := criteria["team"]; ok && service.Team != team {
			match = false
		}

		if serviceType, ok := criteria["type"]; ok && service.Type != serviceType {
			match = false
		}

		if environment, ok := criteria["environment"]; ok && service.Environment != environment {
			match = false
		}

		if match {
			results = append(results, service)
		}
	}

	return results, nil
}

// GetDependencyGraph returns the dependency graph
func (sc *ServiceCatalog) GetDependencyGraph() (*DependencyGraph, error) {
	services, err := sc.store.ListServices()
	if err != nil {
		return nil, err
	}

	dependencies, err := sc.store.ListDependencies()
	if err != nil {
		return nil, err
	}

	graph := &DependencyGraph{
		Services:     make(map[string]*Service),
		Dependencies: make([]ServiceDependency, len(dependencies)),
		Clusters:     make(map[string][]string),
	}

	for _, s := range services {
		graph.Services[s.ID] = s
	}

	for i, d := range dependencies {
		graph.Dependencies[i] = *d
	}

	graph.CriticalPath = sc.findCriticalPath(dependencies)

	return graph, nil
}

func (sc *ServiceCatalog) findCriticalPath(deps []*ServiceDependency) []string {
	depCount := make(map[string]int)
	for _, dep := range deps {
		depCount[dep.TargetService]++
	}

	type kv struct {
		key   string
		value int
	}
	var sorted []kv
	for k, v := range depCount {
		sorted = append(sorted, kv{k, v})
	}

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].value > sorted[j].value
	})

	path := []string{}
	for i := 0; i < len(sorted) && i < 5; i++ {
		path = append(path, sorted[i].key)
	}
	return path
}

// GetServiceImpact returns the impact of a service outage
func (sc *ServiceCatalog) GetServiceImpact(serviceID string) ([]string, error) {
	dependencies, err := sc.store.ListDependencies()
	if err != nil {
		return nil, err
	}

	impacted := []string{}
	for _, dep := range dependencies {
		if dep.TargetService == serviceID {
			impacted = append(impacted, dep.SourceService)
		}
	}
	return impacted, nil
}

// UpdateServiceStatus updates the health status of a service
func (sc *ServiceCatalog) UpdateServiceStatus(serviceID, health string) error {
	service, err := sc.store.GetService(serviceID)
	if err != nil {
		return err
	}

	service.HealthStatus = health
	service.UpdatedAt = time.Now()

	return sc.store.UpdateService(service)
}

// GetCatalogStats returns statistics about the catalog
func (sc *ServiceCatalog) GetCatalogStats() (map[string]interface{}, error) {
	services, err := sc.store.ListServices()
	if err != nil {
		return nil, err
	}
	teams, err := sc.store.ListTeams()
	if err != nil {
		return nil, err
	}
	deps, err := sc.store.ListDependencies()
	if err != nil {
		return nil, err
	}
	slos, err := sc.store.ListSLOs()
	if err != nil {
		return nil, err
	}

	stats := map[string]interface{}{
		"total_services":     len(services),
		"total_teams":        len(teams),
		"total_dependencies": len(deps),
		"total_slos":         len(slos),
	}

	statusCounts := make(map[string]int)
	healthCounts := make(map[string]int)
	for _, service := range services {
		statusCounts[service.Status]++
		healthCounts[service.HealthStatus]++
	}
	stats["services_by_status"] = statusCounts
	stats["services_by_health"] = healthCounts

	return stats, nil
}

// DeprecateService marks a service as deprecated
func (sc *ServiceCatalog) DeprecateService(serviceID string, decommissionDate time.Time) error {
	service, err := sc.store.GetService(serviceID)
	if err != nil {
		return err
	}

	now := time.Now()
	service.DeprecatedAt = &now
	service.Status = "deprecated"
	service.UpdatedAt = now

	return sc.store.UpdateService(service)
}
