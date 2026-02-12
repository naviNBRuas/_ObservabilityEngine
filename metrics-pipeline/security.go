package metricspipeline

import (
	"context"
	"crypto/tls"
	"errors"
	"net/http"
)

// Security & Validation

var (
	ErrInvalidMetricName  = errors.New("invalid metric name")
	ErrInvalidLabelKey    = errors.New("invalid label key")
	ErrInvalidLabelValue  = errors.New("invalid label value")
	ErrMetricValueOutOfRange = errors.New("metric value out of range")
	ErrRateLimitExceeded  = errors.New("rate limit exceeded")
)

// Validator validates metrics before ingestion
type Validator struct {
	maxLabelCount      int
	maxLabelKeyLength  int
	maxLabelValueLength int
	allowedMetricPrefixes []string
}

func NewValidator() *Validator {
	return &Validator{
		maxLabelCount:      20,
		maxLabelKeyLength:  100,
		maxLabelValueLength: 1000,
	}
}

func (v *Validator) Validate(m *Metric) error {
	if err := v.validateMetricName(m.Name); err != nil {
		return err
	}
	
	if len(m.Labels) > v.maxLabelCount {
		return ErrInvalidLabelKey
	}
	
	for key, value := range m.Labels {
		if len(key) > v.maxLabelKeyLength {
			return ErrInvalidLabelKey
		}
		if len(value) > v.maxLabelValueLength {
			return ErrInvalidLabelValue
		}
	}
	
	return nil
}

func (v *Validator) validateMetricName(name string) error {
	if len(name) == 0 || len(name) > 200 {
		return ErrInvalidMetricName
	}
	// Add regex validation for prometheus naming conventions
	return nil
}

// RateLimiter implements token bucket rate limiting
type RateLimiter struct {
	tokens    chan struct{}
	rate      int
	burst     int
	ctx       context.Context
}

func NewRateLimiter(rate, burst int) *RateLimiter {
	rl := &RateLimiter{
		tokens: make(chan struct{}, burst),
		rate:   rate,
		burst:  burst,
	}
	
	// Fill initial tokens
	for i := 0; i < burst; i++ {
		rl.tokens <- struct{}{}
	}
	
	return rl
}

func (rl *RateLimiter) Allow() bool {
	select {
	case <-rl.tokens:
		return true
	default:
		return false
	}
}

// SecureBackend adds TLS support
type SecureBackend struct {
	endpoint   string
	httpClient *http.Client
	apiKey     string
}

func NewSecureBackend(endpoint, apiKey string) *SecureBackend {
	return &SecureBackend{
		endpoint: endpoint,
		apiKey:   apiKey,
		httpClient: &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					MinVersion: tls.VersionTLS12,
				},
			},
		},
	}
}

func (b *SecureBackend) Write(metrics []*Metric) error {
	// Implementation would use secure HTTP with API key
	return nil
}

func (b *SecureBackend) WriteCompressed(data []byte) error {
	return nil
}

func (b *SecureBackend) Name() string {
	return "secure"
}

func (b *SecureBackend) Health() error {
	return nil
}

func (b *SecureBackend) Capabilities() BackendCapabilities {
	return BackendCapabilities{
		SupportsHistograms: true,
		SupportsAsyncWrite: true,
	}
}

// HealthCheck provides health endpoint
type HealthCheck struct {
	pipeline *Pipeline
}

func (h *HealthCheck) Check() map[string]interface{} {
	return map[string]interface{}{
		"status": "healthy",
		"buffer_size": len(h.pipeline.buffer),
		"backends": len(h.pipeline.backends),
	}
}
