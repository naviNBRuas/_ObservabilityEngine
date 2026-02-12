package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	slocalculator "github.com/navinBRuas/_ObservabilityEngine/slo-calculator"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var calculator = slocalculator.NewCalculator()

func main() {
	http.HandleFunc("/slo", handleDefineSLO)
	http.HandleFunc("/sli", handleRecordSLI) // /sli?name=xxx
	http.HandleFunc("/status", handleGetStatus) // /status?name=xxx
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		promhttp.Handler().ServeHTTP(w, r)
	})

	log.Println("Starting SLO Calculator Server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

func handleDefineSLO(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var config struct {
		Name             string  `json:"name"`
		Type             string  `json:"type"`
		Target           float64 `json:"target"`
		WindowSeconds    int64   `json:"window_seconds"`
		LatencyThreshold string  `json:"latency_threshold"`
	}

	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Parse Duration
	window := time.Duration(config.WindowSeconds) * time.Second
	var latencyThreshold time.Duration
	if config.LatencyThreshold != "" {
		var err error
		latencyThreshold, err = time.ParseDuration(config.LatencyThreshold)
		if err != nil {
			http.Error(w, "Invalid latency threshold", http.StatusBadRequest)
			return
		}
	}

	calcConfig := slocalculator.SLOConfig{
		Name:             config.Name,
		Type:             slocalculator.SLOType(config.Type),
		Target:           config.Target,
		Window:           window,
		LatencyThreshold: latencyThreshold,
	}

	calculator.DefineSLO(calcConfig)
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "SLO %s defined", config.Name)
}

func handleRecordSLI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "Missing name parameter", http.StatusBadRequest)
		return
	}

	var input struct {
		Success       bool   `json:"success"`
		LatencyString string `json:"latency"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var latency time.Duration
	if input.LatencyString != "" {
		var err error
		latency, err = time.ParseDuration(input.LatencyString)
		if err != nil {
			http.Error(w, "Invalid latency format", http.StatusBadRequest)
			return
		}
	}

	sli := &slocalculator.SLI{
		Timestamp: time.Now(),
		Success:   input.Success,
		Latency:   latency,
	}

	if err := calculator.RecordSLI(name, sli); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func handleGetStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := r.URL.Query().Get("name")
	if name == "" {
		// Return all
		slos := calculator.GetAllSLOs()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(slos)
		return
	}

	slo, err := calculator.GetSLO(name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(slo)
}
