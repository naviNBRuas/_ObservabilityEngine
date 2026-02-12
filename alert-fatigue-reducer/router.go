package reducer

import (
	"fmt"
	"path/filepath"
)

type Router struct {
	config RoutingConfig
}

func NewRouter(config RoutingConfig) *Router {
	return &Router{
		config: config,
	}
}

func (r *Router) Route(alert *Alert) string {
	for _, rule := range r.config.Rules {
		if r.matches(rule, alert) {
			return rule.Destination
		}
	}
	return r.config.DefaultDestination
}

func (r *Router) matches(rule RoutingRule, alert *Alert) bool {
	for key, value := range rule.Match {
		// Handle specific alert fields
		var alertValue string
		switch key {
		case "severity":
			alertValue = alert.Severity
		case "service":
			alertValue = alert.Labels["service"]
		case "alertname":
			alertValue = alert.Name
		case "source":
			alertValue = alert.Source
		default:
			// check labels
			if v, ok := alert.Labels[key]; ok {
				alertValue = v
			} else {
				// field not found, no match
				return false
			}
		}

		// Perform match (support globbing for strings)
		switch v := value.(type) {
		case string:
			if matched, _ := filepath.Match(v, alertValue); !matched {
				if v != alertValue { // fallback to exact match if glob fails or isn't a glob
					return false
				}
			}
		case []interface{}: // Handle list of tags/values
			// If rule value is a list, check if alertValue is in that list?
			// OR if alert field is a list? Alert fields are strings mainly.
			// Config says: tags: ["security"]. Implies alert tags check.
			// Current Alert struct labels are map[string]string.
			// If key is "tags", maybe we treat alertValue as a list?
			// But for now, let's assume simple string matching.
			found := false
			for _, item := range v {
				if strItem, ok := item.(string); ok {
					if strItem == alertValue {
						found = true
						break
					}
				}
			}
			if !found {
				return false
			}
		default:
			if fmt.Sprintf("%v", v) != alertValue {
				return false
			}
		}
	}
	return true
}