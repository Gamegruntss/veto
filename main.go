package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	fmt.Println("Welcome to Veto!")
	fmt.Println("VCT Competitive Analytics Platform")
	grid_key := os.Getenv("GRID_API_KEY")

	if grid_key == "" {
		log.Fatal("GRID API key not found.")
	}

	fmt.Println("GRID API key loaded successfully.")

	query := `query Titles{
		titles{
			id
			name
		}
	}`

	data, err := queryGRID(
		"https://api-op.grid.gg/central-data/graphql",
		grid_key,
		query,
	)

	if err != nil {
		log.Fatal(err)
	}

	var response TitlesResponse

	err = json.Unmarshal(data, &response)

	for _, title := range response.Data.Titles {
		if strings.ToUpper(title.Name) == "VALORANT" {
			fmt.Println(title.Name + " title ID: " + title.ID)
		}

	}
}
