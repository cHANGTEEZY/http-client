package main

import (
	"encoding/json"
	"fmt"
)

func marshalAll[T any](items []T) ([][]byte, error) {

	response := make([][]byte, 0, len(items))

	for _, item := range items {
		data, err := json.Marshal(item)
		if err != nil {
			return nil, fmt.Errorf("error marshaling data %w", err)
		}
		response = append(response, data)
	}
	return response, nil
}
