package lognormalization

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

// RenameTransformer renames a field
type RenameTransformer struct {
	From string
	To   string
}

func NewRenameTransformer(from, to string) *RenameTransformer {
	return &RenameTransformer{From: from, To: to}
}

func (t *RenameTransformer) Transform(entry *LogEntry) (*LogEntry, error) {
	if val, ok := entry.Fields[t.From]; ok {
		entry.Fields[t.To] = val
		delete(entry.Fields, t.From)
		
		// Sync with standard fields
		switch t.To {
		case "level":
			if s, ok := val.(string); ok {
				entry.Level = s
			}
		case "message":
			if s, ok := val.(string); ok {
				entry.Message = s
			}
		case "service":
			if s, ok := val.(string); ok {
				entry.Service = s
			}
		case "trace_id":
			if s, ok := val.(string); ok {
				entry.TraceID = s
			}
		case "span_id":
			if s, ok := val.(string); ok {
				entry.SpanID = s
			}
		}
	}
	return entry, nil
}

func (t *RenameTransformer) Name() string {
	return "rename"
}

// CastTransformer casts a field to a specific type
type CastTransformer struct {
	Field  string
	ToType string
}

func NewCastTransformer(field, toType string) *CastTransformer {
	return &CastTransformer{Field: field, ToType: toType}
}

func (t *CastTransformer) Transform(entry *LogEntry) (*LogEntry, error) {
	val, ok := entry.Fields[t.Field]
	if !ok {
		return entry, nil
	}

	var newVal interface{}
	var err error

	switch t.ToType {
	case "int":
		switch v := val.(type) {
		case float64:
			newVal = int(v)
		case string:
			newVal, err = strconv.Atoi(v)
		case int:
			newVal = v
		default:
			err = fmt.Errorf("cannot cast %T to int", val)
		}
	case "float":
		switch v := val.(type) {
		case int:
			newVal = float64(v)
		case string:
			newVal, err = strconv.ParseFloat(v, 64)
		case float64:
			newVal = v
		default:
			err = fmt.Errorf("cannot cast %T to float", val)
		}
	case "string":
		newVal = fmt.Sprintf("%v", val)
	case "bool":
		switch v := val.(type) {
		case string:
			newVal, err = strconv.ParseBool(v)
		case bool:
			newVal = v
		default:
			err = fmt.Errorf("cannot cast %T to bool", val)
		}
	default:
		return entry, fmt.Errorf("unsupported type: %s", t.ToType)
	}

	if err != nil {
		return nil, fmt.Errorf("cast error for field %s: %w", t.Field, err)
	}

	entry.Fields[t.Field] = newVal
	return entry, nil
}

func (t *CastTransformer) Name() string {
	return "cast"
}

// MaskTransformer masks a field based on a pattern
type MaskTransformer struct {
	Field       string
	Pattern     *regexp.Regexp
	Replacement string
}

func NewMaskTransformer(field, pattern, replacement string) (*MaskTransformer, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return &MaskTransformer{
		Field:       field,
		Pattern:     re,
		Replacement: replacement,
	}, nil
}

func (t *MaskTransformer) Transform(entry *LogEntry) (*LogEntry, error) {
	val, ok := entry.Fields[t.Field]
	if !ok {
		return entry, nil
	}

	strVal, ok := val.(string)
	if !ok {
		// Only mask strings
		return entry, nil
	}

	entry.Fields[t.Field] = t.Pattern.ReplaceAllString(strVal, t.Replacement)
	return entry, nil
}

func (t *MaskTransformer) Name() string {
	return "mask"
}

// DefaultValueTransformer sets a default value if field is missing
type DefaultValueTransformer struct {
	Field string
	Value interface{}
}

func NewDefaultValueTransformer(field string, value interface{}) *DefaultValueTransformer {
	return &DefaultValueTransformer{Field: field, Value: value}
}

func (t *DefaultValueTransformer) Transform(entry *LogEntry) (*LogEntry, error) {
	if _, ok := entry.Fields[t.Field]; !ok {
		entry.Fields[t.Field] = t.Value
	}
	return entry, nil
}

func (t *DefaultValueTransformer) Name() string {
	return "default"
}

// TimestampTransformer normalizes timestamps
type TimestampTransformer struct {
	Field        string
	InputFormat  string
	OutputFormat string
}

func NewTimestampTransformer(field, inputFormat, outputFormat string) *TimestampTransformer {
	return &TimestampTransformer{
		Field:        field,
		InputFormat:  inputFormat,
		OutputFormat: outputFormat,
	}
}

func (t *TimestampTransformer) Transform(entry *LogEntry) (*LogEntry, error) {
	val, ok := entry.Fields[t.Field]
	if !ok {
		return entry, nil
	}

	strVal, ok := val.(string)
	if !ok {
		return entry, nil
	}

	var layout string
	switch t.InputFormat {
	case "ISO8601":
		layout = time.RFC3339
	default:
		layout = t.InputFormat
	}

	ts, err := time.Parse(layout, strVal)
	if err != nil {
		return nil, fmt.Errorf("failed to parse timestamp: %w", err)
	}

	var outputLayout string
	switch t.OutputFormat {
	case "ISO8601":
		outputLayout = time.RFC3339
	default:
		outputLayout = t.OutputFormat
	}

	entry.Fields[t.Field] = ts.Format(outputLayout)
	// Also update the main Timestamp field if it matches
	if t.Field == "timestamp" || t.Field == "@timestamp" {
		entry.Timestamp = ts
	}

	return entry, nil
}

func (t *TimestampTransformer) Name() string {
	return "timestamp"
}

// FieldEnrichmentTransformer adds fields to log entries
type FieldEnrichmentTransformer struct {
	fields map[string]interface{}
}

func NewFieldEnrichmentTransformer(fields map[string]interface{}) *FieldEnrichmentTransformer {
	return &FieldEnrichmentTransformer{fields: fields}
}

func (t *FieldEnrichmentTransformer) Transform(entry *LogEntry) (*LogEntry, error) {
	for k, v := range t.fields {
		entry.Fields[k] = v
	}
	return entry, nil
}

func (t *FieldEnrichmentTransformer) Name() string {
	return "field_enrichment"
}
