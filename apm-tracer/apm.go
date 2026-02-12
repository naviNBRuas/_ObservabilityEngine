// Package apmtracer provides Application Performance Monitoring with deep
// transaction tracing, database query analysis, and error tracking.
package apmtracer

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"runtime"
	"sync"
	"time"
)

// APM is the main APM tracer
type APM struct {
	config       Config
	transactions map[string]*Transaction
	mu           sync.RWMutex
	
	// Performance tracking
	dbQueries    []DBQuery
	httpRequests []HTTPRequest
	errors       []ErrorEvent
	
	// Analytics
	transactionStats map[string]*TransactionStats
	
	// Background workers
	shutdown chan struct{}
	wg       sync.WaitGroup
}

// Config configures the APM tracer
type Config struct {
	ServiceName    string
	Environment    string
	ServerURL      string
	SecretToken    string
	
	// Transaction settings
	TransactionMaxSpans     int
	TransactionSampleRate   float64
	TransactionIgnoreURLs   []string
	
	// Database settings
	CaptureDBStatements     bool
	CaptureDBStacktrace     bool
	DBStatementMaxLength    int
	
	// Error settings
	CaptureErrorStacktrace  bool
	StacktraceLimit         int
	
	// Performance
	FlushInterval           time.Duration
	MaxQueueSize            int
	MetricsInterval         time.Duration
	
	// Features
	CaptureBody             bool
	CaptureHeaders          bool
	SanitizeFieldNames      []string
}

// Transaction represents a monitored transaction
type Transaction struct {
	ID          string
	Type        string
	Name        string
	StartTime   time.Time
	Duration    time.Duration
	Result      string
	Context     TransactionContext
	Spans       []*Span
	Outcome     string
	SampleRate  float64
	
	// Performance metrics
	CPUTime     time.Duration
	MemoryDelta int64
	
	mu sync.Mutex
}

// TransactionContext holds transaction metadata
type TransactionContext struct {
	Request  *RequestContext
	Response *ResponseContext
	User     *UserContext
	Custom   map[string]interface{}
	Tags     map[string]string
}

// RequestContext captures HTTP request details
type RequestContext struct {
	Method      string
	URL         string
	Headers     map[string]string
	Body        string
	HTTPVersion string
	RemoteAddr  string
}

// ResponseContext captures HTTP response details
type ResponseContext struct {
	StatusCode int
	Headers    map[string]string
	Finished   bool
}

// UserContext captures user information
type UserContext struct {
	ID       string
	Email    string
	Username string
}

// Span represents a span within a transaction
type Span struct {
	ID          string
	TransactionID string
	ParentID    string
	Type        string
	Subtype     string
	Action      string
	Name        string
	StartTime   time.Time
	Duration    time.Duration
	Stacktrace  []StackFrame
	Context     SpanContext
	Outcome     string
}

// SpanContext holds span metadata
type SpanContext struct {
	DB          *DBContext
	HTTP        *HTTPContext
	Destination *DestinationContext
}

// DBContext captures database operation details
type DBContext struct {
	Instance  string
	Statement string
	Type      string
	User      string
	RowsAffected int64
}

// HTTPContext captures HTTP operation details
type HTTPContext struct {
	Method     string
	URL        string
	StatusCode int
}

// DestinationContext captures destination service details
type DestinationContext struct {
	Address string
	Port    int
	Service string
}

// StackFrame represents a single stack frame
type StackFrame struct {
	Filename string
	Function string
	Line     int
	Module   string
}

// DBQuery tracks database query performance
type DBQuery struct {
	Query     string
	Duration  time.Duration
	RowsAffected int64
	Timestamp time.Time
	Error     error
}

// HTTPRequest tracks HTTP request performance
type HTTPRequest struct {
	Method     string
	URL        string
	StatusCode int
	Duration   time.Duration
	Timestamp  time.Time
	Error      error
}

// ErrorEvent represents an error occurrence
type ErrorEvent struct {
	ID            string
	TransactionID string
	Timestamp     time.Time
	Exception     Exception
	Log           LogError
	Context       ErrorContext
}

// Exception represents an exception/panic
type Exception struct {
	Message    string
	Type       string
	Module     string
	Stacktrace []StackFrame
	Handled    bool
}

// LogError represents a logged error
type LogError struct {
	Message       string
	Level         string
	LoggerName    string
	ParamMessage  string
	Stacktrace    []StackFrame
}

