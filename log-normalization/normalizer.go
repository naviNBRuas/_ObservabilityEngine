package lognormalization

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

// LogFormat represents supported log formats
type LogFormat int

const (
	FormatJSON LogFormat = iota
	FormatSyslog
	FormatCEF
	FormatPlainText
)

// LogEntry represents a normalized log entry
type LogEntry struct {
	Timestamp  time.Time
	Level      string
	Message    string
	Service    string
	TraceID    string
	SpanID     string
	Fields     map[string]interface{}
	RawLog     string
	Format     LogFormat
}

// Schema defines the expected structure of logs
type Schema struct {
	RequiredFields []string
	FieldTypes     map[string]string
	Validators     map[string]func(interface{}) error
}

// Normalizer processes and normalizes logs
type Normalizer struct {
	schema    *Schema
	parsers   map[LogFormat]Parser
	pipelines []*Pipeline
	mu        sync.RWMutex
}

// Parser interface for format-specific parsers
type Parser interface {
	Parse(raw string) (*LogEntry, error)
	Format() LogFormat
}

// Pipeline represents a log processing pipeline
type Pipeline struct {
	name        string
	transformers []Transformer
	filters     []Filter
}

// Transformer modifies log entries
type Transformer interface {
	Transform(*LogEntry) (*LogEntry, error)
	Name() string
}

// Filter determines if a log should be processed
type Filter interface {
	ShouldProcess(*LogEntry) bool
	Name() string
}

// NewNormalizer creates a new log normalizer
func NewNormalizer(schema *Schema) *Normalizer {
	n := &Normalizer{
		schema:    schema,
		parsers:   make(map[LogFormat]Parser),
		pipelines: make([]*Pipeline, 0),
	}
	
	// Register default parsers
	n.RegisterParser(NewJSONParser())
	n.RegisterParser(NewSyslogParser())
	n.RegisterParser(NewCEFParser())
	
	return n
}

// RegisterParser registers a format parser
func (n *Normalizer) RegisterParser(parser Parser) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.parsers[parser.Format()] = parser
}

// AddPipeline adds a processing pipeline
func (n *Normalizer) AddPipeline(pipeline *Pipeline) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.pipelines = append(n.pipelines, pipeline)
}

// Normalize processes a raw log line
func (n *Normalizer) Normalize(raw string) (*LogEntry, error) {
	// Detect format
	format := n.detectFormat(raw)
	
	// Parse log
	parser, ok := n.parsers[format]
	if !ok {
		return nil, fmt.Errorf("no parser for format: %d", format)
	}
	
	entry, err := parser.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}
	
	entry.RawLog = raw
	entry.Format = format
	
	// Apply pipelines
	for _, pipeline := range n.pipelines {
		entry, err = pipeline.Process(entry)
		if err != nil {
			return nil, fmt.Errorf("pipeline error: %w", err)
		}
	}
	
	// Validate schema
	if err := n.validateSchema(entry); err != nil {
		return nil, fmt.Errorf("schema validation error: %w", err)
	}
	
	return entry, nil
}

// detectFormat attempts to detect the log format
func (n *Normalizer) detectFormat(raw string) LogFormat {
	// JSON detection
	if strings.HasPrefix(strings.TrimSpace(raw), "{") {
		return FormatJSON
	}
	
	// Syslog detection (RFC 3164/5424)
	if matched, _ := regexp.MatchString(`^<\d+>`, raw); matched {
		return FormatSyslog
	}
	
	// CEF detection
	if strings.HasPrefix(raw, "CEF:") {
		return FormatCEF
	}
	
	return FormatPlainText
}

// validateSchema validates log entry against schema
func (n *Normalizer) validateSchema(entry *LogEntry) error {
	if n.schema == nil {
		return nil
	}
	
	// Check required fields
	for _, field := range n.schema.RequiredFields {
		if _, ok := entry.Fields[field]; !ok {
			return fmt.Errorf("missing required field: %s", field)
		}
	}
	
	// Validate field types
	for field, expectedType := range n.schema.FieldTypes {
		if value, ok := entry.Fields[field]; ok {
			if err := n.validateFieldType(field, value, expectedType); err != nil {
				return err
			}
		}
	}
	
	// Run custom validators
	for field, validator := range n.schema.Validators {
		if value, ok := entry.Fields[field]; ok {
			if err := validator(value); err != nil {
				return fmt.Errorf("validation failed for field %s: %w", field, err)
			}
		}
	}
	
	return nil
}

func (n *Normalizer) validateFieldType(field string, value interface{}, expectedType string) error {
	switch expectedType {
	case "string":
		if _, ok := value.(string); !ok {
			return fmt.Errorf("field %s: expected string, got %T", field, value)
		}
	case "int":
		if _, ok := value.(int); !ok {
			if _, ok := value.(float64); !ok {
				return fmt.Errorf("field %s: expected int, got %T", field, value)
			}
		}
	case "bool":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("field %s: expected bool, got %T", field, value)
		}
	}
	return nil
}

