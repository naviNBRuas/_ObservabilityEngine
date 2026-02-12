package correlation

import "time"

// CorrelationStatistics tracks engine performance
type CorrelationStatistics struct {
	TotalSignalsProcessed    int64
	TotalCorrelationsFound   int64
	TotalRCAAnalyses         int64
	AverageDetectionLatency  int64 // nanoseconds
	P99DetectionLatency      int64
	AverageRCALatency        int64
	P99RCALatency            int64
	CausalityAccuracy        float64
	RCAAccuracy              float64
	FalsePositiveRate        float64
	FalseNegativeRate        float64
	ModelUpdateCount         int64
	LastUpdateTime           time.Time
	EngineHealthScore        float64
}