// ErrorContext holds error metadata
type ErrorContext struct {
	Request  *RequestContext
	Response *ResponseContext
	User     *UserContext
	Custom   map[string]interface{}
	Tags     map[string]string
}

// TransactionStats tracks transaction statistics
type TransactionStats struct {
	Count       int64
	TotalTime   time.Duration
	MinTime     time.Duration
	MaxTime     time.Duration
	ErrorCount  int64
	LastSeen    time.Time
}

// NewAPM creates a new APM tracer
func NewAPM(config Config) (*APM, error) {
	if config.ServiceName == "" {
		return nil, fmt.Errorf("service name is required")
	}
	
	if config.TransactionMaxSpans == 0 {
		config.TransactionMaxSpans = 500
	}
	
	if config.TransactionSampleRate == 0 {
		config.TransactionSampleRate = 1.0
	}
	
	if config.DBStatementMaxLength == 0 {
		config.DBStatementMaxLength = 10000
	}
	
	if config.StacktraceLimit == 0 {
		config.StacktraceLimit = 50
	}
	
	if config.FlushInterval == 0 {
		config.FlushInterval = 10 * time.Second
	}
	
	if config.MaxQueueSize == 0 {
		config.MaxQueueSize = 1000
	}
	
	if config.MetricsInterval == 0 {
		config.MetricsInterval = 30 * time.Second
	}
	
	apm := &APM{
		config:           config,
		transactions:     make(map[string]*Transaction),
		dbQueries:        []DBQuery{},
		httpRequests:     []HTTPRequest{},
		errors:           []ErrorEvent{},
		transactionStats: make(map[string]*TransactionStats),
		shutdown:         make(chan struct{}),
	}
	
	// Start background workers
	apm.wg.Add(2)
	go apm.flushWorker()
	go apm.metricsWorker()
	
	return apm, nil
}

// StartTransaction starts a new transaction
func (a *APM) StartTransaction(name, txType string) *Transaction {
	tx := &Transaction{
		ID:         generateID(),
		Type:       txType,
		Name:       name,
		StartTime:  time.Now(),
		SampleRate: a.config.TransactionSampleRate,
		Spans:      []*Span{},
		Context: TransactionContext{
			Custom: make(map[string]interface{}),
			Tags:   make(map[string]string),
		},
	}
	
	a.mu.Lock()
	a.transactions[tx.ID] = tx
	a.mu.Unlock()
	
	return tx
}

// End ends the transaction
func (t *Transaction) End() {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	t.Duration = time.Since(t.StartTime)
	
	// Determine outcome
	if t.Result == "" {
		t.Result = "success"
		t.Outcome = "success"
	}
}

// StartSpan starts a new span within the transaction
func (t *Transaction) StartSpan(name, spanType, action string) *Span {
	t.mu.Lock()
	defer t.mu.Unlock()
	
	if len(t.Spans) >= 500 { // Max spans limit
		return nil
	}
	
	span := &Span{
		ID:            generateID(),
		TransactionID: t.ID,
		Type:          spanType,
		Action:        action,
		Name:          name,
		StartTime:     time.Now(),
		Context:       SpanContext{},
	}
	
	t.Spans = append(t.Spans, span)
	return span
}

// End ends the span
func (s *Span) End() {
	s.Duration = time.Since(s.StartTime)
	
	// Determine outcome
	if s.Outcome == "" {
		s.Outcome = "success"
	}
}

// SetDBContext sets database context for the span
func (s *Span) SetDBContext(instance, statement, dbType string, rowsAffected int64) {
	s.Context.DB = &DBContext{
		Instance:     instance,
		Statement:    statement,
		Type:         dbType,
		RowsAffected: rowsAffected,
	}
}

// SetHTTPContext sets HTTP context for the span
func (s *Span) SetHTTPContext(method, url string, statusCode int) {
	s.Context.HTTP = &HTTPContext{
		Method:     method,
		URL:        url,
		StatusCode: statusCode,
	}
}

