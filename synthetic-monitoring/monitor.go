package syntheticmonitoring

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"sync"
	"time"
)

// SyntheticMonitor performs synthetic checks from multiple locations
type SyntheticMonitor struct {
	mu             sync.RWMutex
	config         *Config
	checks         map[string]*Check
	results        map[string][]*CheckResult
	locations      []string
	running        bool
	ctx            context.Context
	cancel         context.CancelFunc
	checkCancelers map[string]context.CancelFunc
}

type Config struct {
	Locations       []string
	CheckInterval   time.Duration
	Timeout         time.Duration
	MaxRetries      int
	EnableSSL       bool
	EnableAlerts    bool
}

type Check struct {
	ID          string
	Name        string
	Type        CheckType
	Target      string
	Interval    time.Duration
	Timeout     time.Duration
	Assertions  []Assertion
	Locations   []string
	Enabled     bool
}

type CheckType string

const (
	CheckTypeHTTP    CheckType = "http"
	CheckTypeTCP     CheckType = "tcp"
	CheckTypeDNS     CheckType = "dns"
	CheckTypePing    CheckType = "ping"
	CheckTypeSSL     CheckType = "ssl"
	CheckTypeAPI     CheckType = "api"
	CheckTypeBrowser CheckType = "browser"
)

type Assertion struct {
	Type     string
	Property string
	Operator string
	Value    interface{}
}

type CheckResult struct {
	CheckID    string
	Location   string
	Timestamp  time.Time
	Duration   time.Duration
	Success    bool
	StatusCode int
	Error      error
	Metrics    map[string]float64
	Details    map[string]interface{}
}

// NewSyntheticMonitor creates a new synthetic monitor
func NewSyntheticMonitor(config *Config) *SyntheticMonitor {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &SyntheticMonitor{
		config:         config,
		checks:         make(map[string]*Check),
		results:        make(map[string][]*CheckResult),
		checkCancelers: make(map[string]context.CancelFunc),
		locations:      config.Locations,
		ctx:            ctx,
		cancel:         cancel,
	}
}

// AddCheck registers a new synthetic check
func (sm *SyntheticMonitor) AddCheck(check *Check) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	
	if check.ID == "" {
		check.ID = generateCheckID()
	}
	
	if check.Interval == 0 {
		check.Interval = sm.config.CheckInterval
	}
	
	if check.Timeout == 0 {
		check.Timeout = sm.config.Timeout
	}
	
	if len(check.Locations) == 0 {
		check.Locations = sm.locations
	}
	
	sm.checks[check.ID] = check

	if sm.running && check.Enabled {
		sm.startCheckLocked(check)
	}
	return nil
}

// startCheckLocked starts a single check. Caller must hold the lock.
func (sm *SyntheticMonitor) startCheckLocked(check *Check) {
	// If already running, stop it first
	if cancel, ok := sm.checkCancelers[check.ID]; ok {
		cancel()
	}

	ctx, cancel := context.WithCancel(sm.ctx)
	sm.checkCancelers[check.ID] = cancel
	go sm.executeCheckLoop(ctx, check)
}

// GetCheck retrieves a check by ID
func (sm *SyntheticMonitor) GetCheck(id string) (*Check, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	check, ok := sm.checks[id]
	return check, ok
}

// DeleteCheck removes a check by ID and stops it
func (sm *SyntheticMonitor) DeleteCheck(id string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	
	if cancel, ok := sm.checkCancelers[id]; ok {
		cancel()
		delete(sm.checkCancelers, id)
	}
	
	delete(sm.checks, id)
	delete(sm.results, id)
	return nil
}

// ExecuteCheck runs a specific check immediately (useful for testing)
// It uses the first configured location or "local" if none are set.
func (sm *SyntheticMonitor) ExecuteCheck(id string) (*CheckResult, error) {
	sm.mu.RLock()
	check, ok := sm.checks[id]
	sm.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("check not found: %s", id)
	}

	location := "local"
	if len(check.Locations) > 0 {
		location = check.Locations[0]
	}

	result := sm.runCheck(check, location)
	sm.storeResult(result)
	return result, nil
}

// Start begins executing synthetic checks
func (sm *SyntheticMonitor) Start() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.running {
		return nil
	}
	sm.running = true
	
	// Start check executor for each check
	for _, check := range sm.checks {
		if check.Enabled {
			sm.startCheckLocked(check)
		}
	}
	
	return nil
}

// Stop halts all synthetic checks
func (sm *SyntheticMonitor) Stop() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	
	sm.running = false
	// Cancel the main context will cancel all children (check loops)
	sm.cancel()
	
	// Reset context for next Start
	sm.ctx, sm.cancel = context.WithCancel(context.Background())
	sm.checkCancelers = make(map[string]context.CancelFunc)
	
	return nil
}

