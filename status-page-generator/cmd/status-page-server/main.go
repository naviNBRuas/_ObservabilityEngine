package main

import (
	"encoding/json"
	"flag"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	statuspages "github.com/navinBRuas/_ObservabilityEngine/status-page-generator"
)

var (
	port        = flag.String("port", "8080", "Port to run the server on")
	dataPath    = flag.String("data", "data/status.json", "Path to data file")
	templateDir = flag.String("templates", "web/templates", "Path to templates directory")
	token       = flag.String("token", "", "Secret token for API authentication")
)

type Server struct {
	generator *statuspages.StatusPageGenerator
	tmpl      *template.Template
}

func main() {
	flag.Parse()

	// Ensure data directory exists
	if err := os.MkdirAll(filepath.Dir(*dataPath), 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}

	// Initialize Generator
	config := statuspages.Config{
		UpdateInterval: 1 * time.Minute,
		ThemeColor:     "#007bff",
	}
	generator := statuspages.NewStatusPageGenerator(config)

	// Load Data
	if err := generator.Load(*dataPath); err != nil {
		log.Fatalf("Fatal: Failed to load data from %s: %v", *dataPath, err)
	} else {
		log.Printf("Loaded data from %s", *dataPath)
	}

	// Load Templates
	tmplPath := filepath.Join(*templateDir, "status_page.html")
	tmpl, err := template.ParseFiles(tmplPath)
	if err != nil {
		log.Fatalf("Failed to parse templates from %s: %v", tmplPath, err)
	}

	server := &Server{
		generator: generator,
		tmpl:      tmpl,
	}

	// Routes
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	
	mux.HandleFunc("/page/", server.handlePage)
	mux.HandleFunc("/api/page", server.apiHandler(server.handleCreatePage))
	mux.HandleFunc("/api/component", server.apiHandler(server.handleAddComponent))
	mux.HandleFunc("/api/incident", server.apiHandler(server.handleCreateIncident))
	mux.HandleFunc("/api/incident/resolve", server.apiHandler(server.handleResolveIncident))

	srv := &http.Server{
		Addr:    ":" + *port,
		Handler: mux,
	}

	// Graceful Shutdown
	go func() {
		log.Printf("Server listening on :%s", *port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("Received signal: %v", sig)
	log.Println("Shutting down server...")

	// Save Data
	if err := generator.Save(*dataPath); err != nil {
		log.Printf("Error saving data: %v", err)
	} else {
		log.Printf("Data saved to %s", *dataPath)
	}
}

// Handlers

func (s *Server) apiHandler(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Limit request body to 1MB
		r.Body = http.MaxBytesReader(w, r.Body, 1048576)

		// Check authentication if token is set
		if *token != "" {
			authHeader := r.Header.Get("Authorization")
			expected := "Bearer " + *token
			if authHeader != expected {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
		}

		next(w, r)
	}
}

func (s *Server) handlePage(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path (e.g., /page/123)
	id := strings.TrimPrefix(r.URL.Path, "/page/")
	if id == "" {
		http.Error(w, "Page ID required", http.StatusBadRequest)
		return
	}

	page := s.generator.GetStatusPage(id)
	if page == nil {
		http.Error(w, "Page not found", http.StatusNotFound)
		return
	}

	data := struct {
		Page       *statuspages.StatusPage
		ThemeColor string
	}{
		Page:       page,
		ThemeColor: "#007bff", // Could come from config
	}

	if err := s.tmpl.Execute(w, data); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (s *Server) handleCreatePage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Name     string `json:"name"`
		IsPublic bool   `json:"is_public"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	page := s.generator.CreateStatusPage(req.Name, req.IsPublic)
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(page)
}

func (s *Server) handleAddComponent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		PageID      string `json:"page_id"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	comp := &statuspages.Component{
		Name:        req.Name,
		Description: req.Description,
		Status:      "operational",
	}

	if err := s.generator.AddComponent(req.PageID, comp); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comp)
}

func (s *Server) handleCreateIncident(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		PageID      string   `json:"page_id"`
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Components  []string `json:"components"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	incident, err := s.generator.CreateIncident(req.PageID, req.Name, req.Description, req.Components)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(incident)
}

func (s *Server) handleResolveIncident(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		IncidentID string `json:"incident_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := s.generator.ResolveIncident(req.IncidentID); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "resolved"})
}
