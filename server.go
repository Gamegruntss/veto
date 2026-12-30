package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func startServer(db *pgxpool.Pool) error {
	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	return http.ListenAndServe(":"+port, setupRouter(db))
}

func teamStatsHandler[T any](db DBReader, fetch func(context.Context, DBReader, string) ([]T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		teamID := r.PathValue("teamID")

		summaries, err := fetch(r.Context(), db, teamID)

		if err != nil {
			log.Printf("Failed to retrieve statistics: %v", err)
			http.Error(w, "Failed to retrieve statistics", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if summaries == nil {
			summaries = []T{}
		}
		if err := json.NewEncoder(w).Encode(summaries); err != nil {
			log.Printf("Failed to encode response: %v", err)
		}
	}
}

func setupRouter(db DBReader) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Veto API is running!")
	})

	mux.HandleFunc("GET /api/teams/{teamID}/maps",
		teamStatsHandler(db, fetchMapSummaries))

	mux.HandleFunc("GET /api/teams/{teamID}/veto",
		teamStatsHandler(db, fetchVetoSummaries))

	mux.HandleFunc("GET /api/teams/{teamID}/compositions",
		teamStatsHandler(db, fetchCompositionSummaries))

	mux.HandleFunc("GET /api/teams/{teamID}/coverage", func(w http.ResponseWriter, r *http.Request) {
		coverage, err := fetchCoverageSummary(r.Context(), db, r.PathValue("teamID"))

		if err != nil {
			log.Printf("Failed to retrieve coverage: %v", err)
			http.Error(w, "Failed to retrieve coverage", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(coverage); err != nil {
			log.Printf("Failed to encode response: %v", err)
		}
	})

	mux.Handle("GET /", http.FileServer(http.Dir("frontend/dist")))
	return mux
}
