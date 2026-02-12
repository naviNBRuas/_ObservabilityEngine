package catalog

import (
	"fmt"
	"sync"
)

// Store defines the interface for data persistence
type Store interface {
	// Service operations
	CreateService(service *Service) error
	GetService(id string) (*Service, error)
	ListServices() ([]*Service, error)
	UpdateService(service *Service) error

	// Team operations
	CreateTeam(team *Team) error
	GetTeam(id string) (*Team, error)
	ListTeams() ([]*Team, error)

	// Dependency operations
	CreateDependency(dep *ServiceDependency) error
	ListDependencies() ([]*ServiceDependency, error)

	// SLO operations
	CreateSLO(slo *ServiceLevelObjective) error
	ListSLOs() ([]*ServiceLevelObjective, error)
}

// MemoryStore implements an in-memory Store
type MemoryStore struct {
	services     map[string]*Service
	teams        map[string]*Team
	dependencies map[string]*ServiceDependency
	slos         map[string]*ServiceLevelObjective
	mu           sync.RWMutex
}

// NewMemoryStore creates a new in-memory store
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		services:     make(map[string]*Service),
		teams:        make(map[string]*Team),
		dependencies: make(map[string]*ServiceDependency),
		slos:         make(map[string]*ServiceLevelObjective),
	}
}

func (s *MemoryStore) CreateService(service *Service) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.services[service.ID]; exists {
		return fmt.Errorf("service already exists: %s", service.ID)
	}
	s.services[service.ID] = service
	return nil
}

func (s *MemoryStore) GetService(id string) (*Service, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	service, exists := s.services[id]
	if !exists {
		return nil, fmt.Errorf("service not found: %s", id)
	}
	return service, nil
}

func (s *MemoryStore) ListServices() ([]*Service, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	services := make([]*Service, 0, len(s.services))
	for _, svc := range s.services {
		services = append(services, svc)
	}
	return services, nil
}

func (s *MemoryStore) UpdateService(service *Service) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.services[service.ID]; !exists {
		return fmt.Errorf("service not found: %s", service.ID)
	}
	s.services[service.ID] = service
	return nil
}

func (s *MemoryStore) CreateTeam(team *Team) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.teams[team.ID]; exists {
		return fmt.Errorf("team already exists: %s", team.ID)
	}
	s.teams[team.ID] = team
	return nil
}

func (s *MemoryStore) GetTeam(id string) (*Team, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	team, exists := s.teams[id]
	if !exists {
		return nil, fmt.Errorf("team not found: %s", id)
	}
	return team, nil
}

func (s *MemoryStore) ListTeams() ([]*Team, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	teams := make([]*Team, 0, len(s.teams))
	for _, t := range s.teams {
		teams = append(teams, t)
	}
	return teams, nil
}

func (s *MemoryStore) CreateDependency(dep *ServiceDependency) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.dependencies[dep.ID]; exists {
		return fmt.Errorf("dependency already exists: %s", dep.ID)
	}
	s.dependencies[dep.ID] = dep
	return nil
}

func (s *MemoryStore) ListDependencies() ([]*ServiceDependency, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	deps := make([]*ServiceDependency, 0, len(s.dependencies))
	for _, dep := range s.dependencies {
		deps = append(deps, dep)
	}
	return deps, nil
}

func (s *MemoryStore) CreateSLO(slo *ServiceLevelObjective) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.slos[slo.ID]; exists {
		return fmt.Errorf("SLO already exists: %s", slo.ID)
	}
	s.slos[slo.ID] = slo
	return nil
}

func (s *MemoryStore) ListSLOs() ([]*ServiceLevelObjective, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	slos := make([]*ServiceLevelObjective, 0, len(s.slos))
	for _, slo := range s.slos {
		slos = append(slos, slo)
	}
	return slos, nil
}
