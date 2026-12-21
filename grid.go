package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func queryGRID(endpoint string, apiKey string, query string) ([]byte, error) {

	body, err := json.Marshal(map[string]string{
		"query": query,
	})

	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(
		"POST",
		endpoint,
		bytes.NewReader(body),
	)

	if err != nil {
		return nil, err
	}

	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"GRID API returned status %d",
			resp.StatusCode,
		)
	}

	var result GraphQLErrorResponse

	data, err := io.ReadAll(resp.Body)

	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	if len(result.Errors) > 0 {
		return nil, fmt.Errorf(
			"GRID GraphQL error: %s",
			result.Errors[0].Message,
		)
	}

	return data, err
}
