package commandcenter

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/simoouahbiGHALINOA/eco-hospitality-command-center/internal/platform"
)

func NewHandler(operations Operations) http.Handler {
	mux := http.NewServeMux()
	writeJSON := func(w http.ResponseWriter, value any) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(value)
	}
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/api/dashboard", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		date := time.Now()
		if requested := r.URL.Query().Get("date"); requested != "" {
			parsed, err := time.Parse("2006-01-02", requested)
			if err != nil {
				http.Error(w, "date must use YYYY-MM-DD", http.StatusBadRequest)
				return
			}
			date = parsed
		}
		result, err := operations.Dashboard(date)
		if err != nil {
			http.Error(w, "operations data is invalid", http.StatusInternalServerError)
			return
		}
		writeJSON(w, result)
	})
	mux.HandleFunc("/api/rooms", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, operations.Rooms)
	})
	mux.HandleFunc("/api/reservations", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, operations.Reservations)
	})
	mux.HandleFunc("/api/housekeeping", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, operations.Housekeeping)
	})
	mux.HandleFunc("/api/incidents", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, operations.Incidents)
	})
	return platform.Wrap(mux, "eco-hospitality-command-center")
}
