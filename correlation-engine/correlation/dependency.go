package correlation

import (
	"sync"
	"time"
)

// ServiceDependency represents dependencies with causality info
type ServiceDependency struct {
	Source              string
	Destination         string
	Type                string
	AvgLatency          time.Duration
	P99Latency          time.Duration
	P95Latency          time.Duration
	ErrorRate           float64
	Throughput          int64
	LastUpdated         time.Time
	IsHealthy           bool
	CriticalPath        bool
	ImpactOnDependent   float64
	ErrorPropagation    float64
	FailureCorrelation  float64
	DependencyChain     []string
	CausalStrength      float64
	ConfidenceInterval  [2]float64
	SLO                 float64
	SLI                 float64
}

// DependencyGraph represents the service topology
type DependencyGraph struct {
	Nodes        []string
	Edges        []*ServiceDependency
	Adjacency    map[string][]string
	CriticalPath []string
}

// CausalityGraph represents causal relationships between signals
type CausalityGraph struct {
	Nodes                map[string]*CausalNode
	Edges                []*CausalEdge
	StrongComponents     [][]string // SCCs for cycle detection
	TopologicalOrder     []string
	LatentConfounders    []*LatentConfounder
	Instruments          map[string][]string
	DoCalculusResults    map[string]interface{}
	mu                   sync.RWMutex
}

// CausalNode represents a variable in the causal graph
type CausalNode struct {
	ID                string
	SignalID          string
	Type              string
	Parents           []string
	Children          []string
	Confounders       []string
	Colliders         []string
	EstimatedEffect   map[string]float64
	StdError          float64
	ZScore            float64
	PValue            float64
	ConfidenceInterval [2]float64
	BackdoorPaths     [][]string
	FrontdoorPaths    [][]string
}

// CausalEdge represents a causal relationship
type CausalEdge struct {
	From              string
	To                string
	EffectSize        float64
	EffectDirection   string // "positive", "negative"
	LagTime           time.Duration
	Mechanism         string
	Confidence        float64
	IdentificationMethod string
	EstimatedByMethod []string
}

// LatentConfounder represents an unobserved variable
type LatentConfounder struct {
	ID        string
	Name      string
	AffectsNodes []string
	Strength  float64
	Detectability float64
}
