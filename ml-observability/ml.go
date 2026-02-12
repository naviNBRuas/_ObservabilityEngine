// Package mlobservability provides advanced ML model monitoring, observability,
// and governance with drift detection, data quality, feature monitoring, and explainability.
package mlobservability

import (
	"fmt"
	"math"
	"sort"
	"sync"
	"time"
)

// MLMonitor provides comprehensive ML model observability
type MLMonitor struct {
	config              Config
	models              map[string]*ModelMonitor
	mu                  sync.RWMutex
	
	// Global statistics
	totalInferences     int64
	totalErrors         int64
	lastMetrics         time.Time
	
	// Advanced components
	driftDetector       *DriftDetector
	dataQualityMonitor  *DataQualityMonitor
	featureMonitor      *FeatureMonitor
	explanabilityEngine *ExplainabilityEngine
	fairnessChecker     *FairnessChecker
	confidenceEstimator *ConfidenceEstimator
	modelValidation     *ModelValidation
	retrainingEngine    *RetrainingEngine
	monitoringStats     *MLMonitoringStatistics
}

// MLMonitoringStatistics tracks monitoring health
type MLMonitoringStatistics struct {
	TotalModelsMonitored    int64
	TotalDriftDetections    int64
	TotalDataQualityIssues  int64
	TotalFairnessViolations int64
	ModelUpdateCount        int64
	RetrainingTriggered     int64
	AverageDriftScore       float64
	AverageDataQualityScore float64
	FairnessScore           float64
	ExplainabilityScore     float64
	LastUpdateTime          time.Time
}

// ModelMonitor tracks a single model with sophisticated metrics
type ModelMonitor struct {
	Name                string
	Version             string
	ModelType           string
	CreatedAt           time.Time
	LastUpdated         time.Time
	LastRetrainedAt     time.Time
	ProductionStartDate time.Time
	
	// Inference tracking
	Inferences          int64
	Errors              int64
	AvgLatency          time.Duration
	P95Latency          time.Duration
	P99Latency          time.Duration
	
	// Data quality
	MissingValues       int64
	OutlierCount        int64
	DataQualityScore    float64
	DataIntegrityIssues []DataIntegrityIssue
	
	// Drift detection (multivariate)
	BaselineStats       *DistributionStats
	CurrentStats        *DistributionStats
	KLDivergence        float64
	JensenShannonDiv    float64
	WassersteinDistance float64
	DriftScore          float64
	DriftTrend          float64
	IsDrifted           bool
	DriftType           string // "covariate", "label", "concept"
	
	// Feature monitoring
	Features            map[string]*FeatureStats
	FeatureDrift        map[string]float64
	FeatureImportance   map[string]float64
	FeatureCorrelation  map[string]map[string]float64
	FeatureAnomalies    []FeatureAnomaly
	
	// Prediction performance
	PredictionStats     *PredictionStats
	CalibrationMetrics  *CalibrationMetrics
	Confidence          *ConfidenceMetrics
	
	// Explainability
	ExplainabilityMetrics *ExplainabilityMetrics
	FeatureShapValues   map[string]map[string]float64
	LocalExplanations   []*LocalExplanation
	
	// Fairness & Bias
	FairnessMetrics     map[string]float64
	BiasDetection       *BiasDetection
	EthicalIssues       []EthicalIssue
	
	// Alerts & Governance
	ActiveAlerts        []Alert
	AuditTrail          []*AuditEvent
	GovernanceStatus    string
	ComplianceStatus    map[string]bool
	
	mu                  sync.RWMutex
}

// DistributionStats tracks comprehensive distribution statistics
type DistributionStats struct {
	Count               int64
	Mean                float64
	Variance            float64
	Std                 float64
	Min                 float64
	Max                 float64
	Median              float64
	Mode                float64
	Quantiles           map[int]float64 // 1, 5, 10, 25, 50, 75, 90, 95, 99
	Skewness            float64
	Kurtosis            float64
	Entropy             float64
	Percentiles         map[int]float64
	InterquartileRange  float64
	MeanAbsoluteDeviation float64
	RootMeanSquare      float64
	CoeffOfVariation    float64
	Timestamp           time.Time
	Distribution        string // "normal", "exponential", "pareto", "unknown"
	KolmogorovSmirnovD  float64
	AndersonDarlingA2   float64
}