// executeCheckLoop runs a check continuously
func (sm *SyntheticMonitor) executeCheckLoop(ctx context.Context, check *Check) {
	ticker := time.NewTicker(check.Interval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			sm.executeCheck(check)
		case <-ctx.Done():
			return
		}
	}
}

// executeCheck runs a check from all configured locations
func (sm *SyntheticMonitor) executeCheck(check *Check) {
	var wg sync.WaitGroup
	
	for _, location := range check.Locations {
		wg.Add(1)
		go func(loc string) {
			defer wg.Done()
			result := sm.runCheck(check, loc)
			sm.storeResult(result)
		}(location)
	}
	
	wg.Wait()
}

// runCheck executes a single check from one location
func (sm *SyntheticMonitor) runCheck(check *Check, location string) *CheckResult {
	result := &CheckResult{
		CheckID:   check.ID,
		Location:  location,
		Timestamp: time.Now(),
		Metrics:   make(map[string]float64),
		Details:   make(map[string]interface{}),
	}
	
	ctx, cancel := context.WithTimeout(sm.ctx, check.Timeout)
	defer cancel()
	
	start := time.Now()
	
	switch check.Type {
	case CheckTypeHTTP:
		sm.runHTTPCheck(ctx, check, result)
	case CheckTypeAPI:
		sm.runAPICheck(ctx, check, result)
	case CheckTypeTCP:
		sm.runTCPCheck(ctx, check, result)
	case CheckTypeDNS:
		sm.runDNSCheck(ctx, check, result)
	case CheckTypePing:
		sm.runPingCheck(ctx, check, result)
	case CheckTypeSSL:
		sm.runSSLCheck(ctx, check, result)
	case CheckTypeBrowser:
		sm.runBrowserCheck(ctx, check, result)
	}
	
	result.Duration = time.Since(start)
	
	// Validate assertions
	result.Success = sm.validateAssertions(check, result)
	
	return result
}

// runSSLCheck performs SSL certificate check
func (sm *SyntheticMonitor) runSSLCheck(ctx context.Context, check *Check, result *CheckResult) {
	dialer := &net.Dialer{Timeout: check.Timeout}
	
	// If target doesn't have port, assume 443
	target := check.Target
	if _, _, err := net.SplitHostPort(target); err != nil {
		target = net.JoinHostPort(target, "443")
	}

	conn, err := tls.DialWithDialer(dialer, "tcp", target, &tls.Config{
		InsecureSkipVerify: !sm.config.EnableSSL, // If EnableSSL is false, we skip verification (weird naming but consistent with HTTP)
	})
	
	if err != nil {
		result.Error = err
		result.Success = false
		return
	}
	defer conn.Close()
	
	state := conn.ConnectionState()
	if len(state.PeerCertificates) > 0 {
		cert := state.PeerCertificates[0]
		expiry := cert.NotAfter
		daysRemaining := time.Until(expiry).Hours() / 24
		
		result.Details["expiry"] = expiry
		result.Details["issuer"] = cert.Issuer.CommonName
		result.Metrics["days_remaining"] = daysRemaining
		
		result.Success = true
	} else {
		result.Error = fmt.Errorf("no certificates found")
		result.Success = false
	}
}

// runHTTPCheck performs an HTTP/HTTPS check
func (sm *SyntheticMonitor) runHTTPCheck(ctx context.Context, check *Check, result *CheckResult) {
	client := &http.Client{
		Timeout: check.Timeout,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: !sm.config.EnableSSL,
			},
		},
	}
	
	req, err := http.NewRequestWithContext(ctx, "GET", check.Target, nil)
	if err != nil {
		result.Error = err
		return
	}
	
	// Measure DNS lookup
	dnsStart := time.Now()
	resp, err := client.Do(req)
	result.Metrics["dns_lookup_ms"] = float64(time.Since(dnsStart).Milliseconds())
	
	if err != nil {
		result.Error = err
		return
	}
	defer resp.Body.Close()
	
	result.StatusCode = resp.StatusCode
	result.Metrics["response_time_ms"] = float64(result.Duration.Milliseconds())
	result.Metrics["ttfb_ms"] = float64(time.Since(dnsStart).Milliseconds())
	
	result.Details["status_code"] = resp.StatusCode
	result.Details["content_length"] = resp.ContentLength
	result.Details["headers"] = resp.Header
	
	result.Success = resp.StatusCode >= 200 && resp.StatusCode < 400
}

