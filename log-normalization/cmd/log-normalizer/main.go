package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"io"
	"log"
	"os"
	"path/filepath"

	lognormalization "github.com/navinBRuas/_ObservabilityEngine/log-normalization"
)

func main() {
	configPath := flag.String("config", "config.yaml", "Path to configuration file")
	flag.Parse()

	cfg, err := lognormalization.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	normalizer, err := lognormalization.NewNormalizerFromConfig(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize normalizer: %v", err)
	}

	// Setup Input
	var reader io.Reader
	if cfg.Input.Type == "file" {
		// Handle single file for MVP
		// TODO: specific file pattern matching and tailing
		matches, err := filepath.Glob(cfg.Input.Path)
		if err != nil {
			log.Fatalf("Invalid glob pattern: %v", err)
		}
		if len(matches) == 0 {
			log.Fatalf("No files found matching: %s", cfg.Input.Path)
		}
		
		// Just read the first matching file for now to demonstrate
		f, err := os.Open(matches[0])
		if err != nil {
			log.Fatalf("Failed to open file %s: %v", matches[0], err)
		}
		defer f.Close()
		reader = f
		log.Printf("Reading from file: %s", matches[0])
	} else {
		// Default to stdin
		reader = os.Stdin
		log.Println("Reading from stdin")
	}

	// Setup Output
	var writer io.Writer
	switch cfg.Output.Type {
	case "file":
		f, err := os.OpenFile(cfg.Output.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			log.Fatalf("Failed to open output file: %v", err)
		}
		defer f.Close()
		writer = f
	case "stdout", "":
		writer = os.Stdout
	default:
		log.Printf("WARN: Output type '%s' is not supported, defaulting to stdout", cfg.Output.Type)
		writer = os.Stdout
	}

	scanner := bufio.NewScanner(reader)
	encoder := json.NewEncoder(writer)

	// Process loop
	count := 0
	errors := 0
	for scanner.Scan() {
		rawLine := scanner.Text()
		if rawLine == "" {
			continue
		}

		entry, err := normalizer.Normalize(rawLine)
		if err != nil {
			// Log error but continue
			if cfg.Logging.Level == "debug" || cfg.Logging.Level == "error" {
				log.Printf("Error normalizing log: %v", err)
			}
			errors++
			continue
		}

		// Write normalized log
		// We write the Fields map combined with standard fields, or just the whole struct?
		// The example output shows a flat JSON.
		// Let's create a flat map for output
		outputMap := make(map[string]interface{})
		
		// Copy fields
		for k, v := range entry.Fields {
			outputMap[k] = v
		}
		
		// Add standard fields if they are not already in Fields (they shouldn't be duplicate if parsed correctly)
		// But Parser puts them in dedicated struct fields.
		// We should probably merge them back for JSON output if that's the desired format.
		// The README example output shows "timestamp", "level", "message" at root.
		
		outputMap["timestamp"] = entry.Timestamp
		outputMap["level"] = entry.Level
		outputMap["message"] = entry.Message
		if entry.Service != "" {
			outputMap["service"] = entry.Service
		}
		if entry.TraceID != "" {
			outputMap["trace_id"] = entry.TraceID
		}

		if err := encoder.Encode(outputMap); err != nil {
			log.Printf("Failed to write output: %v", err)
		}
		count++
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Error reading input: %v", err)
	}

	log.Printf("Processed %d logs with %d errors", count, errors)
}
