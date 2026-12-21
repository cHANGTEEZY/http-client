package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func getIssues(url string) ([]Issue, error) {
	res, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)

	if err != nil {
		return nil, fmt.Errorf("Error reading resonse body %w", err)
	}

	var issues []Issue

	unmarshalErr := json.Unmarshal(data, &issues)

	if unmarshalErr != nil {
		return nil, unmarshalErr
	}

	return issues, nil

}