// runAPICheck performs API-specific checks with validation
func (sm *SyntheticMonitor) runAPICheck(ctx context.Context, check *Check, result *CheckResult) {
	sm.runHTTPCheck(ctx, check, result)
	
	// Additional API-specific validations
	// JSON schema validation, response structure checks, etc.
}

// runTCPCheck performs TCP connection check
func (sm *SyntheticMonitor) runTCPCheck(ctx context.Context, check *Check, result *CheckResult) {
	d := net.Dialer{Timeout: check.Timeout}
	conn, err := d.DialContext(ctx, "tcp", check.Target)
	if err != nil {
		result.Error = err
		result.Success = false
		return
	}
	conn.Close()
	result.Success = true
}

// runDNSCheck performs DNS resolution check
func (sm *SyntheticMonitor) runDNSCheck(ctx context.Context, check *Check, result *CheckResult) {
	r := &net.Resolver{}
	start := time.Now()
	ips, err := r.LookupHost(ctx, check.Target)
	result.Metrics["lookup_time_ms"] = float64(time.Since(start).Milliseconds())

	if err != nil {
		result.Error = err
		result.Success = false
		return
	}

	result.Details["ips"] = ips
	result.Success = len(ips) > 0
}

// runPingCheck performs a ping check using system ping command
func (sm *SyntheticMonitor) runPingCheck(ctx context.Context, check *Check, result *CheckResult) {
	// Use system ping. count=1, wait=timeout
	cmd := exec.CommandContext(ctx, "ping", "-c", "1", "-W", fmt.Sprintf("%d", int(check.Timeout.Seconds())), check.Target)
	
	start := time.Now()
	err := cmd.Run()
	duration := time.Since(start)
	
	result.Metrics["rtt_ms"] = float64(duration.Milliseconds())
	
	if err != nil {
		result.Error = err
		result.Success = false
		return
	}
	
	result.Success = true
}

// runBrowserCheck performs browser-based check (Selenium/Playwright)
func (sm *SyntheticMonitor) runBrowserCheck(ctx context.Context, check *Check, result *CheckResult) {
	// Browser automation requires external tools/drivers
	result.Error = fmt.Errorf("browser check not implemented")
	result.Success = false
}

// validateAssertions checks if all assertions pass
func (sm *SyntheticMonitor) validateAssertions(check *Check, result *CheckResult) bool {
	for _, assertion := range check.Assertions {
		if !sm.evaluateAssertion(assertion, result) {
			return false
		}
	}
	return result.Error == nil && result.Success
}

// evaluateAssertion evaluates a single assertion
func (sm *SyntheticMonitor) evaluateAssertion(assertion Assertion, result *CheckResult) bool {
	switch assertion.Type {
	case "status_code":
		return result.StatusCode == assertion.Value.(int)
	case "response_time":
		return result.Duration < assertion.Value.(time.Duration)
	default:
		return true
	}
}

// storeResult stores check result
func (sm *SyntheticMonitor) storeResult(result *CheckResult) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	
	sm.results[result.CheckID] = append(sm.results[result.CheckID], result)
	
	// Keep only last 1000 results per check
	if len(sm.results[result.CheckID]) > 1000 {
		sm.results[result.CheckID] = sm.results[result.CheckID][1:]
	}
}

// GetResults retrieves check results
func (sm *SyntheticMonitor) GetResults(checkID string, limit int) []*CheckResult {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	
	results := sm.results[checkID]
	count := len(results)
	if limit > 0 && count > limit {
		// Return last 'limit' results
		results = results[count-limit:]
		count = limit
	}

	// Create a copy to avoid race conditions with append in storeResult
	resultCopy := make([]*CheckResult, count)
	copy(resultCopy, results)
	
	return resultCopy
}

// GetUptime calculates uptime percentage
func (sm *SyntheticMonitor) GetUptime(checkID string, duration time.Duration) float64 {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	
	cutoff := time.Now().Add(-duration)
	results := sm.results[checkID]
	
	var total, successful int
	for _, result := range results {
		if result.Timestamp.After(cutoff) {
			total++
			if result.Success {
				successful++
			}
		}
	}
	
	if total == 0 {
		return 100.0
	}
	
	return float64(successful) / float64(total) * 100.0
}

// GetStats returns monitor statistics
func (sm *SyntheticMonitor) GetStats() map[string]interface{} {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	
	totalChecks := 0
	for _, results := range sm.results {
		totalChecks += len(results)
	}
	
	return map[string]interface{}{
		"running":       sm.running,
		"checks_configured": len(sm.checks),
		"total_results": totalChecks,
		"locations":     len(sm.locations),
	}
}

func generateCheckID() string {
	return fmt.Sprintf("check_%d", time.Now().UnixNano())
}
