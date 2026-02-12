// Package rum provides Real User Monitoring (RUM) and browser performance tracking.
package rum

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// Exporter defines the interface for exporting RUM data.
type Exporter interface {
	Export(ctx context.Context, data ExportData) error
}

// ExportData contains the data to be exported.
type ExportData struct {
	PageMetrics  []PageMetrics
	WebVitals    []CoreWebVitals
	Events       []UserEvent
	ErrorReports []ErrorReport
}

// NoopExporter is a default exporter that does nothing.
type NoopExporter struct{}

func (e *NoopExporter) Export(ctx context.Context, data ExportData) error {
	return nil
}

// RUMCollector collects browser performance metrics and user interactions.
type RUMCollector struct {
	config       Config
	exporter     Exporter
	sessions     map[string]*UserSession
	pageMetrics  []PageMetrics
	vitals       []CoreWebVitals
	events       []UserEvent
	errorReports []ErrorReport

	mu sync.RWMutex

	// Performance tracking
	totalSessions  int64
	totalErrors    int64
	totalPageViews int64

	// Background processing
	shutdownCh chan struct{}
	wg         sync.WaitGroup
}

// Config configures RUM collection.
type Config struct {
	ApplicationID string
	Enabled       bool

	// Sampling
	SessionSampleRate float64
	ErrorSampleRate   float64

	// Collection settings
	CaptureConsoleErrors    bool
	CaptureNetworkErrors    bool
	CaptureRejectedPromises bool
	CaptureUserInteractions bool

	// Performance settings
	CapturePageMetrics      bool
	CaptureResourceMetrics  bool
	CaptureNavigationTiming bool

	// Core Web Vitals
	CaptureWebVitals bool

	// Session tracking
	SessionTimeout     time.Duration
	MaxSessionDuration time.Duration

	// Data limits
	MaxEventCount      int
	MaxErrorCount      int
	EventFlushInterval time.Duration
}

// UserSession represents a user's browsing session.
type UserSession struct {
	SessionID        string
	UserID           string
	StartTime        time.Time
	LastActivityTime time.Time
	PageViews        []string
	Events           []UserEvent
	Errors           []ErrorReport
	Performance      SessionPerformance
	Location         LocationInfo
	UserAgent        string
	ViewportSize     Viewport
	IsActive         bool
}

// SessionPerformance tracks performance metrics across a session.
type SessionPerformance struct {
	TotalPageLoadTime   time.Duration
	AveragePageLoadTime time.Duration
	MaxPageLoadTime     time.Duration
	MinPageLoadTime     time.Duration
	ResourceCount       int
	ErrorCount          int
	InteractionCount    int
}

// LocationInfo represents user location.
type LocationInfo struct {
	Country   string
	Region    string
	City      string
	Latitude  float64
	Longitude float64
	ISP       string
	Timezone  string
}

// Viewport represents browser viewport.
type Viewport struct {
	Width  int
	Height int
	DPR    float64 // Device pixel ratio
}

// PageMetrics represents metrics for a single page.
type PageMetrics struct {
	SessionID string
	PageURL   string
	Timestamp time.Time
	UserAgent string

	// Timing metrics
	NavigationStart  time.Time
	DomLoading       time.Duration
	DomInteractive   time.Duration
	DomContentLoaded time.Duration
	PageLoadTime     time.Duration

	// Resource timing
	ResourceCount     int
	TotalResourceSize int64
	CachedResources   int
	UncachedResources int

	// Network timing
	DNS             time.Duration
	TCP             time.Duration
	TLS             time.Duration
	TTFB            time.Duration
	ContentDownload time.Duration

	// Memory
	JSHeapSizeLimit int64
	JSHeapSizeUsed  int64

	// Rendering
	FirstPaint             time.Duration
	FirstContentfulPaint   time.Duration
	LargestContentfulPaint time.Duration
}