// CaptureError captures an error event
func (a *APM) CaptureError(err error, tx *Transaction) {
	if err == nil {
		return
	}
	
	errorEvent := ErrorEvent{
		ID:        generateID(),
		Timestamp: time.Now(),
		Exception: Exception{
			Message: err.Error(),
			Type:    fmt.Sprintf("%T", err),
			Handled: true,
		},
		Context: ErrorContext{
			Custom: make(map[string]interface{}),
			Tags:   make(map[string]string),
		},
	}
	
	if tx != nil {
		errorEvent.TransactionID = tx.ID
		errorEvent.Context.Request = tx.Context.Request
		errorEvent.Context.User = tx.Context.User
	}
	
	// Capture stack trace if enabled
	if a.config.CaptureErrorStacktrace {
		errorEvent.Exception.Stacktrace = captureStacktrace(a.config.StacktraceLimit)
	}
	
	a.mu.Lock()
	a.errors = append(a.errors, errorEvent)
	
	// Update transaction stats
	if tx != nil {
		if stats, ok := a.transactionStats[tx.Name]; ok {
			stats.ErrorCount++
		}
	}
	a.mu.Unlock()
}

// InstrumentHTTPHandler wraps an HTTP handler with APM
func (a *APM) InstrumentHTTPHandler(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tx := a.StartTransaction(r.Method+" "+r.URL.Path, "request")
		defer tx.End()
		
		// Capture request context
		tx.Context.Request = &RequestContext{
			Method:      r.Method,
			URL:         r.URL.String(),
			HTTPVersion: r.Proto,
			RemoteAddr:  r.RemoteAddr,
		}
		
		if a.config.CaptureHeaders {
			tx.Context.Request.Headers = make(map[string]string)
			for k, v := range r.Header {
				tx.Context.Request.Headers[k] = v[0]
			}
		}
		
		// Wrap response writer
		wrapped := &apmResponseWriter{ResponseWriter: w}
		
		// Handle panics
		defer func() {
			if rec := recover(); rec != nil {
				tx.Result = "error"
				tx.Outcome = "failure"
				a.CaptureError(fmt.Errorf("panic: %v", rec), tx)
				panic(rec)
			}
		}()
		
		handler.ServeHTTP(wrapped, r)
		
		// Capture response context
		tx.Context.Response = &ResponseContext{
			StatusCode: wrapped.statusCode,
			Finished:   true,
		}
		
		if wrapped.statusCode >= 500 {
			tx.Result = "HTTP 5xx"
			tx.Outcome = "failure"
		} else if wrapped.statusCode >= 400 {
			tx.Result = "HTTP 4xx"
			tx.Outcome = "failure"
		} else {
			tx.Result = "HTTP 2xx"
			tx.Outcome = "success"
		}
		
		// Update statistics
		a.updateTransactionStats(tx)
	})
}

type apmResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *apmResponseWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

// InstrumentDB wraps a database connection with APM
func (a *APM) InstrumentDB(db *sql.DB, driverName string) *APMDB {
	return &APMDB{
		DB:         db,
		apm:        a,
		driverName: driverName,
	}
}

// APMDB is an instrumented database connection
type APMDB struct {
	*sql.DB
	apm        *APM
	driverName string
}

// QueryContext executes a query with APM tracking
func (db *APMDB) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	tx := extractTransaction(ctx)
	
	var span *Span
	if tx != nil {
		span = tx.StartSpan("db.query", "db", db.driverName)
		if span != nil {
			defer span.End()
			
			if db.apm.config.CaptureDBStatements {
				truncated := query
				if len(query) > db.apm.config.DBStatementMaxLength {
					truncated = query[:db.apm.config.DBStatementMaxLength] + "..."
				}
				span.SetDBContext("", truncated, db.driverName, 0)
			}
		}
	}
	
	start := time.Now()
	rows, err := db.DB.QueryContext(ctx, query, args...)
	duration := time.Since(start)
	
	// Track query performance
	db.apm.mu.Lock()
	db.apm.dbQueries = append(db.apm.dbQueries, DBQuery{
		Query:     query,
		Duration:  duration,
		Timestamp: start,
		Error:     err,
	})
	db.apm.mu.Unlock()
	
	if span != nil && err != nil {
		span.Outcome = "failure"
	}
	
	return rows, err
}

