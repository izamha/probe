package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	db, err := sql.Open(
		"sqlite3",
		"./probe.db",
	)

	go startDashboard(db)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	client := &http.Client{
		Timeout: 5 * time.Second,
	}
	url := "http://34.72.120.189:8080/health"

	for {

		start := time.Now()

		resp, err := client.Get(url)

		latency := time.Since(start)

		if err != nil {

			log.Printf(
				"DOWN err=%v",
				err,
			)

			_, dbErr := db.Exec(
				`
				INSERT INTO checks
				(
					checked_at,
					status,
					error
				)
				VALUES
				(
					datetime('now'),
					?,
					?
				)
				`,
				"DOWN",
				err.Error(),
			)

			if dbErr != nil {
				log.Println(dbErr)
			}

		} else {

			status := "UP"

			if resp.StatusCode != 200 {
				status = "UNHEALTHY"
			}

			log.Printf(
				"%s status=%d latency=%s",
				status,
				resp.StatusCode,
				latency,
			)

			_, dbErr := db.Exec(
				`
				INSERT INTO checks
				(
					checked_at,
					status,
					http_status,
					latency_ms
				)
				VALUES
				(
					datetime('now'),
					?,
					?,
					?
				)
				`,
				status,
				resp.StatusCode,
				latency.Milliseconds(),
			)

			if dbErr != nil {
				log.Println(dbErr)
			}

			resp.Body.Close()
		}
		time.Sleep(30 * time.Second)
	}
}