// CoreWebVitals represents Google's Core Web Vitals.
type CoreWebVitals struct {
	SessionID string
	PageURL   string
	Timestamp time.Time

	// LCP - Largest Contentful Paint (good < 2.5s)
	LargestContentfulPaint time.Duration
	LCPTarget              string // "good", "needs-improvement", "poor"

	// FID - First Input Delay (good < 100ms)
	FirstInputDelay time.Duration
	FIDTarget       string

	// CLS - Cumulative Layout Shift (good < 0.1)
	CumulativeLayoutShift float64
	CLSTarget             string

	// Additional vitals
	TimeToFirstByte      time.Duration
	FirstContentfulPaint time.Duration
	SpeedIndex           time.Duration

	// Overall score
	PerformanceScore   int // 0-100
	SEOScore           int
	AccessibilityScore int
	BestPracticesScore int
	PWAScore           int
}

// UserEvent represents a user interaction event.
type UserEvent struct {
	EventID         string
	SessionID       string
	Timestamp       time.Time
	EventType       string // "click", "scroll", "input", "navigation"
	ElementSelector string
	ElementText     string
	PageURL         string

	// Click event
	ClickX int
	ClickY int
	Button int

	// Scroll event
	ScrollPercentage float64
	ScrollDepth      int

	// Navigation event
	NavigationType string // "navigate", "reload", "back_forward", "prerender"

	// Custom data
	CustomData map[string]interface{}
}

// ErrorReport represents a reported error.
type ErrorReport struct {
	ErrorID   string
	SessionID string
	Timestamp time.Time

	// Error details
	Message string
	Stack   string
	Source  string // "console", "network", "resource", "unhandled-rejection"
	Level   string // "error", "warn", "info"

	// Context
	PageURL   string
	UserAgent string

	// Network errors
	Status     int
	StatusText string
	Method     string

	// Resource loading
	ResourceURL  string
	ResourceType string // "image", "script", "stylesheet", "fetch", "xhr"

	// Custom context
	Context         map[string]interface{}
	BreadcrumbTrail []Breadcrumb
}

// Breadcrumb represents a navigation breadcrumb.
type Breadcrumb struct {
	Timestamp time.Time
	Category  string
	Message   string
	Level     string
	Data      map[string]interface{}
}

// UserInteractionMetrics tracks user interaction patterns.
type UserInteractionMetrics struct {
	ClickCount        int
	ScrollCount       int
	MouseMoveCount    int
	KeyPressCount     int
	FormInteractions  int
	TimeToFirstClick  time.Duration
	TimeToFirstScroll time.Duration
	EngagementScore   float64 // 0-100
}

// NewRUMCollector creates a new RUM collector.
func NewRUMCollector(config Config, exporter Exporter) (*RUMCollector, error) {
	if config.ApplicationID == "" {
		return nil, fmt.Errorf("application ID is required")
	}

	if config.SessionSampleRate == 0 {
		config.SessionSampleRate = 1.0
	}

	if config.ErrorSampleRate == 0 {
		config.ErrorSampleRate = 1.0
	}

	if config.SessionTimeout == 0 {
		config.SessionTimeout = 15 * time.Minute
	}

	if config.MaxSessionDuration == 0 {
		config.MaxSessionDuration = 24 * time.Hour
	}

	if config.MaxEventCount == 0 {
		config.MaxEventCount = 1000
	}

	if config.MaxErrorCount == 0 {
		config.MaxErrorCount = 100
	}

	if config.EventFlushInterval == 0 {
		config.EventFlushInterval = 10 * time.Second
	}

	if exporter == nil {
		exporter = &NoopExporter{}
	}

	collector := &RUMCollector{
		config:       config,
		exporter:     exporter,
		sessions:     make(map[string]*UserSession),
		pageMetrics:  make([]PageMetrics, 0, 100),
		vitals:       make([]CoreWebVitals, 0, 100),
		events:       make([]UserEvent, 0, 100),
		errorReports: make([]ErrorReport, 0, 100),
		shutdownCh:   make(chan struct{}),
	}

	return collector, nil
}