// FeatureStats tracks comprehensive per-feature statistics
type FeatureStats struct {
	Name                string
	Type                string // "numerical", "categorical", "text", "image"
	Count               int64  // Added Count
	M2                  float64 // Added M2 for online variance calculation
	Mean                float64
	Variance            float64
	Std                 float64
	Min                 float64
	Max                 float64
	Median              float64
	MissingCount        int64
	MissingPercentage   float64
	OutlierCount        int64
	OutlierPercentage   float64
	DuplicateCount      int64
	Histogram           map[float64]int64
	UniqueValues        int64
	Cardinality         float64
	Correlation         map[string]float64
	PartialCorrelation  map[string]float64
	Interaction         map[string]float64
	Importance          float64
	Stability           float64
	Drift               float64
	Anomaly             float64
	Distribution        string
	OutlierType         string // "univariate", "multivariate"
	DataQuality         float64
}

// FeatureAnomaly represents detected feature anomalies
type FeatureAnomaly struct {
	FeatureName string
	Type        string // "statistical", "distributional", "functional"
	Severity    string // "low", "medium", "high", "critical"
	Score       float64
	Timestamp   time.Time
	Description string
}

// DriftDetector detects multiple types of drift
type DriftDetector struct {
	methods             map[string]DriftDetectionMethod
	historicalDrift     []*DriftPoint
	driftThresholds     map[string]float64
	driftAlerts         []*DriftAlert
	changePointDetector *ChangePointDetector
	mu                  sync.RWMutex
}

// DriftDetectionMethod interface for different drift methods
type DriftDetectionMethod interface {
	Detect(baseline *DistributionStats, current *DistributionStats) (float64, error)
	Name() string
}

// ChangePointDetector detects sudden changes in distribution
type ChangePointDetector struct {
	algorithm      string // "pelt", "cusum", "dynp"
	minSegmentLen  int
	penaltyValue   float64
	changePoints   []int
	magnitude      []float64
	significance   []float64
}

// DriftPoint represents a drift measurement at a point in time
type DriftPoint struct {
	Timestamp       time.Time
	DriftType       string
	DriftScore      float64
	BaselineStats   *DistributionStats
	CurrentStats    *DistributionStats
	AffectedFeatures []string
}

// DriftAlert represents a drift detection alert
type DriftAlert struct {
	AlertID         string
	Timestamp       time.Time
	DriftType       string
	DriftScore      float64
	Severity        string
	AffectedFeatures []string
	RecommendedAction string
}

// DataQualityMonitor monitors data quality metrics
type DataQualityMonitor struct {
	dimensions          map[string]*DataQualityDimension
	overallScore        float64
	qualityRules        []*DataQualityRule
	anomalyDetector     *DataQualityAnomalyDetector
	reportGenerator     *DataQualityReportGenerator
	mu                  sync.RWMutex
}

// DataQualityDimension represents a dimension of data quality
type DataQualityDimension struct {
	Name                string // "completeness", "accuracy", "consistency", "timeliness", "validity"
	Score               float64
	Weight              float64
	Issues              []string
	MissingDataPercent  float64
	InvalidDataPercent  float64
	DuplicateDataPercent float64
	StaleDataPercent    float64
	InconsistencyScore  float64
}

// DataIntegrityIssue represents a data integrity problem
type DataIntegrityIssue struct {
	Type        string
	Severity    string
	Description string
	AffectedRecords int
	RecommendedFix string
	Timestamp   time.Time
}

// DataQualityRule represents a quality validation rule
type DataQualityRule struct {
	ID          string
	Name        string
	Description string
	Type        string // "schema", "domain", "referential", "custom"
	Condition   string
	Threshold   float64
	Action      string // "alert", "quarantine", "fail"
}

// DataQualityAnomalyDetector detects unusual data patterns
type DataQualityAnomalyDetector struct {
	methods     []QualityAnomalyMethod
	baseline    map[string]float64
	threshold   float64
}

