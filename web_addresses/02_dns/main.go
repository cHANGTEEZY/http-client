package main

import (
	"fmt"
	"net/url"
)

func getDomainNameFromURL(rawURL string) (string, error) {
		 parsedUrl, err := url.Parse(rawURL);if err != nil {
			return "", fmt.Errorf("error parsing url %w", err)
		}

		return parsedUrl.Host, nil

}
