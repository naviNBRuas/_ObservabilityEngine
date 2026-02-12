package catalog

import (
	"testing"
)

func TestRegisterServiceValidation(t *testing.T) {
	catalog := NewServiceCatalog(Config{}, nil)

	tests := []struct {
		name        string
		service     *Service
		expectError bool
	}{
		{
			name: "Valid Service",
			service: &Service{
				Name:  "valid-service",
				Owner: "valid-owner",
			},
			expectError: false,
		},
		{
			name: "Missing Name",
			service: &Service{
				Owner: "valid-owner",
			},
			expectError: true,
		},
		{
			name: "Missing Owner",
			service: &Service{
				Name: "valid-name",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := catalog.RegisterService(tt.service)
			if tt.expectError && err == nil {
				t.Error("expected error but got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("expected no error but got: %v", err)
			}
		})
	}
}

func TestRegisterTeamValidation(t *testing.T) {
	catalog := NewServiceCatalog(Config{}, nil)

	_, err := catalog.RegisterTeam(&Team{}) // Missing Name
	if err == nil {
		t.Error("expected error for missing team name, got nil")
	}
}

func TestRecordDependencyValidation(t *testing.T) {
	catalog := NewServiceCatalog(Config{}, nil)

	// Create one valid service
	svc, _ := catalog.RegisterService(&Service{Name: "svc1", Owner: "owner"})

	// Try to record dependency to non-existent service
	err := catalog.RecordDependency(svc.ID, "non-existent-id", "http")
	if err == nil {
		t.Error("expected error for non-existent target, got nil")
	}

	// Try to record dependency from non-existent service
	err = catalog.RecordDependency("non-existent-id", svc.ID, "http")
	if err == nil {
		t.Error("expected error for non-existent source, got nil")
	}
}