// QualityAnomalyMethod interface
type QualityAnomalyMethod interface {
	DetectAnomaly(metrics map[string]float64) bool
}

// DataQualityReportGenerator generates detailed quality reports
type DataQualityReportGenerator struct {
	reportFrequency time.Duration
	reports         []*DataQualityReport
	mu              sync.RWMutex
}

// DataQualityReport represents a quality report
type DataQualityReport struct {
	ReportID    string
	GeneratedAt time.Time
	Period      time.Duration
	Dimensions  map[string]*DataQualityDimension
	Issues      []DataIntegrityIssue
	Trends      map[string]float64
	Recommendations []string
	Score       float64
}

// FeatureMonitor monitors feature health and stability
type FeatureMonitor struct {
	features            map[string]*FeatureHealth
	featureStore        *FeatureStore
	featureValidator    *FeatureValidator
	featureEngineering  *FeatureEngineering
	mu                  sync.RWMutex
}

// FeatureHealth tracks health of a feature
type FeatureHealth struct {
	FeatureName         string
	HealthScore         float64
	StabilityScore      float64
	DriftScore          float64
	ImportanceScore     float64
	InformativenessScore float64
	CorrelationWithLabel float64
	MissingRate         float64
	IsHealthy           bool
	Issues              []string
	LastHealthCheckTime time.Time
}

// FeatureStore manages feature registry and lineage
type FeatureStore struct {
	features        map[string]*FeatureDefinition
	featureGroups   map[string]*FeatureGroup
	lineage         *FeatureLineage
	versioning      *FeatureVersioning
	mu              sync.RWMutex
}

// FeatureDefinition defines a feature
type FeatureDefinition struct {
	Name            string
	Type            string
	Description     string
	Owner           string
	CreatedAt       time.Time
	LastModified    time.Time
	ComputationLogic string
	Dependencies    []string
	SLA             *FeatureSLA
	Metadata        map[string]interface{}
}

// FeatureSLA defines feature level agreements
type FeatureSLA struct {
	Availability    float64
	Latency         time.Duration
	Freshness       time.Duration
	Completeness    float64
}

// FeatureGroup groups related features
type FeatureGroup struct {
	ID          string
	Name        string
	Features    []string
	Description string
	Owner       string
	Tags        []string
}

// FeatureLineage tracks feature dependencies and transformations
type FeatureLineage struct {
	dependencies    map[string][]string
	transformations map[string]*Transformation
}

// Transformation represents a feature transformation
type Transformation struct {
	SourceFeatures  []string
	TargetFeature   string
	Logic           string
	Version         string
	CreatedAt       time.Time
	ApprovedBy      string
}

// FeatureVersioning manages feature versions
type FeatureVersioning struct {
	versions map[string]*FeatureVersion
	mu       sync.RWMutex
}

// FeatureVersion represents a version of a feature
type FeatureVersion struct {
	Version     string
	CreatedAt   time.Time
	Changes     string
	Status      string // "development", "staging", "production", "deprecated"
	Performance map[string]float64
}

// FeatureValidator validates features
type FeatureValidator struct {
	validators map[string]*FeatureValidationRule
	mu         sync.RWMutex
}

// FeatureValidationRule defines validation rules
type FeatureValidationRule struct {
	RuleID      string
	FeatureName string
	RuleType    string
	Condition   string
	Threshold   float64
	Severity    string
}

// FeatureEngineering manages advanced feature engineering
type FeatureEngineering struct {
	transformations map[string]*FeatureTransformation
	interactions    map[string]*FeatureInteraction
	mu              sync.RWMutex
}

// FeatureTransformation represents a feature transformation
type FeatureTransformation struct {
	ID          string
	Name        string
	Method      string // "scaling", "encoding", "binning", "crossing"
	Configuration map[string]interface{}
}

// FeatureInteraction represents feature interaction
type FeatureInteraction struct {
	Feature1        string
	Feature2        string
	InteractionType string
	Strength        float64
	Significance    float64
}

