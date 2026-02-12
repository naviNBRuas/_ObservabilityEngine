package cardinality

import (
	"regexp"
)

// applyMitigation applies mitigation rules to reduce cardinality
func (c *Controller) applyMitigation(info *MetricInfo) {
	if info.PruningApplied {
		return
	}
	
	// 1. Check Metric Rules
	for _, rule := range c.config.Mitigation.MetricRules {
		if matchesPattern(info.Name, rule.Pattern) {
			if rule.Mitigation == "drop" {
				// Clear labels to effectively drop metric
				info.Labels = make(map[string][]string)
				info.Cardinality = 0
				info.PruningApplied = true
				return
			}
			// For "aggregate" or others, we might want to apply specific logic
			// For now, we continue to label rules which provide more granular control
		}
	}
	
	// 2. Check Label Rules
	for _, rule := range c.config.Mitigation.LabelRules {
		if values, ok := info.Labels[rule.Label]; ok {
			if rule.Action == "drop" {
				delete(info.Labels, rule.Label)
				if !contains(info.DroppedLabels, rule.Label) {
					info.DroppedLabels = append(info.DroppedLabels, rule.Label)
				}
			} else if rule.Action == "aggregate" {
				// Apply aggregation method
				// Simplified implementation: collapse to "aggregated"
				if len(values) > 1 {
					info.Labels[rule.Label] = []string{"aggregated"}
				}
			}
		}
	}
	
	// 3. Check Dynamic Strategies
	for _, strategy := range c.config.Mitigation.Strategies {
		if !strategy.Enabled {
			continue
		}
		if strategy.Name == "prune_high_cardinality_labels" {
			for labelName, values := range info.Labels {
				if len(values) > strategy.Threshold {
					// Apply action
					if strategy.Action == "aggregate" {
						info.Labels[labelName] = []string{"aggregated"}
					} else if strategy.Action == "drop" {
						delete(info.Labels, labelName)
						if !contains(info.DroppedLabels, labelName) {
							info.DroppedLabels = append(info.DroppedLabels, labelName)
						}
					}
				}
			}
		}
	}
	
	info.PruningApplied = true
	
	// Recalculate cardinality
	cardinality := 1
	for _, values := range info.Labels {
		cardinality *= len(values)
	}
	
	// If labels were cleared (cardinality 1 loop doesn't run), ensure it's 0 or 1?
	// If labels map is empty, cardinality depends on interpretation.
	// Usually a metric with no labels has cardinality 1 (the series itself).
	// But if we wanted to drop it, we should handle it upstream.
	// Here, we assume empty labels = 1 series (if name exists).
	// But if we explicitly "dropped" earlier, we set it to 0.
	
	if cardinality == 1 && len(info.Labels) == 0 && info.Cardinality == 0 {
		// It was dropped
	} else {
		// If map is empty but we didn't drop, it's 1.
		if len(info.Labels) == 0 {
			cardinality = 1
		}
		info.Cardinality = cardinality
	}
}

// Helper functions
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func matchesPattern(metric string, pattern string) bool {
	if pattern == "*" {
		return true
	}
	// Try regex
	matched, err := regexp.MatchString(pattern, metric)
	if err == nil && matched {
		return true
	}
	// Fallback to exact match
	return metric == pattern
}