// Start begins the background processing for the collector (flushing, cleanup).
func (c *RUMCollector) Start() {
	c.wg.Add(1)
	go c.runBackgroundLoop()
}

// Stop gracefully stops the collector and flushes remaining data.
func (c *RUMCollector) Stop() {
	close(c.shutdownCh)
	c.wg.Wait()
}

func (c *RUMCollector) runBackgroundLoop() {
	defer c.wg.Done()
	ticker := time.NewTicker(c.config.EventFlushInterval)
	cleanupTicker := time.NewTicker(time.Minute) // Check for expired sessions every minute
	defer ticker.Stop()
	defer cleanupTicker.Stop()

	for {
		select {
		case <-c.shutdownCh:
			c.Flush()
			return
		case <-ticker.C:
			c.Flush()
		case <-cleanupTicker.C:
			c.cleanupSessions()
		}
	}
}

// Flush forces a flush of collected data to the exporter.
func (c *RUMCollector) Flush() {
	c.mu.Lock()
	if len(c.pageMetrics) == 0 && len(c.vitals) == 0 && len(c.events) == 0 && len(c.errorReports) == 0 {
		c.mu.Unlock()
		return
	}

	data := ExportData{
		PageMetrics:  c.pageMetrics,
		WebVitals:    c.vitals,
		Events:       c.events,
		ErrorReports: c.errorReports,
	}

	// Reset buffers
	c.pageMetrics = make([]PageMetrics, 0, 100)
	c.vitals = make([]CoreWebVitals, 0, 100)
	c.events = make([]UserEvent, 0, 100)
	c.errorReports = make([]ErrorReport, 0, 100)
	c.mu.Unlock()

	// Export outside the lock
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := c.exporter.Export(ctx, data); err != nil {
		log.Printf("RUM: failed to export data: %v", err)
		// Potential improvement: retry logic or re-buffer critical data
	}
}

func (c *RUMCollector) cleanupSessions() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for id, session := range c.sessions {
		if !session.IsActive {
			// Remove inactive sessions that have been around for a while?
			// For now, we only rely on timeouts.
			// But wait, if they are explicitly ended, we might want to keep them for a bit or dump them?
			// The original code kept them forever.
			// Let's remove them if they are done.
			delete(c.sessions, id)
			continue
		}

		// Check for timeout (inactivity)
		if now.Sub(session.LastActivityTime) > c.config.SessionTimeout {
			session.IsActive = false
			// We can delete it now or wait for next cycle. Let's delete to free memory.
			// Ideally, we would want to export the session summary before deleting.
			// But ExportData is currently stream-based events.
			// We'll just delete for memory safety.
			delete(c.sessions, id)
			continue
		}

		// Check for max duration
		if now.Sub(session.StartTime) > c.config.MaxSessionDuration {
			session.IsActive = false
			delete(c.sessions, id)
		}
	}
}

// StartSession starts a new user session
func (c *RUMCollector) StartSession(userID, location, userAgent string) *UserSession {
	c.mu.Lock()
	defer c.mu.Unlock()

	session := &UserSession{
		SessionID:        generateSessionID(),
		UserID:           userID,
		StartTime:        time.Now(),
		LastActivityTime: time.Now(),
		PageViews:        []string{},
		Events:           []UserEvent{},
		Errors:           []ErrorReport{},
		IsActive:         true,
		UserAgent:        userAgent,
	}

	c.sessions[session.SessionID] = session
	c.totalSessions++

	return session
}

// EndSession ends a user session
func (c *RUMCollector) EndSession(sessionID string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if session, ok := c.sessions[sessionID]; ok {
		session.IsActive = false
	}
}

