package costing

import (
	"sync"
	"time"
)

// CostAttributionEngine tracks and allocates costs across services
type CostAttributionEngine struct {
	config       Config
	services     map[string]*ServiceCost
	allocations  map[string]*CostAllocation
	resources    map[string]*ResourceCost
	mu           sync.RWMutex
	
	// Billing period
	billingStart time.Time
	billingEnd   time.Time
}

// Config configures cost attribution
type Config struct {
	BillingCurrency      string
	BillingCycleMonthly  bool
	EnableAutoAllocation bool
	
	// Cost tracking
	TrackComputeCosts    bool
	TrackStorageCosts    bool
	TrackNetworkCosts    bool
	TrackDatabaseCosts   bool
	
	// Pricing
	ComputeHourlyRate    float64 // $ per CPU-hour
	StorageMonthlyRate   float64 // $ per GB-month
	NetworkGBRate        float64 // $ per GB transferred
	DatabaseQueryRate    float64 // $ per query
	
	// Multi-cloud
	CloudProviders       []string // "aws", "gcp", "azure"
}

// ServiceCost tracks costs for a single service
type ServiceCost struct {
	ServiceName      string
	Environment      string // "dev", "staging", "prod"
	Team             string
	
	// Cost breakdown
	TotalCost        float64
	DirectCost       float64 // Cost from direct resource usage
	AllocatedCost    float64 // Cost allocated from other services
	
	ComputeCost      float64
	StorageCost      float64
	NetworkCost      float64
	DatabaseCost     float64
	
	// Resource usage
	CPUHours         float64
	MemoryGBHours    float64
	StorageGB        float64
	NetworkGB        float64
	QueryCount       int64
	
	// Time period
	StartTime        time.Time
	EndTime          time.Time
	
	// Trend
	PreviousPeriodCost float64
	CostTrend          float64 // percentage change
	
	// Metadata
	Owner            string
	Tags             map[string]string
}

// ResourceCost tracks individual resource costs
type ResourceCost struct {
	ResourceID       string
	ResourceType     string // "compute", "storage", "network", "database"
	ServiceName      string
	CloudProvider    string
	
	// Cost
	Cost             float64
	Rate             float64
	Unit             string // "hour", "gb", "query"
	
	// Usage
	Usage            float64
	StartTime        time.Time
	EndTime          time.Time
	
	// Details
	Metadata         map[string]interface{}
}

// CostAllocation represents cost allocation to services
type CostAllocation struct {
	AllocationID     string
	SourceService    string
	TargetServices   map[string]float64 // service name -> allocated cost
	AllocationMethod string // "direct", "proportional", "weighted"
	Timestamp        time.Time
	Reason           string
}

// CostBreakdown provides detailed cost information
type CostBreakdown struct {
	Period           string
	TotalCost        float64
	Services         []ServiceCostSummary
	Trends           map[string]float64
	TopServices      []ServiceCostSummary
	Recommendations  []CostOptimization
}

// ServiceCostSummary summarizes costs for a service
type ServiceCostSummary struct {
	ServiceName      string
	Cost             float64
	DirectCost       float64
	AllocatedCost    float64
	Percentage       float64
	ResourceBreakdown map[string]float64
	Trend            float64
}

// CostOptimization represents a cost optimization opportunity
type CostOptimization struct {
	Title            string
	Description      string
	PotentialSavings float64
	Priority         string // "low", "medium", "high"
	Action           string
	Impact           string
}

// BudgetAlert represents a budget alert
type BudgetAlert struct {
	ID               string
	ServiceName      string
	BudgetLimit      float64
	CurrentSpend     float64
	Percentage       float64
	Severity         string // "warning", "critical"
	Timestamp        time.Time
}

// BudgetManager manages budgets for services
type BudgetManager struct {
	budgets map[string]float64
	engine  *CostAttributionEngine
	mu      sync.RWMutex
}

// MultiCloudCostAnalyzer analyzes costs across multiple clouds
type MultiCloudCostAnalyzer struct {
	engine         *CostAttributionEngine
	cloudProviders map[string]float64 // provider -> total cost
	mu             sync.RWMutex
}
