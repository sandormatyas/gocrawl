package main

import "net/url"

func normalizeURL(urlStr string) (string, error) {
	var normalized string

	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return normalized, err
	}

	normalized = parsedURL.Host + parsedURL.Path

	// Remove trailing slash if present
	if len(normalized) > 0 && normalized[len(normalized)-1] == '/' {
		normalized = normalized[:len(normalized)-1]
	}

	return normalized, nil
}
