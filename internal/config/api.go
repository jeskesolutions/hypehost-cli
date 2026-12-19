package config

import "os"

const DefaultAPIURL = "https://app.hypehost.com.br/api/client"

// APIURL returns the base URL, with the environment taking precedence.
func (s Settings) APIURL() string {
	if url := os.Getenv("HYPEHOST_API_URL"); url != "" {
		return url
	}
	if s.URL != "" {
		return s.URL
	}
	return DefaultAPIURL
}
