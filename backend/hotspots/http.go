package hotspots

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

type Reader interface {
	Dates(context.Context) ([]string, error)
	Snapshots(context.Context, string) ([]Snapshot, error)
}

type BoardResponse struct {
	Date      string     `json:"date"`
	Dates     []string   `json:"dates"`
	Platforms []Platform `json:"platforms"`
	Snapshots []Snapshot `json:"snapshots"`
}

func Handler(reader Reader) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		if _, err := reader.Dates(ctx); err != nil {
			serviceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/snapshots", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		date := r.URL.Query().Get("date")
		if date != "" && !ValidDate(date) {
			writeError(w, http.StatusBadRequest, "invalid date")
			return
		}
		dates, err := reader.Dates(ctx)
		if err != nil {
			serviceError(w, err)
			return
		}
		if date == "" && len(dates) > 0 {
			date = dates[0]
		}
		result := BoardResponse{Date: date, Dates: dates, Platforms: Platforms, Snapshots: []Snapshot{}}
		if date != "" {
			result.Snapshots, err = reader.Snapshots(ctx, date)
			if err != nil {
				serviceError(w, err)
				return
			}
			if len(result.Snapshots) == 0 {
				writeError(w, http.StatusNotFound, "snapshot not found")
				return
			}
		}
		writeJSON(w, http.StatusOK, result)
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Warn("write API response", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func serviceError(w http.ResponseWriter, err error) {
	slog.Error("query hotspots", "error", err)
	writeError(w, http.StatusServiceUnavailable, "hotspot data is temporarily unavailable")
}