// ExecContext executes a statement with APM tracking
func (db *APMDB) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	tx := extractTransaction(ctx)
	
	var span *Span
	if tx != nil {
		span = tx.StartSpan("db.exec", "db", db.driverName)
		if span != nil {
			defer span.End()
		}
	}
	
	start := time.Now()
	result, err := db.DB.ExecContext(ctx, query, args...)
	duration := time.Since(start)
	
	var rowsAffected int64
	if result != nil {
		rowsAffected, _ = result.RowsAffected()
	}
	
	if span != nil && db.apm.config.CaptureDBStatements {
		truncated := query
		if len(query) > db.apm.config.DBStatementMaxLength {
			truncated = query[:db.apm.config.DBStatementMaxLength] + "..."
		}
		span.SetDBContext("", truncated, db.driverName, rowsAffected)
	}
	
	// Track query performance
	db.apm.mu.Lock()
	db.apm.dbQueries = append(db.apm.dbQueries, DBQuery{
		Query:        query,
		Duration:     duration,
		RowsAffected: rowsAffected,
		Timestamp:    start,
		Error:        err,
	})
	db.apm.mu.Unlock()
	
	if span != nil && err != nil {
		span.Outcome = "failure"
	}
	
	return result, err
}

// updateTransactionStats updates transaction statistics
func (a *APM) updateTransactionStats(tx *Transaction) {
	a.mu.Lock()
	defer a.mu.Unlock()
	
	stats, ok := a.transactionStats[tx.Name]
	if !ok {
		stats = &TransactionStats{
			MinTime: tx.Duration,
			MaxTime: tx.Duration,
		}
		a.transactionStats[tx.Name] = stats
	}
	
	stats.Count++
	stats.TotalTime += tx.Duration
	stats.LastSeen = time.Now()
	
	if tx.Duration < stats.MinTime {
		stats.MinTime = tx.Duration
	}
	if tx.Duration > stats.MaxTime {
		stats.MaxTime = tx.Duration
	}
	
	if tx.Outcome == "failure" {
		stats.ErrorCount++
	}
}

// flushWorker periodically flushes telemetry data
func (a *APM) flushWorker() {
	defer a.wg.Done()
	
	ticker := time.NewTicker(a.config.FlushInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			a.flush()
		case <-a.shutdown:
			a.flush() // Final flush
			return
		}
	}
}

// flush sends accumulated telemetry data
func (a *APM) flush() {
	a.mu.Lock()
	
	// Get completed transactions
	completedTx := []*Transaction{}
	for id, tx := range a.transactions {
		if tx.Duration > 0 {
			completedTx = append(completedTx, tx)
			delete(a.transactions, id)
		}
	}
	
	// Get errors
	errors := make([]ErrorEvent, len(a.errors))
	copy(errors, a.errors)
	a.errors = []ErrorEvent{}
	
	a.mu.Unlock()
	
	// Send to APM server (simplified - would use actual HTTP client)
	if len(completedTx) > 0 {
		// Send transactions
	}
	
	if len(errors) > 0 {
		// Send errors
	}
}

// metricsWorker periodically collects runtime metrics
func (a *APM) metricsWorker() {
	defer a.wg.Done()
	
	ticker := time.NewTicker(a.config.MetricsInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			a.collectMetrics()
		case <-a.shutdown:
			return
		}
	}
}

// collectMetrics collects system and runtime metrics
func (a *APM) collectMetrics() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	// Metrics would be sent to APM server
	_ = m
}

// Shutdown gracefully shuts down the APM tracer
func (a *APM) Shutdown(ctx context.Context) error {
	close(a.shutdown)
	
	// Wait for workers with timeout
	done := make(chan struct{})
	go func() {
		a.wg.Wait()
		close(done)
	}()
	
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Helper functions

func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func captureStacktrace(limit int) []StackFrame {
	pcs := make([]uintptr, limit)
	n := runtime.Callers(3, pcs)
	
	frames := []StackFrame{}
	for i := 0; i < n; i++ {
		fn := runtime.FuncForPC(pcs[i])
		if fn == nil {
			continue
		}
		
		file, line := fn.FileLine(pcs[i])
		frames = append(frames, StackFrame{
			Filename: file,
			Function: fn.Name(),
			Line:     line,
		})
	}
	
	return frames
}

func extractTransaction(ctx context.Context) *Transaction {
	// Extract transaction from context (simplified)
	return nil
}

// GetTransactionStats returns statistics for a transaction type
func (a *APM) GetTransactionStats(name string) *TransactionStats {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.transactionStats[name]
}

// GetAllStats returns all transaction statistics
func (a *APM) GetAllStats() map[string]*TransactionStats {
	a.mu.RLock()
	defer a.mu.RUnlock()
	
	stats := make(map[string]*TransactionStats)
	for name, st := range a.transactionStats {
		statsCopy := *st
		stats[name] = &statsCopy
	}
	return stats
}