// PredictionStats tracks comprehensive prediction performance
type PredictionStats struct {
	TotalPredictions    int64
	AccuracyScore       float64
	PrecisionScore      float64
	RecallScore         float64
	F1Score             float64
	MacroF1             float64
	MicroF1             float64
	RocAUC              float64
	PR_AUC              float64
	ConfusionMatrix     map[string]map[string]int64
	ClassDistribution   map[string]int64
	ROCCurve            *ROCCurve
	PRCurve             *PRCurve
	LiftChart           *LiftChart
	KSStatistic         float64
	GiniCoefficient     float64
	LoglossScore        float64
	MAPEScore           float64
	RMSEScore           float64
}

// ROCCurve represents ROC curve data
type ROCCurve struct {
	TPRs        []float64
	FPRs        []float64
	Thresholds  []float64
}

// PRCurve represents precision-recall curve
type PRCurve struct {
	Precisions  []float64
	Recalls     []float64
	Thresholds  []float64
}

// LiftChart represents lift chart data
type LiftChart struct {
	Percentiles []float64
	LiftValues  []float64
}

// CalibrationMetrics represents calibration analysis
type CalibrationMetrics struct {
	CalibrationError    float64
	BrierScore          float64
	ECE                 float64 // Expected Calibration Error
	MCE                 float64 // Maximum Calibration Error
	IsWellCalibrated    bool
	CalibrationMethod   string
}

// ConfidenceMetrics represents confidence/uncertainty estimation
type ConfidenceMetrics struct {
	MeanConfidence      float64
	ConfidenceStdDev    float64
	ConfidenceCalibration float64
	UncertaintyEstimate float64
	IsCalibrated        bool
}

// ConfidenceEstimator estimates prediction confidence
type ConfidenceEstimator struct {
	method              string // "softmax", "ensemble", "monte-carlo", "deep-ensemble"
	calibrationModel    interface{}
	baseAccuracy        float64
	mu                  sync.RWMutex
}

// ExplainabilityEngine provides model explainability
type ExplainabilityEngine struct {
	shapCalculator    *SHAPCalculator
	limeExplainer     *LIMEExplainer
	featureImportance *FeatureImportanceCalculator
	interpretability  *Interpretability
	mu                sync.RWMutex
}

// ExplainabilityMetrics represents explainability quality
type ExplainabilityMetrics struct {
	Fidelity            float64 // How well explanation predicts model behavior
	Consistency         float64 // Consistency of explanations
	Completeness        float64 // Coverage of important features
	Stability           float64 // Robustness of explanations
	HumanUnderstandability float64
}

// SHAPCalculator implements SHAP value calculations
type SHAPCalculator struct {
	backgroundData [][]float64
	model          interface{}
	explainerType  string
	mu             sync.RWMutex
}

// LIMEExplainer provides LIME explanations
type LIMEExplainer struct {
	numSamples    int
	kernelWidth   float64
	mu            sync.RWMutex
}

// FeatureImportanceCalculator calculates feature importance
type FeatureImportanceCalculator struct {
	method string // "permutation", "shap", "gain", "cover"
	importances map[string]float64
	mu     sync.RWMutex
}

// Interpretability provides model interpretability analysis
type Interpretability struct {
	complexity      float64
	readability     float64
	stability       float64
	transparency    float64
}

// LocalExplanation provides explanation for a single prediction
type LocalExplanation struct {
	PredictionID        string
	FeatureContributions map[string]float64
	BaselineValue       float64
	PredictedValue      float64
	MostInfluentialFeatures []string
	ExplanationText     string
	ConfidenceInExplanation float64
}

// FairnessChecker checks model fairness and bias
type FairnessChecker struct {
	protectedAttributes []string
	fairnessMetrics     map[string]float64
	biasDetector        *BiasDetector
	mu                  sync.RWMutex
}

// BiasDetection represents detected biases
type BiasDetection struct {
	BiasType            string // "demographic", "representation", "selection", "measurement"
	AffectedGroups      []string
	BiasScore           float64
	Severity            string
	AffectedMetrics     []string
	RecommendedMitigations []string
}

