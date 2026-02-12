package lognormalization

import (
	"fmt"
	"log"
)

// NewNormalizerFromConfig creates a new normalizer from configuration
func NewNormalizerFromConfig(config *Config) (*Normalizer, error) {
	// Build schema
	schema := &Schema{
		RequiredFields: config.Schema.RequiredFields,
		FieldTypes:     config.Schema.FieldTypes,
		Validators:     make(map[string]func(interface{}) error),
	}

	// Add validators from config
	for field, validatorConfig := range config.Schema.Validators {
		// Capture loop variables
		f := field
		vc := validatorConfig
		
		schema.Validators[f] = func(val interface{}) error {
			// Check allowed values
			if len(vc.AllowedValues) > 0 {
				strVal, ok := val.(string)
				if !ok {
					return fmt.Errorf("expected string for allowed_values check")
				}
				allowed := false
				for _, v := range vc.AllowedValues {
					if v == strVal {
						allowed = true
						break
					}
				}
				if !allowed {
					return fmt.Errorf("value '%s' not allowed for field %s", strVal, f)
				}
			}

			// Check min/max for numbers
			if vc.Min != nil || vc.Max != nil {
				floatVal, ok := toFloat(val)
				if !ok {
					return fmt.Errorf("expected number for min/max check")
				}

				if vc.Min != nil && floatVal < *vc.Min {
					return fmt.Errorf("value %v is less than min %v for field %s", floatVal, *vc.Min, f)
				}
				if vc.Max != nil && floatVal > *vc.Max {
					return fmt.Errorf("value %v is greater than max %v for field %s", floatVal, *vc.Max, f)
				}
			}

			return nil
		}
	}

	normalizer := NewNormalizer(schema)

	// Configure transformations pipeline
	pipeline := &Pipeline{
		name:         "main-pipeline",
		transformers: []Transformer{},
		filters:      []Filter{},
	}

	for _, tConfig := range config.Transformations {
		var t Transformer
		var err error

		switch tConfig.Type {
		case "rename":
			t = NewRenameTransformer(tConfig.From, tConfig.To)
		case "cast":
			t = NewCastTransformer(tConfig.Field, tConfig.ToType)
		case "mask":
			t, err = NewMaskTransformer(tConfig.Field, tConfig.Pattern, tConfig.Replacement)
		case "default":
			t = NewDefaultValueTransformer(tConfig.Field, tConfig.Value)
		case "timestamp":
			t = NewTimestampTransformer(tConfig.Field, tConfig.InputFormat, tConfig.OutputFormat)
		default:
			return nil, fmt.Errorf("unknown transformation type: %s", tConfig.Type)
		}

		if err != nil {
			return nil, fmt.Errorf("failed to create transformer %s: %w", tConfig.Type, err)
		}
		pipeline.transformers = append(pipeline.transformers, t)
	}

	// Add enrichment transformers
	if config.Enrichment.Enabled {
		if len(config.Enrichment.StaticFields) > 0 {
			// Convert map[string]string to map[string]interface{}
			fields := make(map[string]interface{})
			for k, v := range config.Enrichment.StaticFields {
				fields[k] = v
			}
			pipeline.transformers = append(pipeline.transformers, NewFieldEnrichmentTransformer(fields))
		}
		if config.Enrichment.GeoIP.Enabled {
			log.Println("WARN: GeoIP enrichment is enabled but not implemented")
		}
		if config.Enrichment.UserAgent.Enabled {
			log.Println("WARN: UserAgent enrichment is enabled but not implemented")
		}
	}

	normalizer.AddPipeline(pipeline)

	return normalizer, nil
}

func toFloat(val interface{}) (float64, bool) {
	switch v := val.(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case float32:
		return float64(v), true
	default:
		return 0, false
	}
}
