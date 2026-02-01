package main

import (
	"fmt"
	"io"
	"net/http"
)

func getHTML(rawURL string) (string, error) {
	var htmlContents string
	client := &http.Client{}

	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return htmlContents, nil
	}

	req.Header.Set("User-Agent", "BootCrawler/1.0")
	req.Header.Set("Content-Type", "application/json")

	res, err := client.Do(req)
	if err != nil {
		return htmlContents, err
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		return htmlContents, fmt.Errorf("got status code: %v", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return htmlContents, err
	}

	htmlContents = string(data)
	return htmlContents, nil
}