// EthicalIssue represents an ethical concern
type EthicalIssue struct {
	IssueID         string
	Category        string // "fairness", "transparency", "accountability", "privacy"
	Description     string
	SeverityLevel   string
	AffectedGroups  []string
	Recommendation  string
	Status          string
}

// BiasDetector detects various forms of bias
type BiasDetector struct {
	detectionMethods map[string]interface{}
	biases          []*BiasDetection
	mu              sync.RWMutex
}

// AuditEvent represents an audit trail event
type AuditEvent struct {
	EventID         string
	Timestamp       time.Time
	Action          string // "model-deployed", "model-updated", "parameter-changed", "alert-triggered"
	ActorID         string
	Changes         map[string]interface{}
	Justification   string
	ApprovalID      string
	ComplianceRef   string
}

// ModelValidation validates model behavior
type ModelValidation struct {
	validationTests []*ModelValidationTest
	validationRules []*ModelValidationRule
	passRate        float64
	mu              sync.RWMutex
}

// ModelValidationTest represents a validation test
type ModelValidationTest struct {
	TestID          string
	TestName        string
	TestType        string // "logic", "performance", "fairness", "security"
	ExpectedResult  interface{}
	ActualResult    interface{}
	Passed          bool
	Timestamp       time.Time
}

// ModelValidationRule represents a validation rule
type ModelValidationRule struct {
	RuleID          string
	RuleName        string
	Condition       string
	Threshold       float64
	Severity        string
	AutoRemediateIf bool
}

// RetrainingEngine manages model retraining
type RetrainingEngine struct {
	retrainingTriggers   []*RetrainingTrigger
	retrainingSchedules  []*RetrainingSchedule
	retrainingJobs       []*RetrainingJob
	mu                   sync.RWMutex
}

// RetrainingTrigger defines when to retrain
type RetrainingTrigger struct {
	TriggerID       string
	TriggerType     string // "drift", "performance", "scheduled", "manual"
	Condition       string
	Threshold       float64
	CooldownPeriod  time.Duration
	LastTriggeredAt time.Time
}

// RetrainingSchedule defines retraining schedule
type RetrainingSchedule struct {
	ModelName       string
	ScheduleType    string // "hourly", "daily", "weekly", "monthly"
	LastRetrainedAt time.Time
	NextRetrain     time.Time
	MinimumDataSize int
}

// RetrainingJob represents a retraining job
type RetrainingJob struct {
	JobID           string
	ModelName       string
	Status          string // "queued", "running", "completed", "failed"
	StartTime       time.Time
	EndTime         time.Time
	TrainingDataSize int
	NewModelVersion string
	Metrics         map[string]float64
	ApprovedAt      time.Time
	DeployedAt      time.Time
}

// Config configures advanced ML monitoring
type Config struct {
	EnableDriftDetection        bool
	EnableDataQualityMonitor    bool
	EnablePerformanceMonitor    bool
	EnableFeatureMonitor        bool
	EnableExplainability        bool
	EnableFairnessChecking      bool
	EnableConfidenceEstimation  bool
	EnableModelValidation       bool
	EnableAutoRetraining        bool
	EnableAuditLogging          bool
	EnableGovernance            bool
	EnableComplianceTracking    bool
	
	DriftThreshold              float64
	DataQualityThreshold        float64
	FairnessThreshold           float64
	
	DriftDetectionMethods       []string // "ks", "jsd", "wasserstein", "adwin"
	
	BaselineWindowSize          int
	MonitoringWindowSize        int
	ChangePointAlgorithm        string // "pelt", "cusum", "dynp"
	
	FeatureThreshold            float64
	FeatureDriftThreshold       float64
	FeatureImportanceThreshold  float64
	
	AlertOnDrift                bool
	AlertOnDataQuality          bool
	AlertOnFairness             bool
	AlertOnPerformance          bool
	AlertOnGovernance           bool
	
	MinSampleSizeForAnalysis    int
	HistoricalDataRetention     time.Duration
	ReportGenerationFrequency   time.Duration
}