// RecordPageLoad records page load metrics
func (c *RUMCollector) RecordPageLoad(sessionID string, metrics PageMetrics) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	session, ok := c.sessions[sessionID]
	if !ok {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	metrics.SessionID = sessionID
	metrics.Timestamp = time.Now()

	c.pageMetrics = append(c.pageMetrics, metrics)
	c.totalPageViews++

	// Update session performance
	session.PageViews = append(session.PageViews, metrics.PageURL)
	session.LastActivityTime = time.Now()

	// Update session performance stats
	session.Performance.TotalPageLoadTime += metrics.PageLoadTime
	session.Performance.ResourceCount += metrics.ResourceCount

	if session.Performance.MaxPageLoadTime < metrics.PageLoadTime {
		session.Performance.MaxPageLoadTime = metrics.PageLoadTime
	}

	if session.Performance.MinPageLoadTime == 0 || session.Performance.MinPageLoadTime > metrics.PageLoadTime {
		session.Performance.MinPageLoadTime = metrics.PageLoadTime
	}

	return nil
}

// RecordWebVitals records Core Web Vitals
func (c *RUMCollector) RecordWebVitals(sessionID string, vitals CoreWebVitals) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	_, ok := c.sessions[sessionID]
	if !ok {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	vitals.SessionID = sessionID
	vitals.Timestamp = time.Now()

	// Evaluate web vitals
	vitals.LCPTarget = evaluateValue("lcp", vitals.LargestContentfulPaint)
	vitals.FIDTarget = evaluateValue("fid", vitals.FirstInputDelay)
	vitals.CLSTarget = evaluateValueFloat("cls", vitals.CumulativeLayoutShift)

	// Calculate performance score (simplified)
	vitals.PerformanceScore = calculatePerformanceScore(&vitals)

	c.vitals = append(c.vitals, vitals)

	return nil
}

// RecordEvent records a user interaction event
func (c *RUMCollector) RecordEvent(sessionID string, event UserEvent) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	session, ok := c.sessions[sessionID]
	if !ok {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	event.SessionID = sessionID
	event.EventID = generateEventID()
	event.Timestamp = time.Now()

	if !c.config.CaptureUserInteractions {
		return nil
	}

	// We don't check buffer size here anymore, we rely on flush.
	// But we might want a hard limit to prevent OOM if flush fails or is slow.
	if len(c.events) >= c.config.MaxEventCount*10 { // Allow some burst
		return fmt.Errorf("event buffer is full")
	}

	c.events = append(c.events, event)
	session.Events = append(session.Events, event)
	session.LastActivityTime = time.Now()
	session.Performance.InteractionCount++

	return nil
}

// RecordError records an error
func (c *RUMCollector) RecordError(sessionID string, err ErrorReport) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	session, ok := c.sessions[sessionID]
	if !ok {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	err.ErrorID = generateErrorID()
	err.SessionID = sessionID
	err.Timestamp = time.Now()

	if len(c.errorReports) >= c.config.MaxErrorCount*10 {
		// Drop oldest? Or reject?
		// Simple rejection for now
		return fmt.Errorf("error buffer is full")
	}

	c.errorReports = append(c.errorReports, err)
	session.Errors = append(session.Errors, err)
	session.LastActivityTime = time.Now()
	session.Performance.ErrorCount++
	c.totalErrors++

	return nil
}

// GetSession returns a user session
func (c *RUMCollector) GetSession(sessionID string) *UserSession {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.sessions[sessionID]
}

// GetPageMetrics returns all page metrics currently in buffer
func (c *RUMCollector) GetPageMetrics() []PageMetrics {
	c.mu.RLock()
	defer c.mu.RUnlock()

	metrics := make([]PageMetrics, len(c.pageMetrics))
	copy(metrics, c.pageMetrics)
	return metrics
}

// GetWebVitals returns all recorded web vitals currently in buffer
func (c *RUMCollector) GetWebVitals() []CoreWebVitals {
	c.mu.RLock()
	defer c.mu.RUnlock()

	vitals := make([]CoreWebVitals, len(c.vitals))
	copy(vitals, c.vitals)
	return vitals
}

