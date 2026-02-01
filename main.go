package main

import (
	"fmt"
	"net/url"
	"os"
	"sync"
)

type config struct {
	pages              map[string]PageData
	baseUrl            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 *sync.WaitGroup
}

func (cfg *config) crawlPage(rawCurrentURL string) {
	currentUrl, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("error parsing rawCurrentUrl: %s\n", rawCurrentURL)
		return
	}

	if cfg.baseUrl.Host != currentUrl.Host {
		return
	}

	normalizedCurrentUrl, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("error normalizing rawCurrentUrl: %v\n", err)
		return
	}

	if isFirstVisit := cfg.addPageVisit(normalizedCurrentUrl); !isFirstVisit {
		return
	}

	fmt.Printf("getting HTML contents for page: %s\n", rawCurrentURL)
	htmlContents, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("error fetching HTML contents for: %s, error: %v\n", rawCurrentURL, err)
		return
	}

	pageData := extractPageData(htmlContents, rawCurrentURL)
	cfg.mu.Lock()
	cfg.pages[normalizedCurrentUrl] = pageData
	cfg.mu.Unlock()
	for _, nextURL := range pageData.OutgoingLinks {
		cfg.wg.Add(1)
		go func(url string) {
			defer cfg.wg.Done()
			cfg.concurrencyControl <- struct{}{}
			defer func() { <-cfg.concurrencyControl }()
			cfg.crawlPage(url)
		}(nextURL)
	}
}

func (cfg *config) addPageVisit(normalizedURL string) (isFirst bool) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	_, visited := cfg.pages[normalizedURL]
	if visited {
		return false
	}
	cfg.pages[normalizedURL] = PageData{} // Mark as visited
	return true
}

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	}
	if len(args) > 1 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	rawURL := args[0]
	fmt.Printf("starting crawl of: %s\n", rawURL)

	baseURL, err := url.Parse(rawURL)
	if err != nil {
		fmt.Printf("error parsing base URL: %v\n", err)
		os.Exit(1)
	}

	crawlConfig := config{
		pages:              make(map[string]PageData),
		baseUrl:            baseURL,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, 10),
		wg:                 &sync.WaitGroup{},
	}

	crawlConfig.crawlPage(rawURL)
	crawlConfig.wg.Wait()

	// CH2.L1
	// page, err := getHTML(*url)
	// if err != nil {
	// 	os.Exit(1)
	// }
	// fmt.Println(page)
}
