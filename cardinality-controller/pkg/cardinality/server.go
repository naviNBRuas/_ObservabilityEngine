package cardinality

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"

	"github.com/gorilla/mux"
)

// Server represents the HTTP server for the controller
type Server struct {
	controller *Controller
	router     *mux.Router
}

// NewServer creates a new server instance
func NewServer(c *Controller) *Server {
	s := &Server{
		controller: c,
		router:     mux.NewRouter(),
	}
	s.routes()
	return s
}

// routes defines the API routes
func (s *Server) routes() {
	s.router.HandleFunc("/api/v1/cardinality/report", s.handleReport).Methods("GET")
	s.router.HandleFunc("/api/v1/cardinality/top", s.handleTopMetrics).Methods("GET")
	s.router.HandleFunc("/api/v1/cardinality/labels", s.handleLabels).Methods("GET")
	s.router.HandleFunc("/api/v1/policies", s.handleAddPolicy).Methods("POST")
	
	// Health check
	s.router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")
}

// Start starts the HTTP server
func (s *Server) Start(port int) error {
	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("Starting server on %s\n", addr)
	return http.ListenAndServe(addr, s.router)
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	// metricName := r.URL.Query().Get("metric")
	// If metricName is provided, filter? Current GenerateReport is global.
	// For now return global report.
	
	report := s.controller.GenerateReport()
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(report))
}

func (s *Server) handleTopMetrics(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	limit := 10
	if limitStr != "" {
		if val, err := strconv.Atoi(limitStr); err == nil {
			limit = val
		}
	}
	
	metrics := s.controller.ListHighCardinalityMetrics(0) // Get all metrics
	
	// Sort by cardinality descending
	sort.Slice(metrics, func(i, j int) bool {
		return metrics[i].Cardinality > metrics[j].Cardinality
	})

	// Apply limit
	if len(metrics) > limit {
		metrics = metrics[:limit]
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}

func (s *Server) handleLabels(w http.ResponseWriter, r *http.Request) {
	metricName := r.URL.Query().Get("metric")
	if metricName == "" {
		http.Error(w, "metric parameter required", http.StatusBadRequest)
		return
	}
	
	info, exists := s.controller.GetMetricInfo(metricName)
	if !exists {
		http.Error(w, "metric not found", http.StatusNotFound)
		return
	}
	
w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info.Labels)
}

func (s *Server) handleAddPolicy(w http.ResponseWriter, r *http.Request) {
	var rule MetricRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	s.controller.AddMetricRule(rule)
	w.WriteHeader(http.StatusCreated)
}
