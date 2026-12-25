package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

func updateUser(baseURL, id, apiKey string, data User) (User, error) {
	fullURL := baseURL + "/" + id

	var user User

	// conver data to json
	encode, err := json.Marshal(data)

	if err != nil {
		return user, err
	}

	req, err := http.NewRequest("PUT", fullURL, bytes.NewBuffer(encode))

	// modify headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", apiKey)

	client := &http.Client{}
	res, err :=  client.Do(req)

	// cleanup response

	if err != nil {
		return user, err
	}

	defer res.Body.Close()

	if res.StatusCode != 200 {
		return user, fmt.Errorf("error updating resource")
	}

	decodeErr := json.NewDecoder(res.Body).Decode(&user)

	if decodeErr != nil {
		return user, fmt.Errorf("Error decoding response: %w", decodeErr)
	}

	return user, nil
}

func getUserById(baseURL, id, apiKey string) (User, error) {
	fullURL := baseURL + "/" + id

	var user User

	req, err := http.NewRequest("GET", fullURL, nil)

	if err != nil {
		return user, err
	}

	// modify headers
	req.Header.Set("X-API-Key", apiKey)

	client := &http.Client{}

	res, resErr := client.Do(req)

	if res.StatusCode != 200 {
		return user, fmt.Errorf("error updating user")
	}

	if resErr != nil {
		return user, resErr
	}

	defer res.Body.Close()

	if decodeErr := json.NewDecoder(res.Body).Decode(&user); decodeErr != nil {
		return user, decodeErr
	}

	return user, nil
}