// Alert represents a monitoring alert
type Alert struct {
	ID        string
	Timestamp time.Time
	Severity  string // "low", "medium", "high", "critical"
	Type      string // "drift", "data_quality", "performance"
	Message   string
	Threshold float64
	Value     float64
	
	// Extended fields
	ModelName         string
	RecommendedAction string
	Context           map[string]interface{}
	Acknowledged      bool
	ResolvedAt        time.Time
}

// InferenceData represents model inference data
type InferenceData struct {
	ID           string
	Timestamp    time.Time
	ModelVersion string
	Features     map[string]float64
	Prediction   interface{}
	Confidence   float64
	Latency      time.Duration
	IsCorrect    *bool
}

// NewMLMonitor creates a new ML monitor
func NewMLMonitor(config Config) *MLMonitor {
	if config.DriftThreshold == 0 {
		config.DriftThreshold = 0.1
	}
	
	if config.DataQualityThreshold == 0 {
		config.DataQualityThreshold = 0.9
	}
	
	if config.BaselineWindowSize == 0 {
		config.BaselineWindowSize = 10000
	}
	
	if config.MonitoringWindowSize == 0 {
		config.MonitoringWindowSize = 1000
	}
	
	if config.FeatureThreshold == 0 {
		config.FeatureThreshold = 0.05
	}
	
	if config.FeatureDriftThreshold == 0 {
		config.FeatureDriftThreshold = 0.15
	}
	
	return &MLMonitor{
		config:  config,
		models:  make(map[string]*ModelMonitor),
	}
}

// RegisterModel registers a model for monitoring
func (m *MLMonitor) RegisterModel(name, version string) *ModelMonitor {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	monitor := &ModelMonitor{
		Name:        name,
		Version:     version,
		CreatedAt:   time.Now(),
		LastUpdated: time.Now(),
		Features:    make(map[string]*FeatureStats),
		FeatureDrift: make(map[string]float64),
		ActiveAlerts: []Alert{},
		PredictionStats: &PredictionStats{
			ConfusionMatrix:   make(map[string]map[string]int64),
			ClassDistribution: make(map[string]int64),
		},
	}
	
	m.models[name] = monitor
	return monitor
}

// RecordInference records a model inference
func (m *MLMonitor) RecordInference(modelName string, data InferenceData) error {
	m.mu.RLock()
	monitor, ok := m.models[modelName]
	m.mu.RUnlock()
	
	if !ok {
		return fmt.Errorf("model not found: %s", modelName)
	}
	
	monitor.mu.Lock()
	defer monitor.mu.Unlock()
	
	monitor.Inferences++
	monitor.LastUpdated = time.Now()
	
	// Update latency stats
	if monitor.AvgLatency == 0 {
		monitor.AvgLatency = data.Latency
	} else {
		monitor.AvgLatency = time.Duration(
			(int64(monitor.AvgLatency)*(monitor.Inferences-1) + int64(data.Latency)) / monitor.Inferences,
		)
	}
	
	// Update feature statistics
	for featureName, value := range data.Features {
		if _, ok := monitor.Features[featureName]; !ok {
			monitor.Features[featureName] = &FeatureStats{
				Name:        featureName,
				Histogram:   make(map[float64]int64),
				Correlation: make(map[string]float64),
				Min:         math.MaxFloat64,
				Max:         -math.MaxFloat64,
			}
		}
		
		feat := monitor.Features[featureName]
		feat.Count++
		
		// Welford's algorithm for online mean and variance
		delta := value - feat.Mean
		feat.Mean += delta / float64(feat.Count)
		delta2 := value - feat.Mean
		feat.M2 += delta * delta2
		
		if feat.Count > 1 {
			feat.Variance = feat.M2 / float64(feat.Count-1)
			feat.Std = math.Sqrt(feat.Variance)
		}
		
		feat.Min = math.Min(feat.Min, value)
		feat.Max = math.Max(feat.Max, value)
	}
	
	// Check data quality
	m.checkDataQuality(monitor, data)
	
	// Update prediction stats
	if data.IsCorrect != nil {
		if *data.IsCorrect {
			monitor.PredictionStats.AccuracyScore = (monitor.PredictionStats.AccuracyScore*float64(monitor.Inferences-1) + 1) / float64(monitor.Inferences)
		}
	}
	
	return nil
}

