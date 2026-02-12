package correlation

import (
	"testing"
)

func TestFrequentistAnalyzer_PerformZTest(t *testing.T) {
	fa := &FrequentistAnalyzer{
		hypothesisTests: make(map[string]*HypothesisTest),
	}

	signal := &Signal{
		ID:    "sig_1",
		Value: 110.0,
	}

	// Mean 100, StdDev 2. Z = (110-100)/2 = 5. Should be significant.
	test := fa.PerformZTest(signal, 100.0, 2.0)

	if !test.Significant {
		t.Error("expected significant result for Z=5")
	}
	if test.TestStatistic != 5.0 {
		t.Errorf("expected Z=5.0, got %f", test.TestStatistic)
	}

	// Mean 100, StdDev 10. Z = (110-100)/10 = 1. Should not be significant.
	test2 := fa.PerformZTest(signal, 100.0, 10.0)
	if test2.Significant {
		t.Error("expected non-significant result for Z=1")
	}
}

func TestGraphAnalyzer_CalculateDegreeCentrality(t *testing.T) {
	ga := &GraphAnalyzer{
		centralityScores: make(map[string]float64),
	}

	graph := &DependencyGraph{
		Edges: []*ServiceDependency{
			{Source: "A", Destination: "B"},
			{Source: "B", Destination: "C"},
			{Source: "A", Destination: "C"},
		},
	}

	scores := ga.CalculateDegreeCentrality(graph)

	if scores["A"] != 2 {
		t.Errorf("expected degree 2 for A, got %f", scores["A"])
	}
	if scores["B"] != 2 {
		t.Errorf("expected degree 2 for B, got %f", scores["B"])
	}
	if scores["C"] != 2 {
		t.Errorf("expected degree 2 for C, got %f", scores["C"]) // In=2
	}
}

func TestTextAnalyzer_ExtractEntities(t *testing.T) {
	ta := &TextAnalyzer{
		entities: make(map[string]*Entity),
	}

	text := "Error connecting to Database from WebServer"
	keywords := []string{"Database", "WebServer", "Cache"}

	entities := ta.ExtractEntities(text, keywords)

	if len(entities) != 2 {
		t.Errorf("expected 2 entities, got %d", len(entities))
	}

	foundDB := false
	foundWeb := false
	for _, e := range entities {
		if e.Name == "Database" {
			foundDB = true
		}
		if e.Name == "WebServer" {
			foundWeb = true
		}
	}

	if !foundDB || !foundWeb {
		t.Error("failed to find expected entities")
	}
}
