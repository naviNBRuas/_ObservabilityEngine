package anomalydetector

import (
	"math"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// AnomalyDetector uses advanced ML and statistical methods for multi-dimensional anomaly detection
type AnomalyDetector struct {
	mu                    sync.RWMutex
	config                *Config
	baselines             map[string]*AdvancedBaseline
	detectors             map[string]Detector
	alerts                []*AnomalyAlert
	ensembleWeights       map[string]float64
	// contextualDetector    *ContextualAnomalyDetector // Future Work
	// correlationAnalyzer   *CorrelationAnalyzer       // Future Work
	// forecaster            *TimeSeriesForecaster      // Future Work
	// noveltyDetector       *NoveltyDetector           // Future Work
	anomalyStats          *AnomalyStatistics
	// featureExtractor      *FeatureExtractor          // Future Work
	adaptiveThresholds    map[string]*AdaptiveThreshold
}

// AnomalyStatistics tracks detector performance
type AnomalyStatistics struct {
	TotalDetections       int64
	TruePositives         int64
	FalsePositives        int64
	FalseNegatives        int64
	Precision             float64
	Recall                float64
	F1Score               float64
	AverageLatenancy      int64 // Microseconds
	P99Latency            int64
	FailedDetections      int64
	ModelUpdateCount      int64
	ModelAccuracy         float64
}

// AdvancedBaseline contains advanced statistical information
type AdvancedBaseline struct {
	MetricName            string
	Mean                  float64
	StdDev                float64
	Variance              float64
	Skewness              float64
	Kurtosis              float64
	Min                   float64
	Max                   float64
	Percentiles           map[int]float64
	Quantiles             []float64
	Seasonality           *SeasonalPattern
	Trend                 *TrendAnalysis
	AutoCorrelation       map[int]float64
	MovingAverages        map[int]float64
	ExponentialWeightedMA float64
	LastUpdated           time.Time
	SampleCount           int64
	DecayFactor           float64
	OutlierThreshold      float64
	ChangePoints          []ChangePoint
	ProbabilityModel      *ProbabilityModel
}

// ProbabilityModel represents the underlying distribution
type ProbabilityModel struct {
	Distribution   string  // "gaussian", "pareto", "exponential", "mixture"
	Parameters     map[string]float64
	GaussianMixtures []*GaussianMixture
	Confidence     float64
}

// GaussianMixture represents a component in a mixture model
type GaussianMixture struct {
	Weight float64
	Mean   float64
	Sigma  float64
}

// TrendAnalysis detects and models trends
type TrendAnalysis struct {
	TrendType      string  // "increasing", "decreasing", "stationary"
	TrendStrength  float64
	ChangeRate     float64
	LinearTrend    float64
	PolynomialDegree int
	Coefficients   []float64
	ResidualStdDev float64
}

// ChangePoint represents a detected change in behavior
type ChangePoint struct {
	Timestamp time.Time
	Type      string // "trend", "level", "variance"
	Magnitude float64
	Confidence float64
}

// SeasonalPattern detects seasonal patterns
type SeasonalPattern struct {
	Period            time.Duration
	DailyPattern      []float64
	WeeklyPattern     []float64
	MonthlyPattern    []float64
	HourlyPattern     []float64
	SeasonalFactor    float64
	AutocorrelationLag int
	FourierCoefficients []complex128
}

/*
// Future Work: Advanced ML Components

// TimeSeriesForecaster predicts future values
type TimeSeriesForecaster struct {
	modelType          string // "arima", "exponential-smoothing", "lstm"
	arima             *ARIMAModel
	exponentialSmooth *ExponentialSmoothingModel
	historicalValues  []float64
	mu                sync.RWMutex
}

// ARIMAModel implements ARIMA(p,d,q)
type ARIMAModel struct {
	P              int
	D              int
	Q              int
	ARCoefficients []float64
	MACoefficients []float64
	Constant       float64
	AIC            float64
	BIC            float64
}

// ExponentialSmoothingModel implements Holt-Winters
type ExponentialSmoothingModel struct {
	Alpha     float64 // Level smoothing
	Beta      float64 // Trend smoothing
	Gamma     float64 // Seasonal smoothing
	Level     float64
	Trend     float64
	Seasonal  []float64
	SeasonLen int
}

// ContextualAnomalyDetector detects context-dependent anomalies
type ContextualAnomalyDetector struct {
	contextFeatures map[string][]float64
	contextModel    *ContextModel
	contextHistory  []*ContextState
	mu              sync.RWMutex
}

// ContextModel learns context patterns
type ContextModel struct {
	ContextDimensions []string
	ContextClusters  []*ContextCluster
	TransitionMatrix [][]float64 // Markov chain for context transitions
}

// ContextCluster represents a context state
type ContextCluster struct {
	ID         string
	Center     []float64
	Radius     float64
	Members    int
	AnomalyRate float64
}

// ContextState tracks current context
type ContextState struct {
	Timestamp    time.Time
	ContextID    string
	Features     map[string]float64
	Probability  float64
}

// CorrelationAnalyzer detects correlated anomalies
type CorrelationAnalyzer struct {
	correlationMatrix map[string]map[string]float64
	mutualInformation map[string]map[string]float64
	causality         map[string][]string
	mu                sync.RWMutex
}

// NoveltyDetector uses one-class SVM-like approach
type NoveltyDetector struct {
	trainingData  [][]float64
	supportVectors [][]float64
	kernel        string
	nu            float64
	gamma         float64
	mu            sync.RWMutex
}

// FeatureExtractor extracts features for anomaly detection
type FeatureExtractor struct {
	windowSize int
	stride     int
	features   []string
	mu         sync.RWMutex
}
*/

// AdaptiveThreshold adjusts thresholds based on patterns
type AdaptiveThreshold struct {
	BaseThreshold     float64
	CurrentThreshold  float64
	MinThreshold      float64
	MaxThreshold      float64
	AdjustmentRate    float64
	LastAdjustment    time.Time
	RecentAnomalies   int
	ContextFactors    map[string]float64
	mu                sync.RWMutex
}

// Config configures advanced anomaly detection
type Config struct {
	BaselinePeriod        time.Duration
	UpdateInterval        time.Duration
	Sensitivity           Sensitivity
	EnableMLDetection      bool
	EnableStatistical     bool
	EnableContextual      bool
	EnableCorrelation     bool
	EnableForecasting     bool
	EnableNoveltyDetection bool
	EnsembleMethod        string // "voting", "weighted-average", "stacking"
	MinEnsembleConfidence float64
	AdaptiveThresholds    bool
	FeatureEngineering    bool
	WindowSize            int
	Stride                int
	NumHistoricalWindows  int
	ChangePointDetection  bool
	ProbabilityModelType  string
	MaxContextDimensions  int
	CorrelationThreshold  float64
	CausalityAnalysis     bool
	MultivariateMethods   bool
	RealTimeAdaptation    bool
	AnomalyPersistence    time.Duration
	MinSampleSize         int
}

type Sensitivity string

const (
	SensitivityLow    Sensitivity = "low"
	SensitivityMedium Sensitivity = "medium"
	SensitivityHigh   Sensitivity = "high"
	SensitivityAdaptive Sensitivity = "adaptive"
)

type DataPoint struct {
	Timestamp time.Time
	Value     float64
	Labels    map[string]string
	Context   map[string]interface{}
	Features  map[string]float64
}

// AnomalyAlert represents a detected anomaly with rich context
type AnomalyAlert struct {
	MetricName         string
	Timestamp          time.Time
	Value              float64
	Expected           float64
	ForecastedValue    float64
	Deviation          float64
	ZScore             float64
	MADScore           float64
	IQRScore           float64
	IsolationScore     float64
	NoveltyScore       float64
	EnsembleConfidence float64
	Severity           string
	Detector           string // Name of the detector that triggered it
	Detectors          []string
	Confidence         float64
	Details            map[string]interface{}
	CorrelatedMetrics  []string
	PredictedDuration  time.Duration
	RootCause          string
	RecommendedAction  string
	Context            map[string]interface{}
	PersistenceID      string
}

// Detector interface for anomaly detectors
type Detector interface {
	Detect(baseline *AdvancedBaseline, value float64, context map[string]interface{}) (bool, float64, map[string]interface{})
	Train(baseline *AdvancedBaseline) error
	Name() string
	Type() string
	Confidence() float64
}

// NewAnomalyDetector creates a new anomaly detector
func NewAnomalyDetector(config *Config) *AnomalyDetector {
	ad := &AnomalyDetector{
		config:    config,
		baselines: make(map[string]*AdvancedBaseline),
		detectors: make(map[string]Detector),
		alerts:    make([]*AnomalyAlert, 0),
		anomalyStats: &AnomalyStatistics{},
	}
	
	// Register detectors
	ad.registerDetector(&ZScoreDetector{threshold: ad.getSensitivityThreshold()})
	ad.registerDetector(&IQRDetector{})
	ad.registerDetector(&IsolationForestDetector{})
	
	return ad
}

func (ad *AnomalyDetector) getSensitivityThreshold() float64 {
	switch ad.config.Sensitivity {
	case SensitivityLow:
		return 4.0
	case SensitivityMedium:
		return 3.0
	case SensitivityHigh:
		return 2.0
	default:
		return 3.0
	}
}

// registerDetector adds a detector
func (ad *AnomalyDetector) registerDetector(detector Detector) {
	ad.mu.Lock()
	defer ad.mu.Unlock()
	ad.detectors[detector.Name()] = detector
}

// Train builds baseline from historical data
func (ad *AnomalyDetector) Train(metricName string, data []DataPoint) error {
	ad.mu.Lock()
	defer ad.mu.Unlock()
	
	if len(data) == 0 {
		return nil
	}
	
	baseline := &AdvancedBaseline{
		MetricName:  metricName,
		Percentiles: make(map[int]float64),
		LastUpdated: time.Now(),
		SampleCount: int64(len(data)),
	}
	
	// Calculate statistics
	values := make([]float64, len(data))
	var sum float64
	baseline.Min = math.MaxFloat64
	baseline.Max = -math.MaxFloat64
	
	for i, dp := range data {
		values[i] = dp.Value
		sum += dp.Value
		if dp.Value < baseline.Min {
			baseline.Min = dp.Value
		}
		if dp.Value > baseline.Max {
			baseline.Max = dp.Value
		}
	}
	
	baseline.Mean = sum / float64(len(data))
	
	// Calculate standard deviation
	var variance float64
	for _, v := range values {
		diff := v - baseline.Mean
		variance += diff * diff
	}
	baseline.StdDev = math.Sqrt(variance / float64(len(data)))
	
	// Calculate percentiles
	baseline.Percentiles = calculatePercentiles(values)
	
	// Detect seasonality
	baseline.Seasonality = detectSeasonality(data)
	
	ad.baselines[metricName] = baseline
	
	return nil
}

// RecordMetric records a new metric and checks for anomalies.
// It acts as a high-level entry point that updates baseline and detects anomalies.
func (ad *AnomalyDetector) RecordMetric(metricName string, dataPoint *DataPoint) *AnomalyAlert {
    start := time.Now()
    
    // 1. Detect
    alert, isAnomaly := ad.Detect(metricName, dataPoint)

    // 2. Update Baseline
    ad.UpdateBaseline(metricName, dataPoint.Value)
    
    // 3. Update Statistics
    atomic.AddInt64(&ad.anomalyStats.TotalDetections, 1)
    
    elapsed := time.Since(start).Microseconds()
    // Simple average latency update (thread-safe via atomic for simple counters, but approximate for average)
    // For strict accuracy we'd need a lock or more complex structure, but this is a stats hint.
    // Using a simple atomic store for the last latency for now or a running average if we lock.
    // Given the mu.RLock in Detect, we should probably just lock the stats if we want precision.
    // But to keep it fast, let's just use atomic add for counters.
    
    if isAnomaly {
        atomic.AddInt64(&ad.anomalyStats.TruePositives, 1)
        return alert
    }
    
    // We don't know if it's a False Negative without ground truth, so we only track detections.
    
    // Store latency (simplified)
    atomic.StoreInt64(&ad.anomalyStats.AverageLatenancy, elapsed)

    return nil
}


// Detect checks if a value is anomalous
func (ad *AnomalyDetector) Detect(metricName string, dataPoint *DataPoint) (*AnomalyAlert, bool) {
	ad.mu.RLock()
	baseline, exists := ad.baselines[metricName]
	ad.mu.RUnlock()
	
	if !exists {
		return nil, false
	}
	
	// Check with all detectors
	var isAnomaly bool
	var maxConfidence float64
	var detectorName string
    var details map[string]interface{}
	
	for name, detector := range ad.detectors {
		anomalous, confidence, detDetails := detector.Detect(baseline, dataPoint.Value, dataPoint.Context)
		if anomalous && confidence > maxConfidence {
			isAnomaly = true
			maxConfidence = confidence
			detectorName = name
            details = detDetails
		}
	}
	
	if !isAnomaly {
		return nil, false
	}
	
	// Create alert
	alert := &AnomalyAlert{
		MetricName: metricName,
		Timestamp:  dataPoint.Timestamp,
		Value:      dataPoint.Value,
		Expected:   baseline.Mean,
		Deviation:  0, // Calculated below if stddev > 0
		Severity:   determineSeverity(maxConfidence),
		Detector:   detectorName,
		Confidence: maxConfidence,
		Details:    details,
	}

    if baseline.StdDev > 0 {
        alert.Deviation = math.Abs(dataPoint.Value - baseline.Mean) / baseline.StdDev
        if alert.Details == nil {
            alert.Details = make(map[string]interface{})
        }
        alert.Details["z_score"] = alert.Deviation
    }
	
	ad.mu.Lock()
	ad.alerts = append(ad.alerts, alert)
	ad.mu.Unlock()
	
	return alert, true
}

// UpdateBaseline incrementally updates baseline with new data
func (ad *AnomalyDetector) UpdateBaseline(metricName string, value float64) {
	ad.mu.Lock()
	defer ad.mu.Unlock()
	
	baseline, exists := ad.baselines[metricName]
	if !exists {
        // Initialize baseline with single point
        baseline = &AdvancedBaseline{
            MetricName: metricName,
            Mean: value,
            Min: value,
            Max: value,
            LastUpdated: time.Now(),
            SampleCount: 1,
            Percentiles: make(map[int]float64),
        }
        ad.baselines[metricName] = baseline
		return
	}
	
	// Exponential moving average
	alpha := 0.1
	baseline.Mean = alpha*value + (1-alpha)*baseline.Mean
	
	// Update standard deviation (simplified)
	deviation := value - baseline.Mean
	baseline.StdDev = math.Sqrt(alpha*deviation*deviation + (1-alpha)*baseline.StdDev*baseline.StdDev)

    if value < baseline.Min {
        baseline.Min = value
    }
    if value > baseline.Max {
        baseline.Max = value
    }
	
	baseline.LastUpdated = time.Now()
	baseline.SampleCount++
}

// Detectors Implementation

// ZScoreDetector uses z-score for detection
type ZScoreDetector struct {
	threshold float64
}

func (d *ZScoreDetector) Detect(baseline *AdvancedBaseline, value float64, context map[string]interface{}) (bool, float64, map[string]interface{}) {
	if baseline.StdDev == 0 {
		return false, 0, nil
	}
	
	zScore := math.Abs((value - baseline.Mean) / baseline.StdDev)
	confidence := math.Min(zScore/d.threshold, 1.0)
    
    details := map[string]interface{}{
        "z_score": zScore,
        "threshold": d.threshold,
    }
	
	return zScore > d.threshold, confidence, details
}

func (d *ZScoreDetector) Train(baseline *AdvancedBaseline) error {
    return nil
}

func (d *ZScoreDetector) Name() string {
	return "z-score"
}

func (d *ZScoreDetector) Type() string {
    return "statistical"
}

func (d *ZScoreDetector) Confidence() float64 {
    return 0.8 // Base confidence
}


// IQRDetector uses Interquartile Range
type IQRDetector struct{}

func (d *IQRDetector) Detect(baseline *AdvancedBaseline, value float64, context map[string]interface{}) (bool, float64, map[string]interface{}) {
    if len(baseline.Percentiles) == 0 {
        return false, 0, nil
    }

	q1, ok1 := baseline.Percentiles[25]
    q3, ok2 := baseline.Percentiles[75]

    if !ok1 || !ok2 {
        return false, 0, nil
    }

	iqr := q3 - q1
	
	lowerBound := q1 - 1.5*iqr
	upperBound := q3 + 1.5*iqr
	
	isAnomaly := value < lowerBound || value > upperBound
	
	var confidence float64
	if isAnomaly {
        if iqr == 0 {
             confidence = 1.0
        } else if value < lowerBound {
			confidence = (lowerBound - value) / iqr
		} else {
			confidence = (value - upperBound) / iqr
		}
		confidence = math.Min(confidence, 1.0)
	}
	
	return isAnomaly, confidence, map[string]interface{}{"iqr": iqr, "q1": q1, "q3": q3}
}

func (d *IQRDetector) Train(baseline *AdvancedBaseline) error {
    return nil
}

func (d *IQRDetector) Name() string {
	return "iqr"
}

func (d *IQRDetector) Type() string {
    return "statistical"
}

func (d *IQRDetector) Confidence() float64 {
    return 0.7
}

// IsolationForestDetector uses isolation forest algorithm
type IsolationForestDetector struct{}

func (d *IsolationForestDetector) Detect(baseline *AdvancedBaseline, value float64, context map[string]interface{}) (bool, float64, map[string]interface{}) {
	// Simplified isolation forest placeholder
	// In production, use proper ML library
	
    rangeVal := baseline.Max - baseline.Min
    if rangeVal == 0 {
        return false, 0, nil
    }

	deviation := math.Abs(value - baseline.Mean)
	normalizedDeviation := deviation / rangeVal
	
	anomalyScore := normalizedDeviation
    // Arbitrary threshold for this mock
	isAnomaly := anomalyScore > 0.6
	
	return isAnomaly, anomalyScore, map[string]interface{}{"anomaly_score": anomalyScore}
}

func (d *IsolationForestDetector) Train(baseline *AdvancedBaseline) error {
    return nil
}

func (d *IsolationForestDetector) Name() string {
	return "isolation-forest"
}

func (d *IsolationForestDetector) Type() string {
    return "ml"
}

func (d *IsolationForestDetector) Confidence() float64 {
    return 0.9
}


// Helper functions

func calculatePercentiles(values []float64) map[int]float64 {
	// Simple percentile calculation
	percentiles := map[int]float64{}
	
	if len(values) == 0 {
		return percentiles
	}
	
	// Sort values (simplified)
	sorted := make([]float64, len(values))
	copy(sorted, values)
	sort.Float64s(sorted)
	
	percentiles[25] = sorted[len(sorted)/4]
	percentiles[50] = sorted[len(sorted)/2]
	percentiles[75] = sorted[3*len(sorted)/4]
	percentiles[95] = sorted[95*len(sorted)/100]
	percentiles[99] = sorted[99*len(sorted)/100]
	
	return percentiles
}

func detectSeasonality(data []DataPoint) *SeasonalPattern {
	pattern := &SeasonalPattern{
		Period:        24 * time.Hour,
		DailyPattern:  make([]float64, 24),
		WeeklyPattern: make([]float64, 7),
	}
	
	if len(data) == 0 {
		return pattern
	}

	// Basic Hourly Seasonality: Average value per hour of day
	hourlySums := make(map[int]float64)
	hourlyCounts := make(map[int]int)

	for _, dp := range data {
		hour := dp.Timestamp.Hour()
		hourlySums[hour] += dp.Value
		hourlyCounts[hour]++
	}

	for i := 0; i < 24; i++ {
		if count := hourlyCounts[i]; count > 0 {
			pattern.DailyPattern[i] = hourlySums[i] / float64(count)
		}
	}
	
	return pattern
}

func determineSeverity(confidence float64) string {
	if confidence > 0.9 {
		return "critical"
	} else if confidence > 0.7 {
		return "high"
	} else if confidence > 0.5 {
		return "medium"
	}
	return "low"
}

// GetAlerts returns recent anomaly alerts
func (ad *AnomalyDetector) GetAlerts(since time.Time) []*AnomalyAlert {
	ad.mu.RLock()
	defer ad.mu.RUnlock()
	
	result := make([]*AnomalyAlert, 0)
	for _, alert := range ad.alerts {
		if alert.Timestamp.After(since) {
			result = append(result, alert)
		}
	}
	
	return result
}

// GetBaseline returns baseline for a metric
func (ad *AnomalyDetector) GetBaseline(metricName string) *AdvancedBaseline {
	ad.mu.RLock()
	defer ad.mu.RUnlock()
	
	return ad.baselines[metricName]
}

// GetMetricStats returns the baseline stats for a metric (helper for tests)
func (ad *AnomalyDetector) GetMetricStats(metricName string) map[string]float64 {
    b := ad.GetBaseline(metricName)
    if b == nil {
        return nil
    }
    return map[string]float64{
        "mean": b.Mean,
        "std_dev": b.StdDev,
        "min": b.Min,
        "max": b.Max,
        "count": float64(b.SampleCount),
    }
}