// checkDataQuality checks data quality metrics
func (m *MLMonitor) checkDataQuality(monitor *ModelMonitor, data InferenceData) {
	missingCount := 0
	
	for featureName := range monitor.Features {
		if _, ok := data.Features[featureName]; !ok {
			missingCount++
		}
	}
	
	if missingCount > 0 {
		monitor.MissingValues += int64(missingCount)
	}
	
	// Calculate data quality score
	if len(data.Features) > 0 {
		quality := float64(len(data.Features)-missingCount) / float64(len(data.Features))
		monitor.DataQualityScore = (monitor.DataQualityScore + quality) / 2
	}
	
	// Alert if quality is below threshold
	if m.config.AlertOnDataQuality && monitor.DataQualityScore < m.config.DataQualityThreshold {
		alert := Alert{
			ID:        fmt.Sprintf("dq_%d", time.Now().UnixNano()),
			Timestamp: time.Now(),
			Severity:  "medium",
			Type:      "data_quality",
			Message:   fmt.Sprintf("Data quality score %.2f below threshold %.2f", monitor.DataQualityScore, m.config.DataQualityThreshold),
			Threshold: m.config.DataQualityThreshold,
			Value:     monitor.DataQualityScore,
		}
		monitor.ActiveAlerts = append(monitor.ActiveAlerts, alert)
	}
}

// SetBaseline sets the baseline distribution for drift detection
func (m *MLMonitor) SetBaseline(modelName string, stats *DistributionStats) error {
	m.mu.RLock()
	monitor, ok := m.models[modelName]
	m.mu.RUnlock()
	
	if !ok {
		return fmt.Errorf("model not found: %s", modelName)
	}
	
	monitor.mu.Lock()
	defer monitor.mu.Unlock()
	
	monitor.BaselineStats = stats
	return nil
}

// DetectDrift detects data drift using statistical methods
func (m *MLMonitor) DetectDrift(modelName string, currentStats *DistributionStats) (float64, bool, error) {
	m.mu.RLock()
	monitor, ok := m.models[modelName]
	m.mu.RUnlock()
	
	if !ok {
		return 0, false, fmt.Errorf("model not found: %s", modelName)
	}
	
	if monitor.BaselineStats == nil {
		return 0, false, fmt.Errorf("baseline not set for model: %s", modelName)
	}
	
	monitor.mu.Lock()
	defer monitor.mu.Unlock()
	
	// Calculate Kullback-Leibler divergence as drift metric
	driftScore := calculateKLDivergence(monitor.BaselineStats, currentStats)
	
	monitor.CurrentStats = currentStats
	monitor.DriftScore = driftScore
	
	isDrifted := driftScore > m.config.DriftThreshold
	monitor.IsDrifted = isDrifted
	
	// Alert if drift detected
	if m.config.AlertOnDrift && isDrifted {
		alert := Alert{
			ID:        fmt.Sprintf("drift_%d", time.Now().UnixNano()),
			Timestamp: time.Now(),
			Severity:  "high",
			Type:      "drift",
			Message:   fmt.Sprintf("Data drift detected: KL divergence %.4f > threshold %.4f", driftScore, m.config.DriftThreshold),
			Threshold: m.config.DriftThreshold,
			Value:     driftScore,
		}
		monitor.ActiveAlerts = append(monitor.ActiveAlerts, alert)
	}
	
	return driftScore, isDrifted, nil
}

// DetectFeatureDrift detects drift in individual features
func (m *MLMonitor) DetectFeatureDrift(modelName string) map[string]float64 {
	m.mu.RLock()
	monitor, ok := m.models[modelName]
	m.mu.RUnlock()
	
	if !ok {
		return nil
	}
	
	monitor.mu.Lock()
	defer monitor.mu.Unlock()
	
	featureDrift := make(map[string]float64)
	
	for featureName, feature := range monitor.Features {
		// Calculate statistical drift for this feature
		// Using coefficient of variation as drift metric
		if feature.Std > 0 {
			drift := feature.Std / (feature.Mean + 1e-10) // Add epsilon to avoid division by zero
			featureDrift[featureName] = drift
			monitor.FeatureDrift[featureName] = drift
		}
	}
	
	return featureDrift
}

