package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
)

const defaultPort = "3000"

type EventsPayload struct {
	Events []map[string]any `json:"events"`
}

func main() {
	http.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if r.Method != "POST" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		apiKey := r.Header.Get("X-API-Key")
		if apiKey == "" {
			apiKey = r.Header.Get("Authorization")
		}
		if apiKey == "" {
			apiKey = r.URL.Query().Get("apiKey")
		}

		log.Printf("🔑 API Key: %s", apiKey)

		body, err := io.ReadAll(r.Body)
		if err != nil {
			log.Printf("❌ Failed to read body")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Failed to read body"})
			return
		}

		var payload EventsPayload
		if err := json.Unmarshal(body, &payload); err != nil {
			log.Printf("❌ Invalid JSON")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON"})
			return
		}

		prettyJSON, _ := json.MarshalIndent(payload, "", "  ")
		log.Printf("📊 Received events:\n%s", string(prettyJSON))

		// Check for error trigger in any event payload
		for _, event := range payload.Events {
			if eventPayload, ok := event["payload"].(map[string]any); ok {
				if trigger, exists := eventPayload["trigger_error"]; exists && trigger == true {
					log.Printf("🔄 Client should retry this request (error triggered)")
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)
					json.NewEncoder(w).Encode(map[string]string{"error": "Simulated server error"})
					return
				}
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{
			"success":  true,
			"received": len(payload.Events),
		})
	})

	port := os.Getenv("RIPPLE_PORT")
	if port == "" {
		port = defaultPort
	}
	log.Printf("🚀 Event tracking server running at http://localhost:%s", port)
	log.Printf("📍 Endpoint: http://localhost:%s/events", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
