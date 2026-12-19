package config

import "os"

// DefaultAPIURL is the base URL for the production HypeHost client API.
const DefaultAPIURL = "https://app.hypehost.com.br/api/client"

// APIURL uses HYPEHOST_API_URL, the saved URL, or DefaultAPIURL in that order.
func (s Settings) APIURL() string {
	if url := os.Getenv("HYPEHOST_API_URL"); url != "" {
		return url
	}

	if s.URL != "" {
		return s.URL
	}

	return DefaultAPIURL
}
