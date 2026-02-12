package queryoptimizer

import (
	"context"
	"testing"
	"time"
)

func TestNewQueryOptimizer(t *testing.T) {
	config := &Config{
		CacheSize:      1000,
		CacheTTL:       5 * time.Minute,
		EnablePushdown: true,
	}

	optimizer := NewQueryOptimizer(config)

	if optimizer == nil {
		t.Fatal("optimizer is nil")
	}
}

func TestOptimizeQuery(t *testing.T) {
	optimizer := NewQueryOptimizer(&Config{
		CacheSize: 1000,
	})

	ctx := context.Background()

	originalQuery := &Query{
		SQL: "SELECT * FROM metrics WHERE host='server1' AND timestamp > now()-1h",
	}

	optimized, err := optimizer.Optimize(ctx, originalQuery)
	if err != nil {
		t.Fatalf("optimization failed: %v", err)
	}

	if optimized == nil || optimized.SQL == "" {
		t.Fatal("optimized query is empty")
	}
}

func TestCacheQuery(t *testing.T) {
	optimizer := NewQueryOptimizer(&Config{
		CacheSize: 1000,
	})

	// Manually seed cache
	query := &Query{SQL: "SELECT * FROM metrics WHERE host='server1'"}
	cacheKey := optimizer.generateCacheKey(query)

	result := &QueryResult{
		Data: []map[string]interface{}{},
		Metadata: map[string]interface{}{
			"rows": 100,
		},
	}

	optimizer.SetCache(cacheKey, result, 5*time.Minute)

	cached := optimizer.GetCachedResult(cacheKey)

	if cached == nil {
		t.Fatal("cached result is nil")
	}
}

func TestCacheHit(t *testing.T) {
	optimizer := NewQueryOptimizer(&Config{
		CacheSize: 1000,
	})

	ctx := context.Background()

	query := &Query{SQL: "SELECT * FROM metrics LIMIT 10", Datasource: "prometheus"}
	cacheKey := optimizer.generateCacheKey(query)

	result := &QueryResult{
		Data: []map[string]interface{}{
			{"count": 10},
		},
	}

	// Seed cache
	optimizer.SetCache(cacheKey, result, 5*time.Minute)

	// Execute same query
	executedResult, err := optimizer.Execute(ctx, query)
	if err != nil {
		t.Fatalf("execution failed: %v", err)
	}

	if !executedResult.Cached {
		t.Error("expected cache hit")
	}
}

func TestFederatedQuery(t *testing.T) {
	optimizer := NewQueryOptimizer(&Config{
		CacheSize: 1000,
	})

	ctx := context.Background()

	query := &Query{SQL: "SELECT * FROM metrics UNION SELECT * FROM logs"}

	optimized, err := optimizer.Optimize(ctx, query)
	if err != nil {
		t.Fatalf("optimization failed: %v", err)
	}

	if optimized == nil {
		t.Fatal("optimized query is nil")
	}
}

func TestPredicatePushdown(t *testing.T) {
	config := &Config{
		CacheSize:      1000,
		EnablePushdown: true,
	}

	optimizer := NewQueryOptimizer(config)

	ctx := context.Background()

	query := &Query{SQL: "SELECT * FROM metrics WHERE timestamp > now()-1h AND host='server1'"}

	optimized, err := optimizer.Optimize(ctx, query)
	if err != nil {
		t.Fatalf("optimization failed: %v", err)
	}

	if optimized == nil {
		t.Fatal("optimized query is nil")
	}
}

func TestGetStats(t *testing.T) {
	optimizer := NewQueryOptimizer(&Config{
		CacheSize: 1000,
	})

	ctx := context.Background()

	// Execute some queries
	for i := 0; i < 5; i++ {
		query := &Query{SQL: "SELECT * FROM metrics", Datasource: "db"}
		// Ensure unique cache keys if we want misses, or same for hits
		// Here we just want stats
		_, _ = optimizer.Execute(ctx, query)
	}

	stats := optimizer.GetStats()

	if stats == nil {
		t.Fatal("stats is nil")
	}

	if stats.QueriesTotal != 5 {
		t.Errorf("expected 5 total queries, got %v", stats.QueriesTotal)
	}
}

func TestClearCache(t *testing.T) {
	optimizer := NewQueryOptimizer(&Config{
		CacheSize: 1000,
	})

	query := &Query{SQL: "SELECT * FROM metrics"}
	cacheKey := optimizer.generateCacheKey(query)
	result := &QueryResult{Data: []map[string]interface{}{}}

	optimizer.SetCache(cacheKey, result, 5*time.Minute)

	optimizer.ClearCache()

	cached := optimizer.GetCachedResult(cacheKey)

	if cached != nil {
		t.Fatal("cache should be empty")
	}
}

func BenchmarkOptimizeQuery(b *testing.B) {
	optimizer := NewQueryOptimizer(&Config{
		CacheSize: 1000,
	})

	ctx := context.Background()
	query := &Query{SQL: "SELECT * FROM metrics WHERE host='server1' AND timestamp > now()-1h"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		optimizer.Optimize(ctx, query)
	}
}
