package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
)

type Stats struct {
	UptimePercent    float64 `json:"uptime_percent"`
	TotalChecks      int     `json:"total_checks"`
	SuccessfulChecks int     `json:"successful_checks"`
	FailedChecks     int     `json:"failed_checks"`
	AvgLatencyMs     float64 `json:"avg_latency_ms"`
}

func statsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var stats Stats

		db.QueryRow(`
			SELECT COUNT(*)
			FROM checks
		`).Scan(&stats.TotalChecks)

		db.QueryRow(`
			SELECT COUNT(*)
			FROM checks
			WHERE status='UP'
		`).Scan(&stats.SuccessfulChecks)

		db.QueryRow(`
			SELECT COUNT(*)
			FROM checks
			WHERE status='DOWN'
		`).Scan(&stats.FailedChecks)

		db.QueryRow(`
			SELECT AVG(latency_ms)
			FROM checks
			WHERE status='UP'
		`).Scan(&stats.AvgLatencyMs)

		if stats.TotalChecks > 0 {
			stats.UptimePercent = 100.0 *
				float64(stats.SuccessfulChecks) /
				float64(stats.TotalChecks)
		}

		w.Header().Set(
			"Content-Type",
			"application/json",
		)

		json.NewEncoder(w).Encode(stats)
	}
}

func checksHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(`
			SELECT
				id,
				checked_at,
				status,
				http_status,
				latency_ms,
				error
			FROM checks
			ORDER BY id DESC
			LIMIT 20
		`)
		if err != nil {

			http.Error(
				w,
				err.Error(),
				500,
			)

			return
		}

		defer rows.Close()

		type Check struct {
			ID         int    `json:"id"`
			CheckedAt  string `json:"checked_at"`
			Status     string `json:"status"`
			HTTPStatus int    `json:"http_status"`
			LatencyMs  int    `json:"latency_ms"`
			Error      string `json:"error"`
		}

		var checks []Check

		for rows.Next() {

			var c Check

			rows.Scan(
				&c.ID,
				&c.CheckedAt,
				&c.Status,
				&c.HTTPStatus,
				&c.LatencyMs,
				&c.Error,
			)

			checks = append(
				checks,
				c,
			)
		}

		json.NewEncoder(w).Encode(checks)
	}
}

func dashboardHealth(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Write([]byte("UP"))
}

func startDashboard(db *sql.DB) {
	http.HandleFunc("/health", dashboardHealth)

	http.Handle("/stats", statsHandler(db))

	http.Handle("/checks", checksHandler(db))

	log.Println("Dashboard listening on :9090")

	log.Fatal(
		http.ListenAndServe(":9090", nil),
	)
}
