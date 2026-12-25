package main

import (
	"bytes"
	"encoding/json"
	"net/http"
)

func createUser(url, apiKey string, data User) (User, error) {
	//encode data as json
	jsonData, err := json.Marshal(data)

	if err != nil {
		return User{}, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return User{}, err
	}

	//setting headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", apiKey)

	//creating httpclient
	client := &http.Client{}

	res, err := client.Do(req)
	if err != nil {
		return User{}, err
	}

	defer res.Body.Close()

	var user User

	if err := json.NewDecoder(res.Body).Decode(&user); err != nil {
		return User{}, err
	}

	return user, nil
}