// GetStatistics returns RUM statistics
func (c *RUMCollector) GetStatistics() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	activeSessions := 0
	for _, session := range c.sessions {
		if session.IsActive {
			activeSessions++
		}
	}

	return map[string]interface{}{
		"total_sessions":       c.totalSessions,
		"active_sessions":      activeSessions,
		"total_page_views":     c.totalPageViews,
		"total_errors":         c.totalErrors,
		"page_metrics_buffer":  len(c.pageMetrics),
		"vitals_buffer":        len(c.vitals),
		"events_buffer":        len(c.events),
		"error_reports_buffer": len(c.errorReports),
	}
}

// Helper functions

func generateSessionID() string {
	return fmt.Sprintf("session_%d", time.Now().UnixNano())
}

func generateEventID() string {
	return fmt.Sprintf("event_%d", time.Now().UnixNano())
}

func generateErrorID() string {
	return fmt.Sprintf("error_%d", time.Now().UnixNano())
}

func evaluateValue(metricType string, value time.Duration) string {
	switch metricType {
	case "lcp":
		// LCP: good < 2.5s, needs improvement < 4s, poor >= 4s
		if value < 2500*time.Millisecond {
			return "good"
		} else if value < 4*time.Second {
			return "needs-improvement"
		}
		return "poor"
	case "fid":
		// FID: good < 100ms, needs improvement < 300ms, poor >= 300ms
		if value < 100*time.Millisecond {
			return "good"
		} else if value < 300*time.Millisecond {
			return "needs-improvement"
		}
		return "poor"
	}
	return "unknown"
}

func evaluateValueFloat(metricType string, value float64) string {
	if metricType == "cls" {
		// CLS: good < 0.1, needs improvement < 0.25, poor >= 0.25
		if value < 0.1 {
			return "good"
		} else if value < 0.25 {
			return "needs-improvement"
		}
		return "poor"
	}
	return "unknown"
}

func calculatePerformanceScore(vitals *CoreWebVitals) int {
	score := 100

	// Deduct points based on metrics
	if vitals.LCPTarget == "needs-improvement" {
		score -= 20
	} else if vitals.LCPTarget == "poor" {
		score -= 40
	}

	if vitals.FIDTarget == "needs-improvement" {
		score -= 20
	} else if vitals.FIDTarget == "poor" {
		score -= 40
	}

	if vitals.CLSTarget == "needs-improvement" {
		score -= 20
	} else if vitals.CLSTarget == "poor" {
		score -= 40
	}

	if score < 0 {
		score = 0
	}

	return score
}

// SessionAnalytics provides analytics for sessions
type SessionAnalytics struct {
	TotalSessions          int
	AvgSessionDuration     time.Duration
	AvgPageViewsPerSession float64
	BounceRate             float64
	ConversionRate         float64
	ErrorRate              float64
}

// CalculateSessionAnalytics calculates analytics from sessions currently in memory.
// Note: This only calculates based on active/recent sessions in memory.
func (c *RUMCollector) CalculateSessionAnalytics() SessionAnalytics {
	c.mu.RLock()
	defer c.mu.RUnlock()

	analytics := SessionAnalytics{}

	if len(c.sessions) == 0 {
		return analytics
	}

	analytics.TotalSessions = len(c.sessions)

	totalDuration := time.Duration(0)
	totalPageViews := 0

	for _, session := range c.sessions {
		totalDuration += time.Since(session.StartTime)
		totalPageViews += len(session.PageViews)
	}

	analytics.AvgSessionDuration = totalDuration / time.Duration(len(c.sessions))
	analytics.AvgPageViewsPerSession = float64(totalPageViews) / float64(len(c.sessions))
	if c.totalPageViews > 0 {
		analytics.ErrorRate = float64(c.totalErrors) / float64(c.totalPageViews)
	}

	return analytics
}
