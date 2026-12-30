package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Welcome to Veto!")
	fmt.Println("VCT Competitive Analytics Platform")
	godotenv.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	db, err := connectDatabase(ctx, os.Getenv("POSTGRES_PASSWORD"))
	cancel()

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	fmt.Println("PostgreSQL connected successfully.")

	if len(os.Args) < 2 {
		log.Fatal("Usage: veto <ingest|stats>")
	}

	switch os.Args[1] {
	case "ingest":
		grid_key := os.Getenv("GRID_API_KEY")

		if grid_key == "" {
			log.Fatal("GRID API key not found.")
		}
		fmt.Println("GRID API key loaded successfully.")
		if len(os.Args) != 3 {
			log.Fatal("Usage: veto ingest <teamID>")
		}

		testErr(ingestTeamSeries(context.Background(), db, grid_key, os.Args[2]))
		fmt.Println("Data ingestion completed successfully.")

	case "stats":
		summaries, err := fetchMapSummaries(context.Background(), db, "97")
		if err != nil {
			log.Fatal(err)
		}

		displayMapSummaries(summaries, "NRG")

		vetoSummaries, err := fetchVetoSummaries(context.Background(), db, "97")
		if err != nil {
			log.Fatal(err)
		}
		displayVetoSummaries(vetoSummaries, "NRG")

		compositionSummaries, err := fetchCompositionSummaries(context.Background(), db, "97")
		if err != nil {
			log.Fatal(err)
		}

		displayCompSummaries(compositionSummaries, "NRG")

		covered, total, err := fetchVetoCoverage(context.Background(), db, "97")
		if err != nil {
			log.Fatal(err)
		}

		if total > 0 {
			fmt.Printf("Veto data coverage: %d/%d series (%.2f%%)\n",
				covered, total, float64(covered)/float64(total)*100)
		}

		mapCount, mapTotal := calculateCompCoverage(summaries, compositionSummaries)

		if total > 0 {
			fmt.Printf("Composition data coverage: %d/%d maps (%.2f%%)\n",
				mapCount, mapTotal, float64(mapCount)/float64(mapTotal)*100)
		}

	case "serve":
		log.Println("Veto API listening on http://127.0.0.1:8080")
		testErr(startServer(db))

	default:
		log.Fatal("Unknown command")
	}

}

func testErr(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
