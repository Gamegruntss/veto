package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	fmt.Println("Welcome to Veto!")
	fmt.Println("VCT Competitive Analytics Platform")
	grid_key := os.Getenv("GRID_API_KEY")

	if grid_key == "" {
		log.Fatal("GRID API key not found.")
	}

	fmt.Println("GRID API key loaded successfully.")

	body := `{"query":"query Titles { titles { id name } }"}`

	req, err := http.NewRequest(
		"POST",
		"https://api-op.grid.gg/central-data/graphql",
		strings.NewReader(body),
	)

	if err != nil {
		log.Fatal(err)
	}

	req.Header.Set("x-api-key", grid_key)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)

	if err != nil {
		log.Fatal(err)
	}

	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)

	if err != nil {
		log.Fatal(err)
	}

	var response TitlesResponse

	err = json.Unmarshal(data, &response)

	if err != nil {
		log.Fatal(err)
	}

	for _, title := range response.Data.Titles {
		if strings.ToUpper(title.Name) == "VALORANT" {
			fmt.Println(title.Name + " title ID: " + title.ID)
		}

	}
}