// JSONParser parses JSON formatted logs
type JSONParser struct{}

func NewJSONParser() *JSONParser {
	return &JSONParser{}
}

func (p *JSONParser) Parse(raw string) (*LogEntry, error) {
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return nil, err
	}
	
	entry := &LogEntry{
		Fields: data,
	}
	
	// Extract common fields
	if ts, ok := data["timestamp"].(string); ok {
		entry.Timestamp, _ = time.Parse(time.RFC3339, ts)
	} else {
		entry.Timestamp = time.Now()
	}
	
	if level, ok := data["level"].(string); ok {
		entry.Level = level
	}
	
	if msg, ok := data["message"].(string); ok {
		entry.Message = msg
	}
	
	if svc, ok := data["service"].(string); ok {
		entry.Service = svc
	}
	
	if traceID, ok := data["trace_id"].(string); ok {
		entry.TraceID = traceID
	}
	
	return entry, nil
}

func (p *JSONParser) Format() LogFormat {
	return FormatJSON
}

// SyslogParser parses syslog formatted logs
type SyslogParser struct {
	regex *regexp.Regexp
}

func NewSyslogParser() *SyslogParser {
	// Simplified syslog regex (RFC 3164)
	return &SyslogParser{
		regex: regexp.MustCompile(`^<(\d+)>(\w+\s+\d+\s+\d+:\d+:\d+)\s+(\S+)\s+(\S+):\s+(.*)$`),
	}
}

func (p *SyslogParser) Parse(raw string) (*LogEntry, error) {
	matches := p.regex.FindStringSubmatch(raw)
	if len(matches) < 6 {
		return nil, fmt.Errorf("invalid syslog format")
	}
	
	entry := &LogEntry{
		Service: matches[4],
		Message: matches[5],
		Fields:  make(map[string]interface{}),
	}
	
	// Parse timestamp
	entry.Timestamp, _ = time.Parse("Jan 2 15:04:05", matches[2])
	
	// Parse priority to get level
	// priority := matches[1]
	entry.Level = "info" // Simplified
	
	return entry, nil
}

func (p *SyslogParser) Format() LogFormat {
	return FormatSyslog
}

// CEFParser parses Common Event Format logs
type CEFParser struct{}

func NewCEFParser() *CEFParser {
	return &CEFParser{}
}

func (p *CEFParser) Parse(raw string) (*LogEntry, error) {
	// CEF format: CEF:Version|Device Vendor|Device Product|Device Version|Signature ID|Name|Severity|Extension
	parts := strings.Split(raw, "|")
	if len(parts) < 8 {
		return nil, fmt.Errorf("invalid CEF format")
	}
	
	entry := &LogEntry{
		Message:   parts[5],
		Timestamp: time.Now(),
		Fields:    make(map[string]interface{}),
	}
	
	// Parse severity to level
	entry.Level = p.severityToLevel(parts[6])
	
	// Parse extensions
	extensions := parts[7]
	for _, ext := range strings.Split(extensions, " ") {
		if kv := strings.SplitN(ext, "=", 2); len(kv) == 2 {
			entry.Fields[kv[0]] = kv[1]
		}
	}
	
	return entry, nil
}

func (p *CEFParser) severityToLevel(severity string) string {
	switch severity {
	case "0", "1", "2", "3":
		return "info"
	case "4", "5", "6":
		return "warning"
	case "7", "8", "9", "10":
		return "error"
	default:
		return "info"
	}
}

func (p *CEFParser) Format() LogFormat {
	return FormatCEF
}

// Process applies pipeline transformations and filters
func (p *Pipeline) Process(entry *LogEntry) (*LogEntry, error) {
	// Apply filters
	for _, filter := range p.filters {
		if !filter.ShouldProcess(entry) {
			return nil, fmt.Errorf("filtered by: %s", filter.Name())
		}
	}
	
	// Apply transformers
	var err error
	for _, transformer := range p.transformers {
		entry, err = transformer.Transform(entry)
		if err != nil {
			return nil, fmt.Errorf("transformer %s failed: %w", transformer.Name(), err)
		}
	}
	
	return entry, nil
}

// LevelFilter filters by log level
type LevelFilter struct {
	minLevel string
}

func NewLevelFilter(minLevel string) *LevelFilter {
	return &LevelFilter{minLevel: minLevel}
}

func (f *LevelFilter) ShouldProcess(entry *LogEntry) bool {
	levels := map[string]int{
		"debug": 0,
		"info":  1,
		"warning": 2,
		"error": 3,
	}
	
	entryLevel := levels[strings.ToLower(entry.Level)]
	minLevel := levels[strings.ToLower(f.minLevel)]
	
	return entryLevel >= minLevel
}

func (f *LevelFilter) Name() string {
	return "level_filter"
}
