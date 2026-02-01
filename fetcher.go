package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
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

func crawlPage(rawBaseURL, rawCurrentURL string, pages map[string]int) {
	baseUrl, err := url.Parse(rawBaseURL)
	if err != nil {
		fmt.Printf("error parsing rawBaseUrl: %s\n", rawBaseURL)
		return
	}

	currentUrl, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("error parsing rawCurrentUrl: %s\n", rawCurrentURL)
		return
	}

	if baseUrl.Host != currentUrl.Host {
		return
	}

	normalizedCurrentUrl, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("error normalizing rawCurrentUrl: %v\n", err)
		return
	}

	_, ok := pages[normalizedCurrentUrl]
	if ok {
		pages[normalizedCurrentUrl] += 1
		return
	} else {
		pages[normalizedCurrentUrl] = 1
	}

	fmt.Printf("getting HTML contents for page: %s\n", rawCurrentURL)
	htmlContents, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("error fetching HTML contents for: %s, error: %v\n", rawCurrentURL, err)
	}

	pageData := extractPageData(htmlContents, rawCurrentURL)
	for _, nextURL := range pageData.OutgoingLinks {
		crawlPage(rawBaseURL, nextURL, pages)
	}
}
