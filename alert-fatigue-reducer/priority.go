package reducer

import "strings"

type PriorityScorer struct {
	config PriorityConfig
}

func NewPriorityScorer(config PriorityConfig) *PriorityScorer {
	return &PriorityScorer{
		config: config,
	}
}

func (p *PriorityScorer) Score(alert *Alert) int {
	if !p.config.Enabled {
		return 0
	}

	score := 0.0

	// Severity
	severityScore := 0
	if val, ok := p.config.SeverityScores[strings.ToLower(alert.Severity)]; ok {
		severityScore = val
	}
	score += float64(severityScore) * p.config.Factors.SeverityWeight

	// Business Impact
	impactScore := 0
	if service, ok := alert.Labels["service"]; ok {
		// partial match or exact? Config implies map lookup.
		if val, ok := p.config.BusinessImpact[service]; ok {
			impactScore = val
		} else {
			// Try to find if service starts with key (e.g. payment-v1 matching payment)
			// For now, strict match as per map
		}
	}
	score += float64(impactScore) * p.config.Factors.BusinessImpactWeight

	// Other factors (frequency, duration) require state which Scorer doesn't have easily here
	// Ignoring for now or could pass context.
	
	return int(score)
}