package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func getUsers(url string) ([]User, error) {
	response := make([]User, 0)

	res, err := http.Get(url);

	if err != nil {
		return response, fmt.Errorf("error creating request: %w", err)
	}

	defer res.Body.Close()

	 body, readErr := io.ReadAll(res.Body);

	if readErr 	 != nil {
		return  response, fmt.Errorf("error reading body: %w", readErr)
	}

	unmarshalErr := json.Unmarshal(body, &response)

	if unmarshalErr != nil {
		return response, fmt.Errorf("Error unmarshaling body: %w", unmarshalErr)
	}

	return response, nil

}
