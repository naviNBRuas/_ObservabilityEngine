package correlation

import (
	"fmt"
	"time"
)

// CorrelationResult represents sophisticated correlation analysis
type CorrelationResult struct {
	ID                      string
	SignalA                 *Signal
	SignalB                 *Signal
	PearsonCorrelation      float64
	SpearmanCorrelation     float64
	KendallTau              float64
	DynamicTimeWarping      float64
	MutualInformation       float64
	TransferEntropy         float64
	CorrelationType         string // "synchronous", "leading", "lagging", "bidirectional", "positive", "negative", "no-correlation"
	CorrelationScore        float64 // Unified score for simpler checks
	Explanation             string
	TimeOffset              time.Duration
	Confidence              float64
	StatisticalSignificance float64
	CausalLikelihood        float64
	CausalDirection         string // "A->B", "B->A", "A<->B"
	ConfoundingFactors      []string
	MechanismDescription    string
	EvidenceScore           float64
	ValidationStatus        string // "unvalidated", "validated", "refuted"
}

// RootCauseAnalysis provides comprehensive RCA
type RootCauseAnalysis struct {
	ID                 string
	Timestamp          time.Time
	IncidentID         string
	IncidentType       string
	RootCauses         []*RootCause
	ContributingFactors []string
	AffectedServices   []string
	ImpactedMetrics    []string
	TimeToDetect       time.Duration
	TimeToIdentify     time.Duration
	TimeToResolve      time.Duration
	OverallConfidence  float64
	Analysis           string
	CausalPathways     [][]string
	PreventiveMeasures []string
	Timeline           []*TimelineEvent
	ValidationStatus   string
	RootCauseAccuracy  float64
}

// RootCause represents a root cause with evidence
type RootCause struct {
	Name               string
	Description        string
	Probability        float64
	Evidence           []*CausalEvidence
	EvidenceString     []string // For simplified backward compatibility/string evidence
	Signals            []*Signal
	Timeline           []*TimelineEvent
	CausalMechanism    string
	ContribFraction    float64 // Contribution to overall problem
	IntervensionPoints []string
	PrevensionStrategies []string
}

// CausalEvidence represents evidence for a causal claim
type CausalEvidence struct {
	Type              string // "temporal", "dose-response", "consistency", "plausibility"
	Description       string
	Strength          float64
	CorrelationResult *CorrelationResult
	TestResult       *HypothesisTest
}

// TimelineEvent represents a timestamped event
type TimelineEvent struct {
	Timestamp     time.Time
	Event         string
	Severity      string
	Details       map[string]interface{}
	Signal        *Signal
	CausalContext string
}

func generateAnalysisID() string {
	return fmt.Sprintf("analysis_%d", time.Now().UnixNano())
}

func appendUnique(slice []string, item string) []string {
	for _, v := range slice {
		if v == item {
			return slice
		}
	}
	return append(slice, item)
}