// GetModelMonitor returns a model monitor
func (m *MLMonitor) GetModelMonitor(name string) *ModelMonitor {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.models[name]
}

// GetAllAlerts returns all active alerts
func (m *MLMonitor) GetAllAlerts() []Alert {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	alerts := []Alert{}
	for _, monitor := range m.models {
		monitor.mu.RLock()
		alerts = append(alerts, monitor.ActiveAlerts...)
		monitor.mu.RUnlock()
	}
	
	return alerts
}

// ClearAlerts clears alerts for a model
func (m *MLMonitor) ClearAlerts(modelName string) {
	m.mu.RLock()
	monitor, ok := m.models[modelName]
	m.mu.RUnlock()
	
	if !ok {
		return
	}
	
	monitor.mu.Lock()
	defer monitor.mu.Unlock()
	monitor.ActiveAlerts = []Alert{}
}

// GetModelStats returns performance statistics for a model
func (m *MLMonitor) GetModelStats(modelName string) map[string]interface{} {
	m.mu.RLock()
	monitor, ok := m.models[modelName]
	m.mu.RUnlock()
	
	if !ok {
		return nil
	}
	
	monitor.mu.RLock()
	defer monitor.mu.RUnlock()
	
	return map[string]interface{}{
		"inferences":           monitor.Inferences,
		"errors":               monitor.Errors,
		"avg_latency_ms":       monitor.AvgLatency.Milliseconds(),
		"p95_latency_ms":       monitor.P95Latency.Milliseconds(),
		"p99_latency_ms":       monitor.P99Latency.Milliseconds(),
		"data_quality_score":   monitor.DataQualityScore,
		"drift_score":          monitor.DriftScore,
		"is_drifted":           monitor.IsDrifted,
		"missing_values":       monitor.MissingValues,
		"outlier_count":        monitor.OutlierCount,
		"accuracy":             monitor.PredictionStats.AccuracyScore,
		"feature_count":        len(monitor.Features),
		"active_alerts":        len(monitor.ActiveAlerts),
	}
}

// Helper functions

func calculateKLDivergence(baseline, current *DistributionStats) float64 {
	if baseline == nil || current == nil {
		return 0
	}
	
	// Simplified KL divergence using means and standard deviations
	// KL(P||Q) = log(σ_q/σ_p) + (σ_p^2 + (μ_p - μ_q)^2) / (2*σ_q^2) - 0.5
	
	numerator := baseline.Std*baseline.Std + (baseline.Mean-current.Mean)*(baseline.Mean-current.Mean)
	denominator := 2 * current.Std * current.Std
	
	if denominator == 0 {
		return 0
	}
	
	return math.Log(current.Std/(baseline.Std+1e-10)) + numerator/denominator - 0.5
}

// CalcPercentile calculates percentiles from a sorted data array
func CalcPercentile(data []float64, percentile float64) float64 {
	if len(data) == 0 {
		return 0
	}
	
	sort.Float64s(data)
	index := int(float64(len(data)) * percentile / 100.0)
	
	if index >= len(data) {
		index = len(data) - 1
	}
	
	return data[index]
}

// ModelRegistry manages multiple models
type ModelRegistry struct {
	monitor *MLMonitor
	models  map[string]string // name -> version
	mu      sync.RWMutex
}

// NewModelRegistry creates a new model registry
func NewModelRegistry(monitor *MLMonitor) *ModelRegistry {
	return &ModelRegistry{
		monitor: monitor,
		models:  make(map[string]string),
	}
}

// Register registers a model
func (r *ModelRegistry) Register(name, version string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.models[name] = version
	r.monitor.RegisterModel(name, version)
}

// GetModelVersion returns the registered version of a model
func (r *ModelRegistry) GetModelVersion(name string) string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.models[name]
}
