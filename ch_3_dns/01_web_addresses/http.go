package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func getIPAddress(domain string) (string, error) {
	url := fmt.Sprintf("https://1.1.1.1/dns-query?name=%s&type=A", domain)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("error creating request: %w", err)
	}
	req.Header.Set("accept", "application/dns-json")

	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("error sending request: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)

	var dnsResponse DNSResponse

	if err := json.Unmarshal(body, &dnsResponse); err != nil {
		return "", fmt.Errorf("error unmarshaling response :%w", err)
	}

	for _, data := range dnsResponse.Answer {
		if data.Type == 1 {
			return data.Data, nil
		}
	}


	return "", fmt.Errorf("no IP address found for domain %s", domain)
}
